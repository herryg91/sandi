package vault_repository

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"
	"time"

	"github.com/herryg91/onepass/internal/domain/vault"
	"github.com/herryg91/onepass/internal/pkg/apperror"
	"github.com/herryg91/onepass/internal/pkg/memseal"
)

func newBox(t testing.TB) *memseal.Box {
	t.Helper()
	b, err := memseal.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Destroy)
	return b
}

// sealedEntry builds an entry whose secrets are sealed under box, as the domain would hold it.
func sealedEntry(t testing.TB, box *memseal.Box, id byte, title, password, notes string) vault.Entry {
	t.Helper()
	e := vault.Entry{ID: vault.EntryID{id}, Title: title, URL: "https://example.com", Username: "sam@example.com",
		CreatedAt: time.UnixMilli(1_700_000_000_000).UTC(), UpdatedAt: time.UnixMilli(1_700_000_001_000).UTC()}
	for _, f := range []struct {
		field vault.SecretField
		plain string
		dst   *vault.Secret
	}{{vault.SecretPassword, password, &e.Password}, {vault.SecretNotes, notes, &e.Notes}} {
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

// encode returns a copy of the payload encodePayload produces for v.
func encode(t testing.TB, v vault.Vault, box *memseal.Box) []byte {
	t.Helper()
	var out []byte
	if err := encodePayload(v, box, func(p []byte) error { out = bytes.Clone(p); return nil }); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestCodec_RoundTrip(t *testing.T) {
	box := newBox(t)
	in := vault.Vault{Settings: vault.DefaultSettings, Entries: []vault.Entry{
		sealedEntry(t, box, 1, "GitHub", "fake-password-1", "fake note"),
		sealedEntry(t, box, 2, "Bank ✓", "", ""),
	}}
	p := encode(t, in, box)
	if len(p)%1024 != 0 {
		t.Fatalf("payload is %d bytes, not a multiple of 1024", len(p))
	}
	out, err := decodePayload(p, box)
	if err != nil {
		t.Fatal(err)
	}
	if out.Settings != in.Settings || len(out.Entries) != 2 {
		t.Fatalf("decoded %+v", out)
	}
	for i, e := range out.Entries {
		w := in.Entries[i]
		if e.ID != w.ID || e.Title != w.Title || e.URL != w.URL || e.Username != w.Username || !e.CreatedAt.Equal(w.CreatedAt) || !e.UpdatedAt.Equal(w.UpdatedAt) {
			t.Errorf("entry %d: %+v", i, e)
		}
		for _, f := range []struct {
			field    vault.SecretField
			got, was vault.Secret
		}{{vault.SecretPassword, e.Password, w.Password}, {vault.SecretNotes, e.Notes, w.Notes}} {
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
	one := vault.Vault{Settings: vault.DefaultSettings, Entries: []vault.Entry{sealedEntry(t, box, 1, "A", "p", "")}}
	three := vault.Vault{Settings: vault.DefaultSettings, Entries: []vault.Entry{
		sealedEntry(t, box, 1, "A", "p", ""), sealedEntry(t, box, 2, "B", "p", ""), sealedEntry(t, box, 3, "C", "p", "")}}
	if a, b := len(encode(t, one, box)), len(encode(t, three, box)); a != b {
		t.Errorf("1 entry: %d bytes, 3 entries: %d bytes", a, b)
	}
}

func TestCodec_RejectsBrokenRules(t *testing.T) {
	box := newBox(t)
	good := encode(t, vault.Vault{Settings: vault.DefaultSettings, Entries: []vault.Entry{sealedEntry(t, box, 1, "A", "p", "n")}}, box)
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
		if _, err := decodePayload(edit(bytes.Clone(good)), box); !apperror.Is(err, apperror.VaultWrongPasswordOrDamaged) {
			t.Errorf("%s: %v", name, err)
		}
	}
	dup := encode(t, vault.Vault{Settings: vault.DefaultSettings, Entries: []vault.Entry{
		sealedEntry(t, box, 1, "A", "", ""), sealedEntry(t, box, 1, "B", "", "")}}, box)
	if _, err := decodePayload(dup, box); !apperror.Is(err, apperror.VaultWrongPasswordOrDamaged) {
		t.Errorf("duplicate ID: %v", err)
	}
	long := encode(t, vault.Vault{Settings: vault.DefaultSettings, Entries: []vault.Entry{
		sealedEntry(t, box, 1, strings.Repeat("t", 201), "", "")}}, box)
	if _, err := decodePayload(long, box); !apperror.Is(err, apperror.VaultWrongPasswordOrDamaged) {
		t.Errorf("title 201: %v", err)
	}
}

// T18: random bytes into the payload decoder never panic.
func FuzzDecodePayload(f *testing.F) {
	box := newBox(f)
	f.Add(encode(f, vault.Vault{Settings: vault.DefaultSettings, Entries: []vault.Entry{sealedEntry(f, box, 1, "A", "p", "n")}}, box))
	f.Add(make([]byte, 1024))
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = decodePayload(data, box)
	})
}
