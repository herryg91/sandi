package vault_repository

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"
	"time"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/cryptobox"
	"github.com/herryg91/sandi/internal/pkg/memseal"
)

// oldPayloadSize is the padded length of v in the given format, from sealed lengths alone; it checks every limit on the way.
func oldPayloadSize(v vault.Vault, version uint16) (int, error) {
	head := int64(recordHead)
	if version == cryptobox.VersionTyped {
		head = recordHead + 1
	}
	size := int64(payloadHeader)
	for _, e := range v.Items {
		if !e.Credentials[0].BodyMatchesKind() || version == cryptobox.VersionLogin && e.Credentials[0].Kind != vault.KindLogin {
			return 0, apperror.New(apperror.ItemKindInvalid, "")
		}
		size += head
		for _, f := range legacyFields(&e, &e.Credentials[0], version) {
			var n int64
			switch {
			case f.text != nil:
				n = int64(len(*f.text))
			case len(*f.secret) > 0 && len(*f.secret) <= memseal.Overhead:
				return 0, memseal.ErrOpen
			case len(*f.secret) > 0:
				n = int64(len(*f.secret)) - memseal.Overhead
			}
			switch {
			case n < f.min && f.secret != nil:
				return 0, apperror.New(apperror.ItemSecretRequired, "")
			case n < f.min:
				return 0, apperror.New(apperror.ItemTitleRequired, "")
			case n > f.max && f.min > 0 && f.secret != nil:
				return 0, apperror.New(apperror.ItemSecretTooLarge, "")
			case n > f.max:
				return 0, apperror.New(apperror.ItemFieldTooLong, "")
			}
			size += int64(f.prefix) + n
		}
		if size > maxPayload {
			return 0, apperror.New(apperror.VaultCapacityExceeded, "")
		}
	}
	return int((size + padBlock - 1) / padBlock * padBlock), nil
}

// encodeOldPayload writes v into locked memory, opening one secret at a time, and hands the payload to fn.
func encodeOldPayload(v vault.Vault, box *memseal.Box, version uint16, fn func(payload []byte) error) error {
	size, err := oldPayloadSize(v, version)
	if err != nil {
		return err
	}
	return memseal.WithLocked(size, func(p []byte) error {
		clear(p)
		var flags byte
		for bit, on := range []bool{v.Settings.Generator.Upper, v.Settings.Generator.Lower, v.Settings.Generator.Digits, v.Settings.Generator.Symbols} {
			if on {
				flags |= 1 << bit
			}
		}
		binary.BigEndian.PutUint16(p[0:], version)
		binary.BigEndian.PutUint32(p[2:], uint32(v.Settings.AutoLock/time.Second))       // #nosec G115 -- bounded by Settings.validate and the entry limits before any save
		binary.BigEndian.PutUint16(p[6:], uint16(v.Settings.ClipboardClear/time.Second)) // #nosec G115 -- bounded by Settings.validate and the entry limits before any save
		binary.BigEndian.PutUint16(p[8:], uint16(v.Settings.Generator.Length))           // #nosec G115 -- bounded by Settings.validate and the entry limits before any save
		p[10] = flags
		binary.BigEndian.PutUint32(p[11:], uint32(len(v.Items))) // #nosec G115 -- bounded by Settings.validate and the entry limits before any save
		at := payloadHeader
		for _, e := range v.Items {
			at += copy(p[at:], e.ID[:])
			binary.BigEndian.PutUint64(p[at:], uint64(e.CreatedAt.UnixMilli()))
			binary.BigEndian.PutUint64(p[at+8:], uint64(e.UpdatedAt.UnixMilli()))
			at += 16
			if version == cryptobox.VersionTyped {
				p[at] = byte(e.Credentials[0].Kind)
				at++
			}
			for _, f := range legacyFields(&e, &e.Credentials[0], version) {
				start := at + f.prefix
				n := 0
				switch {
				case f.text != nil:
					n = copy(p[start:], *f.text)
				case len(*f.secret) > 0:
					err := box.Use(*f.secret, append(e.ID[:], f.owner...), func(plain []byte) error {
						n = copy(p[start:], plain)
						return nil
					})
					if err != nil {
						return err
					}
				}
				if f.prefix == 2 {
					binary.BigEndian.PutUint16(p[at:], uint16(n)) // #nosec G115 -- checked against f.max above
				} else {
					binary.BigEndian.PutUint32(p[at:], uint32(n)) // #nosec G115 -- checked against f.max above
				}
				at = start + n
			}
		}
		return fn(p)
	})
}

