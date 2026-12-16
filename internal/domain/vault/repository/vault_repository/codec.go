package vault_repository

import (
	"encoding/binary"
	"time"
	"unicode/utf8"

	"github.com/herryg91/onepass/internal/domain/vault"
	"github.com/herryg91/onepass/internal/pkg/apperror"
	"github.com/herryg91/onepass/internal/pkg/memseal"
)

// Payload layout v1, contracts/vault-format.md "Payload" and "Entry" (research R7).
const (
	payloadVersion = 1
	payloadHeader  = 15
	entryFixed     = 16 + 8 + 8 + 5*4
	padBlock       = 1024
)

// encodePayload writes v into locked memory, opening one secret at a time, and hands the payload to fn.
func encodePayload(v vault.Vault, box *memseal.Box, fn func(payload []byte) error) error {
	size := payloadHeader
	for _, e := range v.Entries {
		size += entryFixed + len(e.Title) + len(e.URL) + len(e.Username)
		for _, s := range []vault.Secret{e.Password, e.Notes} {
			if len(s) > 0 {
				size += len(s) - memseal.Overhead
			}
		}
	}
	size = (size + padBlock - 1) / padBlock * padBlock
	return memseal.WithLocked(size, func(p []byte) error {
		clear(p)
		var flags byte
		for bit, on := range []bool{v.Settings.Generator.Upper, v.Settings.Generator.Lower, v.Settings.Generator.Digits, v.Settings.Generator.Symbols} {
			if on {
				flags |= 1 << bit
			}
		}
		binary.BigEndian.PutUint16(p[0:], payloadVersion)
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
			for _, text := range []string{e.Title, e.URL, e.Username} {
				binary.BigEndian.PutUint32(p[at:], uint32(len(text))) // #nosec G115 -- bounded by Settings.validate and the entry limits before any save
				at += 4 + copy(p[at+4:], text)
			}
			for _, f := range []struct {
				field  vault.SecretField
				secret vault.Secret
			}{{vault.SecretPassword, e.Password}, {vault.SecretNotes, e.Notes}} {
				if len(f.secret) == 0 {
					binary.BigEndian.PutUint32(p[at:], 0)
					at += 4
					continue
				}
				err := box.Use(f.secret, append(e.ID[:], f.field...), func(plain []byte) error {
					binary.BigEndian.PutUint32(p[at:], uint32(len(plain))) // #nosec G115 -- bounded by Settings.validate and the entry limits before any save
					at += 4 + copy(p[at+4:], plain)
					return nil
				})
				if err != nil {
					return err
				}
			}
		}
		return fn(p)
	})
}

// decodePayload checks every rule of the payload and seals each password and note under box as soon as it is read.
func decodePayload(p []byte, box *memseal.Box) (vault.Vault, error) {
	damaged := apperror.New(apperror.VaultWrongPasswordOrDamaged, "")
	if len(p) < padBlock || len(p)%padBlock != 0 || binary.BigEndian.Uint16(p[0:]) != payloadVersion {
		return vault.Vault{}, damaged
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
		if len(p)-at < entryFixed {
			return vault.Vault{}, damaged
		}
		var e vault.Entry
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
		for i, f := range []struct {
			min, max int
			runes    bool
		}{{1, vault.MaxTitle, true}, {0, vault.MaxURL, true}, {0, vault.MaxUsername, true}, {0, vault.MaxPassword, false}, {0, vault.MaxNotes, false}} {
			if len(p)-at < 4 {
				return vault.Vault{}, damaged
			}
			n := int(binary.BigEndian.Uint32(p[at:]))
			at += 4
			if n < 0 || n > len(p)-at {
				return vault.Vault{}, damaged
			}
			field := p[at : at+n]
			at += n
			count := len(field)
			if f.runes || i == 4 {
				if !utf8.Valid(field) {
					return vault.Vault{}, damaged
				}
			}
			if f.runes {
				count = utf8.RuneCount(field)
			}
			if count < f.min || count > f.max {
				return vault.Vault{}, damaged
			}
			switch i {
			case 0:
				e.Title = string(field)
			case 1:
				e.URL = string(field)
			case 2:
				e.Username = string(field)
			default:
				if n == 0 {
					continue
				}
				name := vault.SecretPassword
				if i == 4 {
					name = vault.SecretNotes
				}
				sealed, err := box.Seal(field, append(e.ID[:], name...))
				if err != nil {
					return vault.Vault{}, err
				}
				if i == 3 {
					e.Password = sealed
				} else {
					e.Notes = sealed
				}
			}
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
