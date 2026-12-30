package vault_repository

import (
	"encoding/binary"
	"time"
	"unicode/utf8"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/cryptobox"
	"github.com/herryg91/sandi/internal/pkg/memseal"
)

// Payload layout shared by both formats, docs/vault-format.md "Payload".
const (
	payloadHeader = 15
	padBlock      = 1024
	maxPayload    = cryptobox.MaxPayload / padBlock * padBlock
	// recordHead is the ID and the two timestamps; the typed format adds the kind.
	recordHead = 16 + 8 + 8
)

// loginFields is the record of format 1, which holds logins only.
func loginFields(e *vault.Entry) []wireField {
	return []wireField{
		{prefix: 4, text: &e.Title, min: 1, max: 4 * vault.MaxTitle, chars: vault.MaxTitle},
		{prefix: 4, text: &e.URL, max: 4 * vault.MaxURL, chars: vault.MaxURL},
		{prefix: 4, text: &e.Username, max: 4 * vault.MaxUsername, chars: vault.MaxUsername},
		{prefix: 4, secret: &e.Password, owner: vault.SecretPassword, max: vault.MaxPassword, opaque: true},
		{prefix: 4, secret: &e.Notes, owner: vault.SecretNotes, max: vault.MaxNotes},
	}
}

// payloadSize is the padded length of v in the given format, from sealed lengths alone; it checks every limit on the way.
func payloadSize(v vault.Vault, version uint16) (int, error) {
	fields, head := loginFields, int64(recordHead)
	if version == cryptobox.VersionTyped {
		fields, head = typedFields, recordHead+1
	}
	size := int64(payloadHeader)
	for _, e := range v.Entries {
		if !e.BodyMatchesKind() || version == cryptobox.VersionLogin && e.Kind != vault.KindLogin {
			return 0, apperror.New(apperror.EntryKindInvalid, "")
		}
		size += head
		for _, f := range fields(&e) {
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
				return 0, apperror.New(apperror.EntrySecretRequired, "")
			case n < f.min:
				return 0, apperror.New(apperror.EntryTitleRequired, "")
			case n > f.max && f.min > 0 && f.secret != nil:
				return 0, apperror.New(apperror.EntrySecretTooLarge, "")
			case n > f.max:
				return 0, apperror.New(apperror.EntryFieldTooLong, "")
			}
			size += int64(f.prefix) + n
		}
		if size > maxPayload {
			return 0, apperror.New(apperror.VaultCapacityExceeded, "")
		}
	}
	return int((size + padBlock - 1) / padBlock * padBlock), nil
}

// encodePayload writes v into locked memory, opening one secret at a time, and hands the payload to fn.
func encodePayload(v vault.Vault, box *memseal.Box, version uint16, fn func(payload []byte) error) error {
	size, err := payloadSize(v, version)
	if err != nil {
		return err
	}
	fields := loginFields
	if version == cryptobox.VersionTyped {
		fields = typedFields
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
		binary.BigEndian.PutUint32(p[11:], uint32(len(v.Entries))) // #nosec G115 -- bounded by Settings.validate and the entry limits before any save
		at := payloadHeader
		for _, e := range v.Entries {
			at += copy(p[at:], e.ID[:])
			binary.BigEndian.PutUint64(p[at:], uint64(e.CreatedAt.UnixMilli()))
			binary.BigEndian.PutUint64(p[at+8:], uint64(e.UpdatedAt.UnixMilli()))
			at += 16
			if version == cryptobox.VersionTyped {
				p[at] = byte(e.Kind)
				at++
			}
			for _, f := range fields(&e) {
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

// decodePayload checks every rule of the format the header authenticated and seals each secret as soon as it is read.
func decodePayload(p []byte, box *memseal.Box, version uint16) (vault.Vault, error) {
	damaged := apperror.New(apperror.VaultWrongPasswordOrDamaged, "")
	if len(p) < padBlock || len(p)%padBlock != 0 || binary.BigEndian.Uint16(p[0:]) != version {
		return vault.Vault{}, damaged
	}
	fields, head := loginFields, recordHead
	if version == cryptobox.VersionTyped {
		fields, head = typedFields, recordHead+1
	}
	autoLock := binary.BigEndian.Uint32(p[2:])
	clip := binary.BigEndian.Uint16(p[6:])
	length := binary.BigEndian.Uint16(p[8:])
	flags := p[10]
	count := binary.BigEndian.Uint32(p[11:])
	if autoLock < 60 || autoLock > 3600 || autoLock%60 != 0 || clip < 10 || clip > 30 ||
		length < vault.MinGenLength || length > vault.MaxGenLength || flags&0x0F == 0 || flags&0xF0 != 0 || count > vault.MaxEntries {
		return vault.Vault{}, damaged
	}
	v := vault.Vault{
		Settings: vault.Settings{
			AutoLock:       time.Duration(autoLock) * time.Second,
			ClipboardClear: time.Duration(clip) * time.Second,
			Generator: vault.GeneratorSettings{
				Length: int(length), Upper: flags&1 != 0, Lower: flags&2 != 0, Digits: flags&4 != 0, Symbols: flags&8 != 0,
			},
		},
		Entries: make([]vault.Entry, 0, min(count, 1024)),
	}
	seen := map[vault.EntryID]bool{}
	at := payloadHeader
	for range count {
		if len(p)-at < head {
			return vault.Vault{}, damaged
		}
		e := vault.Entry{Kind: vault.KindLogin}
		at += copy(e.ID[:], p[at:at+16])
		created := int64(binary.BigEndian.Uint64(p[at:]))   // #nosec G115 -- a timestamp read back as written; any value is a valid time
		updated := int64(binary.BigEndian.Uint64(p[at+8:])) // #nosec G115 -- a timestamp read back as written; any value is a valid time
		at += 16
		if seen[e.ID] || updated < created {
			return vault.Vault{}, damaged
		}
		seen[e.ID] = true
		e.CreatedAt = time.UnixMilli(created).UTC()
		e.UpdatedAt = time.UnixMilli(updated).UTC()
		if version == cryptobox.VersionTyped {
			e.Kind = vault.EntryKind(p[at])
			at++
		}
		record := fields(&e)
		if record == nil {
			return vault.Vault{}, damaged
		}
		for _, f := range record {
			if len(p)-at < f.prefix {
				return vault.Vault{}, damaged
			}
			n := int64(binary.BigEndian.Uint16(p[at:]))
			if f.prefix == 4 {
				n = int64(binary.BigEndian.Uint32(p[at:]))
			}
			at += f.prefix
			if n < f.min || n > f.max || n > int64(len(p)-at) {
				return vault.Vault{}, damaged
			}
			value := p[at : at+int(n)]
			at += int(n)
			if !f.opaque && !utf8.Valid(value) || f.chars > 0 && utf8.RuneCount(value) > f.chars || f.leaf && !leafName(value) {
				return vault.Vault{}, damaged
			}
			if f.text != nil {
				*f.text = string(value)
				continue
			}
			if n == 0 {
				continue
			}
			sealed, err := box.Seal(value, append(e.ID[:], f.owner...))
			if err != nil {
				return vault.Vault{}, err
			}
			*f.secret = sealed
		}
		if e.Kind == vault.KindFile {
			e.FileSize = len(e.File) - memseal.Overhead
		}
		v.Entries = append(v.Entries, e)
	}
	// Padding: zero bytes up to the next multiple of 1,024, and no further.
	if len(p)-at >= padBlock {
		return vault.Vault{}, damaged
	}
	for _, b := range p[at:] {
		if b != 0 {
			return vault.Vault{}, damaged
		}
	}
	return v, nil
}