// sealedEntry builds an entry whose secrets are sealed under box, as the domain would hold it.
func sealedItem(t testing.TB, box *memseal.Box, id byte, title, password, notes string) vault.Item {
	t.Helper()
	e := vault.Item{
		ID:          vault.ID{id},
		Title:       title,
		URL:         "https://example.com",
		CreatedAt:   time.UnixMilli(1_700_000_000_000).UTC(),
		UpdatedAt:   time.UnixMilli(1_700_000_001_000).UTC(),
		Credentials: []vault.Credential{{ID: vault.ID{id}, Kind: vault.KindLogin, Username: "sam@example.com"}},
	}
	for _, f := range []struct {
		field vault.SecretField
		plain string
		dst   *vault.Secret
	}{{vault.SecretPassword, password, &e.Credentials[0].Password}, {vault.SecretNotes, notes, &e.Notes}} {
		if f.plain == "" {
			continue
		}
		s, err := box.Seal([]byte(f.plain), append(e.ID[:], f.field...))
		if err != nil {
			t.Fatal(err)
		}
		*f.dst = s
	}
	return e
}

// encodeOld returns a copy of the payload encodePayload produces for v in the given format.
func encodeOld(t testing.TB, v vault.Vault, box *memseal.Box, version uint16) []byte {
	t.Helper()
	var out []byte
	if err := encodeOldPayload(v, box, version, func(p []byte) error { out = bytes.Clone(p); return nil }); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestCodec_RoundTrip(t *testing.T) {
	box := newBox(t)
	in := vault.Vault{Settings: vault.DefaultSettings, Items: []vault.Item{
		sealedItem(t, box, 1, "GitHub", "fake-password-1", "fake note"),
		sealedItem(t, box, 2, "Bank ✓", "", ""),
	}}
	p := encodeOld(t, in, box, cryptobox.VersionLogin)
	if len(p)%1024 != 0 {
		t.Fatalf("payload is %d bytes, not a multiple of 1024", len(p))
	}
	out, err := decodePayload(p, box, cryptobox.VersionLogin)
	if err != nil {
		t.Fatal(err)
	}
	if out.Settings != in.Settings || len(out.Items) != 2 {
		t.Fatalf("decoded %+v", out)
	}
	for i, e := range out.Items {
		w := in.Items[i]
		if e.ID != w.ID || e.Title != w.Title || e.URL != w.URL || e.Credentials[0].Username != w.Credentials[0].Username || !e.CreatedAt.Equal(w.CreatedAt) || !e.UpdatedAt.Equal(w.UpdatedAt) {
			t.Errorf("entry %d: %+v", i, e)
		}
		for _, f := range []struct {
			field    vault.SecretField
			got, was vault.Secret
		}{{vault.SecretPassword, e.Credentials[0].Password, w.Credentials[0].Password}, {vault.SecretNotes, e.Notes, w.Notes}} {
			owner := append(e.ID[:], f.field...)
			var gotPlain, wasPlain []byte
			if f.got != nil {
				gotPlain, _ = box.Open(f.got, owner)
			}
			if f.was != nil {
				wasPlain, _ = box.Open(f.was, owner)
			}
			if !bytes.Equal(gotPlain, wasPlain) {
				t.Errorf("entry %d %s: %q, want %q", i, f.field, gotPlain, wasPlain)
			}
		}
	}
}

// T06: vaults with 1 and 3 short entries have the same size.
func TestLeak_PaddingHidesCount(t *testing.T) {
	box := newBox(t)
	one := vault.Vault{Settings: vault.DefaultSettings, Items: []vault.Item{sealedItem(t, box, 1, "A", "p", "")}}
	three := vault.Vault{Settings: vault.DefaultSettings, Items: []vault.Item{
		sealedItem(t, box, 1, "A", "p", ""), sealedItem(t, box, 2, "B", "p", ""), sealedItem(t, box, 3, "C", "p", "")}}
	if a, b := len(encodeOld(t, one, box, cryptobox.VersionLogin)), len(encodeOld(t, three, box, cryptobox.VersionLogin)); a != b {
		t.Errorf("1 entry: %d bytes, 3 entries: %d bytes", a, b)
	}
}

func TestCodec_RejectsBrokenRules(t *testing.T) {
	box := newBox(t)
	good := encodeOld(t, vault.Vault{Settings: vault.DefaultSettings, Items: []vault.Item{sealedItem(t, box, 1, "A", "p", "n")}}, box, cryptobox.VersionLogin)
	titleAt := 15 + 16 + 8 + 8
	cases := map[string]func(p []byte) []byte{
		"payload version 2":   func(p []byte) []byte { binary.BigEndian.PutUint16(p[0:], 2); return p },
		"auto-lock 59 s":      func(p []byte) []byte { binary.BigEndian.PutUint32(p[2:], 59); return p },
		"auto-lock 90 s":      func(p []byte) []byte { binary.BigEndian.PutUint32(p[2:], 90); return p },
		"clipboard 31 s":      func(p []byte) []byte { binary.BigEndian.PutUint16(p[6:], 31); return p },
		"length 7":            func(p []byte) []byte { binary.BigEndian.PutUint16(p[8:], 7); return p },
		"no charset":          func(p []byte) []byte { p[10] = 0; return p },
		"flag bit 4":          func(p []byte) []byte { p[10] |= 0x10; return p },
		"count over 10000":    func(p []byte) []byte { binary.BigEndian.PutUint32(p[11:], 10001); return p },
		"count past the end":  func(p []byte) []byte { binary.BigEndian.PutUint32(p[11:], 2); return p },
		"updated before":      func(p []byte) []byte { binary.BigEndian.PutUint64(p[15+16+8:], 1); return p },
		"empty title":         func(p []byte) []byte { binary.BigEndian.PutUint32(p[titleAt:], 0); return p },
		"title length huge":   func(p []byte) []byte { binary.BigEndian.PutUint32(p[titleAt:], 1<<31); return p },
		"non-zero padding":    func(p []byte) []byte { p[len(p)-1] = 1; return p },
		"not a multiple":      func(p []byte) []byte { return p[:len(p)-1] },
		"extra padding block": func(p []byte) []byte { return append(p, make([]byte, 1024)...) },
		"too short":           func(p []byte) []byte { return p[:10] },
	}
	for name, edit := range cases {
		if _, err := decodePayload(edit(bytes.Clone(good)), box, cryptobox.VersionLogin); !apperror.Is(err, apperror.VaultWrongPasswordOrDamaged) {
			t.Errorf("%s: %v", name, err)
		}
	}
	dup := encodeOld(t, vault.Vault{Settings: vault.DefaultSettings, Items: []vault.Item{
		sealedItem(t, box, 1, "A", "", ""), sealedItem(t, box, 1, "B", "", "")}}, box, cryptobox.VersionLogin)
	if _, err := decodePayload(dup, box, cryptobox.VersionLogin); !apperror.Is(err, apperror.VaultWrongPasswordOrDamaged) {
		t.Errorf("duplicate ID: %v", err)
	}
	long := encodeOld(t, vault.Vault{Settings: vault.DefaultSettings, Items: []vault.Item{
		sealedItem(t, box, 1, strings.Repeat("t", 201), "", "")}}, box, cryptobox.VersionLogin)
	if _, err := decodePayload(long, box, cryptobox.VersionLogin); !apperror.Is(err, apperror.VaultWrongPasswordOrDamaged) {
		t.Errorf("title 201: %v", err)
	}
}

// typedEntry builds one entry of any kind; secrets maps each sealed field to its plain value.
func typedItem(t testing.TB, box *memseal.Box, id byte, kind vault.CredentialKind, secrets map[vault.SecretField][]byte) vault.Item {
	t.Helper()
	stamp := time.UnixMilli(1_700_000_000_000).UTC()
	e := vault.Item{ID: vault.ID{id}, Title: "Typed ✓", CreatedAt: stamp, UpdatedAt: stamp, Credentials: []vault.Credential{{ID: vault.ID{id}, Kind: kind}}}
	for field, dst := range map[vault.SecretField]*vault.Secret{
		vault.SecretPassword: &e.Credentials[0].Password, vault.SecretNotes: &e.Notes, vault.SecretText: &e.Credentials[0].Text,
		vault.SecretFilename: &e.Credentials[0].FileName, vault.SecretFile: &e.Credentials[0].File,
	} {
		if len(secrets[field]) == 0 {
			continue
		}
		s, err := box.Seal(secrets[field], append(e.ID[:], field...))
		if err != nil {
			t.Fatal(err)
		}
		*dst = s
	}
	return e
}

// mixed is one entry of each kind, with an opaque password, untrimmed text and a binary file.
func mixed(t testing.TB, box *memseal.Box) (vault.Vault, []map[vault.SecretField][]byte) {
	t.Helper()
	plain := []map[vault.SecretField][]byte{
		{vault.SecretPassword: {0xff, 0x00, 0xfe}, vault.SecretNotes: []byte("note\n")},
		{vault.SecretText: []byte(" \tline one\r\n\n演示 🗝  \n"), vault.SecretNotes: []byte("n")},
		{vault.SecretFilename: []byte("sample key.pem"), vault.SecretFile: {0, 1, 2, 0, 255}},
	}
	v := vault.Vault{Settings: vault.DefaultSettings}
	for i, kind := range []vault.CredentialKind{vault.KindLogin, vault.KindText, vault.KindFile} {
		v.Items = append(v.Items, typedItem(t, box, byte(i+1), kind, plain[i]))
	}
	v.Items[0].URL, v.Items[0].Credentials[0].Username = "https://example.com/é", "sam"
	return v, plain
}

// Every kind comes back with its order, metadata and exact bytes (spec 003 vault-format.md "Version 2 payload").
func TestCodecV2_RoundTrip(t *testing.T) {
	box := newBox(t)
	in, plain := mixed(t, box)
	p := encodeOld(t, in, box, cryptobox.VersionTyped)
	if len(p)%1024 != 0 || binary.BigEndian.Uint16(p) != cryptobox.VersionTyped {
		t.Fatalf("payload: %d bytes, version %d", len(p), binary.BigEndian.Uint16(p))
	}
	out, err := decodePayload(p, box, cryptobox.VersionTyped)
	if err != nil || len(out.Items) != 3 || out.Settings != in.Settings {
		t.Fatalf("decoded %d entries, %v", len(out.Items), err)
	}
	for i, e := range out.Items {
		w := in.Items[i]
		if e.ID != w.ID || e.Credentials[0].Kind != w.Credentials[0].Kind || e.Title != w.Title || e.URL != w.URL || e.Credentials[0].Username != w.Credentials[0].Username ||
			!e.CreatedAt.Equal(w.CreatedAt) || !e.UpdatedAt.Equal(w.UpdatedAt) {
			t.Errorf("entry %d metadata: %+v", i, e)
		}
		for field, s := range map[vault.SecretField]vault.Secret{
			vault.SecretPassword: e.Credentials[0].Password, vault.SecretNotes: e.Notes, vault.SecretText: e.Credentials[0].Text,
			vault.SecretFilename: e.Credentials[0].FileName, vault.SecretFile: e.Credentials[0].File,
		} {
			var got []byte
			if s != nil {
				if got, err = box.Open(s, append(e.ID[:], field...)); err != nil {
					t.Fatalf("entry %d %s: %v", i, field, err)
				}
			}
			if !bytes.Equal(got, plain[i][field]) {
				t.Errorf("entry %d %s: %d bytes, want %d", i, field, len(got), len(plain[i][field]))
			}
		}
	}
}

// The second record starts exactly where the contract puts it: 51, 43 or 47 bytes plus the values.
func TestCodecV2_FixedRecordSizes(t *testing.T) {
	box := newBox(t)
	for kind, c := range map[vault.CredentialKind]struct {
		secrets map[vault.SecretField][]byte
		fixed   int
	}{
		vault.KindLogin: {map[vault.SecretField][]byte{vault.SecretPassword: []byte("pw")}, 51},
		vault.KindText:  {map[vault.SecretField][]byte{vault.SecretText: []byte("t")}, 43},
		vault.KindFile:  {map[vault.SecretField][]byte{vault.SecretFilename: []byte("n"), vault.SecretFile: {0}}, 47},
	} {
		first, second := typedItem(t, box, 1, kind, c.secrets), typedItem(t, box, 2, kind, c.secrets)
		at := 15 + c.fixed + len(first.Title)
		for _, s := range c.secrets {
			at += len(s)
		}
		p := encodeOld(t, vault.Vault{Settings: vault.DefaultSettings, Items: []vault.Item{first, second}}, box, cryptobox.VersionTyped)
		if !bytes.Equal(p[at:at+16], second.ID[:]) {
			t.Errorf("kind %d: the second record does not start at %d", kind, at)
		}
	}
}

func TestCodecV2_RejectsBrokenRules(t *testing.T) {
	box := newBox(t)
	const kindAt = 15 + 32
	one := func(kind vault.CredentialKind, secrets map[vault.SecretField][]byte) []byte {
		return encodeOld(t, vault.Vault{Settings: vault.DefaultSettings, Items: []vault.Item{typedItem(t, box, 1, kind, secrets)}}, box, cryptobox.VersionTyped)
	}
	text := one(vault.KindText, map[vault.SecretField][]byte{vault.SecretText: []byte("abc")})
	file := one(vault.KindFile, map[vault.SecretField][]byte{vault.SecretFilename: []byte("a.b"), vault.SecretFile: []byte("xyz")})
	title := len("Typed ✓")
	notesAt := kindAt + 1 + 2 + title
	bodyAt := notesAt + 4
	cases := map[string]struct {
		from []byte
		edit func(p []byte)
	}{
		"kind 0":              {text, func(p []byte) { p[kindAt] = 0 }},
		"kind 4":              {text, func(p []byte) { p[kindAt] = 4 }},
		"text read as file":   {text, func(p []byte) { p[kindAt] = 3 }},
		"file read as text":   {file, func(p []byte) { p[kindAt] = 2 }},
		"payload version 1":   {text, func(p []byte) { binary.BigEndian.PutUint16(p, 1) }},
		"payload version 3":   {text, func(p []byte) { binary.BigEndian.PutUint16(p, 3) }},
		"empty title":         {text, func(p []byte) { binary.BigEndian.PutUint16(p[kindAt+1:], 0) }},
		"title past 800":      {text, func(p []byte) { binary.BigEndian.PutUint16(p[kindAt+1:], 801) }},
		"title not UTF-8":     {text, func(p []byte) { p[kindAt+3] = 0xff }},
		"notes huge":          {text, func(p []byte) { binary.BigEndian.PutUint32(p[notesAt:], 1<<32-1) }},
		"text empty":          {text, func(p []byte) { binary.BigEndian.PutUint32(p[bodyAt:], 0) }},
		"text length 2^31":    {text, func(p []byte) { binary.BigEndian.PutUint32(p[bodyAt:], 1<<31) }},
		"text length 2^32-1":  {text, func(p []byte) { binary.BigEndian.PutUint32(p[bodyAt:], 1<<32-1) }},
		"text not UTF-8":      {text, func(p []byte) { p[bodyAt+4] = 0xff }},
		"file name empty":     {file, func(p []byte) { binary.BigEndian.PutUint32(p[bodyAt:], 0) }},
		"file name with NUL":  {file, func(p []byte) { p[bodyAt+4] = 0 }},
		"file name with path": {file, func(p []byte) { p[bodyAt+4] = '/' }},
		"file name not UTF-8": {file, func(p []byte) { p[bodyAt+4] = 0xff }},
		"file empty":          {file, func(p []byte) { binary.BigEndian.PutUint32(p[bodyAt+7:], 0) }},
		"file over the limit": {file, func(p []byte) { binary.BigEndian.PutUint32(p[bodyAt+7:], 262145) }},
		"updated before":      {text, func(p []byte) { binary.BigEndian.PutUint64(p[15+24:], 1) }},
		"non-zero padding":    {text, func(p []byte) { p[len(p)-1] = 1 }},
		"second record":       {text, func(p []byte) { binary.BigEndian.PutUint32(p[11:], 2) }},
	}
	for name, c := range cases {
		p := bytes.Clone(c.from)
		c.edit(p)
		if v, err := decodePayload(p, box, cryptobox.VersionTyped); len(v.Items) != 0 || !apperror.Is(err, apperror.VaultWrongPasswordOrDamaged) {
			t.Errorf("%s: %d entries, %v", name, len(v.Items), err)
		}
	}
	// The inner version must be the authenticated one, in both directions.
	if _, err := decodePayload(text, box, cryptobox.VersionLogin); !apperror.Is(err, apperror.VaultWrongPasswordOrDamaged) {
		t.Errorf("v2 payload under a v1 header: %v", err)
	}
}

// The largest valid values of each limit round-trip; one byte more is refused by the writer.
func TestCodecV2_FieldLimits(t *testing.T) {
	box := newBox(t)
	for name, c := range map[string]struct {
		kind    vault.CredentialKind
		secrets map[vault.SecretField][]byte
		want    apperror.Code
	}{
		"text 65536":     {vault.KindText, map[vault.SecretField][]byte{vault.SecretText: bytes.Repeat([]byte("x"), 65536)}, ""},
		"text 65537":     {vault.KindText, map[vault.SecretField][]byte{vault.SecretText: bytes.Repeat([]byte("x"), 65537)}, apperror.ItemSecretTooLarge},
		"text missing":   {vault.KindText, nil, apperror.ItemSecretRequired},
		"file 262144":    {vault.KindFile, map[vault.SecretField][]byte{vault.SecretFilename: []byte("f"), vault.SecretFile: make([]byte, 262144)}, ""},
		"file 262145":    {vault.KindFile, map[vault.SecretField][]byte{vault.SecretFilename: []byte("f"), vault.SecretFile: make([]byte, 262145)}, apperror.ItemSecretTooLarge},
		"file missing":   {vault.KindFile, map[vault.SecretField][]byte{vault.SecretFilename: []byte("f")}, apperror.ItemSecretRequired},
		"unknown kind":   {vault.CredentialKind(9), nil, apperror.ItemKindInvalid},
		"text on login":  {vault.KindLogin, map[vault.SecretField][]byte{vault.SecretText: []byte("x")}, apperror.ItemKindInvalid},
		"password, text": {vault.KindText, map[vault.SecretField][]byte{vault.SecretText: []byte("x"), vault.SecretPassword: []byte("p")}, apperror.ItemKindInvalid},
	} {
		v := vault.Vault{Settings: vault.DefaultSettings, Items: []vault.Item{typedItem(t, box, 1, c.kind, c.secrets)}}
		var p []byte
		err := encodeOldPayload(v, box, cryptobox.VersionTyped, func(b []byte) error { p = bytes.Clone(b); return nil })
		if c.want != "" {
			if p != nil || !apperror.Is(err, c.want) {
				t.Errorf("%s: %d bytes, %v, want %s", name, len(p), err, c.want)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if _, err := decodePayload(p, box, cryptobox.VersionTyped); err != nil {
			t.Errorf("%s does not read back: %v", name, err)
		}
	}
	// A v1 file cannot hold another kind: nothing is written, nothing is dropped.
	v, _ := mixed(t, box)
	if err := encodeOldPayload(v, box, cryptobox.VersionLogin, func([]byte) error { return nil }); !apperror.Is(err, apperror.ItemKindInvalid) {
		t.Errorf("typed entries in v1: %v", err)
	}
}

// The largest file is 67,108,864 bytes; one raw byte more is refused before the payload is allocated.
func TestCodecV2_ExactCapacity(t *testing.T) {
	if testing.Short() {
		t.Skip("encodes a 64 MB payload")
	}
	box := newBox(t)
	name := map[vault.SecretField][]byte{vault.SecretFilename: []byte("f"), vault.SecretFile: make([]byte, 262144)}
	full := typedItem(t, box, 1, vault.KindFile, name)
	full.Title = "t"
	v := vault.Vault{Settings: vault.DefaultSettings}
	for range 255 {
		v.Items = append(v.Items, full)
	}
	const record = 47 + 1 + 1
	left := 67107840 - 15 - 255*(record+262144) - record
	name[vault.SecretFile] = make([]byte, left)
	last := typedItem(t, box, 1, vault.KindFile, name)
	last.Title = "t"
	v.Items = append(v.Items, last)
	got := 0
	if err := encodeOldPayload(v, box, cryptobox.VersionTyped, func(p []byte) error { got = len(p); return nil }); err != nil || got != 67107840 {
		t.Fatalf("exact capacity: %d bytes, %v", got, err)
	}
	v.Items[255].Title = "tt"
	called := false
	err := encodeOldPayload(v, box, cryptobox.VersionTyped, func([]byte) error { called = true; return nil })
	if called || !apperror.Is(err, apperror.VaultCapacityExceeded) {
		t.Errorf("one byte over: called %v, %v", called, err)
	}
}
