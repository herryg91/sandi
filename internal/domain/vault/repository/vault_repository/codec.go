package vault_repository

import (
	"bytes"
	"encoding/binary"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/cryptobox"
	"github.com/herryg91/sandi/internal/pkg/memseal"
)

const (
	payloadHeader  = 15
	folderHeader   = payloadHeader + 2
	recordHead     = 16 + 8 + 8
	itemHead       = recordHead + 16
	credentialHead = 16 + 1
	padBlock       = 1024
	maxPayload     = cryptobox.MaxPayload / padBlock * padBlock
)

var damagedPayload = apperror.New(apperror.VaultWrongPasswordOrDamaged, "")

func itemFields(item *vault.Item) []wireField {
	return []wireField{
		{prefix: 2, text: &item.Title, min: 1, max: 4 * vault.MaxTitle, chars: vault.MaxTitle},
		{prefix: 4, text: &item.URL, max: 4 * vault.MaxURL, chars: vault.MaxURL},
		{prefix: 4, secret: &item.Notes, owner: vault.SecretNotes, max: vault.MaxNotes},
	}
}

func credentialFields(c *vault.Credential) []wireField {
	name := wireField{prefix: 2, text: &c.Name, max: 4 * vault.MaxCredentialName, chars: vault.MaxCredentialName}
	switch c.Kind {
	case vault.KindLogin:
		return []wireField{name,
			{prefix: 4, text: &c.Username, max: 4 * vault.MaxUsername, chars: vault.MaxUsername},
			{prefix: 4, secret: &c.Password, owner: vault.SecretPassword, max: vault.MaxPassword, opaque: true},
		}
	case vault.KindText:
		return []wireField{name, {prefix: 4, secret: &c.Text, owner: vault.SecretText, min: 1, max: vault.MaxText}}
	case vault.KindFile:
		return []wireField{name,
			{prefix: 4, secret: &c.FileName, owner: vault.SecretFilename, min: 1, max: cryptobox.MaxPayload, leaf: true},
			{prefix: 4, secret: &c.File, owner: vault.SecretFile, min: 1, max: vault.MaxFile, opaque: true},
		}
	}
	return nil
}

func fieldsSize(fields []wireField) (int64, error) {
	var size int64
	for _, f := range fields {
		var n int64
		switch {
		case f.text != nil:
			if !utf8.ValidString(*f.text) || f.chars > 0 && utf8.RuneCountInString(*f.text) > f.chars {
				return 0, apperror.New(apperror.ItemFieldTooLong, "")
			}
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
	return size, nil
}

func payloadSize(v vault.Vault, version uint16) (int, error) {
	if version != cryptobox.VersionItems {
		return 0, apperror.New(apperror.VaultNewerVersion, "")
	}
	if len(v.Items) > vault.MaxItems || len(v.Folders) > vault.MaxFolders {
		return 0, apperror.New(apperror.VaultCapacityExceeded, "")
	}
	folders := make(map[vault.ID]bool, len(v.Folders))
	size := int64(folderHeader)
	for i, f := range v.Folders {
		if f.ID == (vault.ID{}) || folders[f.ID] || !utf8.ValidString(f.Name) ||
			f.Name == "" || utf8.RuneCountInString(f.Name) > vault.MaxFolderName ||
			slices.ContainsFunc(v.Folders[:i], func(other vault.Folder) bool { return strings.EqualFold(other.Name, f.Name) }) {
			return 0, damagedPayload
		}
		folders[f.ID] = true
		size += int64(16 + 2 + len(f.Name))
	}
	items := make(map[vault.ID]bool, len(v.Items))
	credentials := map[vault.ID]bool{}
	for _, item := range v.Items {
		if items[item.ID] || item.Folder != (vault.ID{}) && !folders[item.Folder] || item.UpdatedAt.Before(item.CreatedAt) {
			return 0, damagedPayload
		}
		items[item.ID] = true
		if len(item.Credentials) < 1 {
			return 0, apperror.New(apperror.ItemCredentialRequired, "")
		}
		if len(item.Credentials) > vault.MaxCredentials {
			return 0, apperror.New(apperror.ItemCredentialsFull, "")
		}
		n, err := fieldsSize(itemFields(&item))
		if err != nil {
			return 0, err
		}
		size += itemHead + n + 1
		for _, c := range item.Credentials {
			if credentials[c.ID] || !c.BodyMatchesKind() {
				return 0, apperror.New(apperror.ItemKindInvalid, "")
			}
			credentials[c.ID] = true
			n, err := fieldsSize(credentialFields(&c))
			if err != nil {
				return 0, err
			}
			size += credentialHead + n
		}
		if size > maxPayload {
			return 0, apperror.New(apperror.VaultCapacityExceeded, "")
		}
	}
	return int((size + padBlock - 1) / padBlock * padBlock), nil
}

func writeFields(p []byte, box *memseal.Box, id vault.ID, fields []wireField) (int, error) {
	at := 0
	for _, f := range fields {
		start := at + f.prefix
		n := 0
		switch {
		case f.text != nil:
			n = copy(p[start:], *f.text)
		case len(*f.secret) > 0:
			if err := box.Use(*f.secret, append(id[:], f.owner...), func(plain []byte) error {
				n = copy(p[start:], plain)
				return nil
			}); err != nil {
				return 0, err
			}
		}
		if f.prefix == 2 {
			binary.BigEndian.PutUint16(p[at:], uint16(n)) // #nosec G115 -- bounded by field limits
		} else {
			binary.BigEndian.PutUint32(p[at:], uint32(n)) // #nosec G115 -- bounded by field limits
		}
		at = start + n
	}
	return at, nil
}

func encodePayload(v vault.Vault, box *memseal.Box, version uint16, fn func([]byte) error) error {
	size, err := payloadSize(v, version)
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
		binary.BigEndian.PutUint16(p, version)
		binary.BigEndian.PutUint32(p[2:], uint32(v.Settings.AutoLock/time.Second))       // #nosec G115 -- validated Settings
		binary.BigEndian.PutUint16(p[6:], uint16(v.Settings.ClipboardClear/time.Second)) // #nosec G115 -- validated Settings
		binary.BigEndian.PutUint16(p[8:], uint16(v.Settings.Generator.Length))           // #nosec G115 -- validated Settings
		p[10] = flags
		binary.BigEndian.PutUint32(p[11:], uint32(len(v.Items)))              // #nosec G115 -- bounded item count
		binary.BigEndian.PutUint16(p[payloadHeader:], uint16(len(v.Folders))) // #nosec G115 -- bounded folder count
		at := folderHeader
		for _, f := range v.Folders {
			at += copy(p[at:], f.ID[:])
			binary.BigEndian.PutUint16(p[at:], uint16(len(f.Name))) // #nosec G115 -- bounded folder name
			at += 2 + copy(p[at+2:], f.Name)
		}
		for _, item := range v.Items {
			at += copy(p[at:], item.ID[:])
			binary.BigEndian.PutUint64(p[at:], uint64(item.CreatedAt.UnixMilli()))
			binary.BigEndian.PutUint64(p[at+8:], uint64(item.UpdatedAt.UnixMilli()))
			at += 16
			at += copy(p[at:], item.Folder[:])
			n, err := writeFields(p[at:], box, item.ID, itemFields(&item))
			if err != nil {
				return err
			}
			at += n
			p[at] = byte(len(item.Credentials)) // #nosec G115 -- bounded credential count
			at++
			for _, c := range item.Credentials {
				at += copy(p[at:], c.ID[:])
				p[at] = byte(c.Kind)
				at++
				n, err := writeFields(p[at:], box, c.ID, credentialFields(&c))
				if err != nil {
					return err
				}
				at += n
			}
		}
		return fn(p)
	})
}

func readFields(p []byte, box *memseal.Box, id vault.ID, fields []wireField) (at int, short bool, err error) {
	for _, f := range fields {
		if len(p)-at < f.prefix {
			return 0, false, damagedPayload
		}
		n := int64(binary.BigEndian.Uint16(p[at:]))
		if f.prefix == 4 {
			n = int64(binary.BigEndian.Uint32(p[at:]))
		}
		at += f.prefix
		if n < f.min || n > f.max || n > int64(len(p)-at) {
			return 0, false, damagedPayload
		}
		value := p[at : at+int(n)]
		at += int(n)
		if !f.opaque && !utf8.Valid(value) || f.chars > 0 && utf8.RuneCount(value) > f.chars || f.leaf && !leafName(value) {
			return 0, false, damagedPayload
		}
		if f.text != nil {
			*f.text = string(value)
		} else if n > 0 {
			sealed, err := box.Seal(value, append(id[:], f.owner...))
			if err != nil {
				return 0, false, err
			}
			*f.secret = sealed
			if f.owner == vault.SecretText {
				short = vault.ShortText(value)
			}
		}
	}
	return at, short, nil
}

func decodePayload(p []byte, box *memseal.Box, version uint16) (vault.Vault, error) {
	if len(p) < padBlock || len(p) > maxPayload || len(p)%padBlock != 0 || binary.BigEndian.Uint16(p) != version {
		return vault.Vault{}, damagedPayload
	}
	autoLock := binary.BigEndian.Uint32(p[2:])
	clip := binary.BigEndian.Uint16(p[6:])
	length := binary.BigEndian.Uint16(p[8:])
	flags := p[10]
	count := binary.BigEndian.Uint32(p[11:])
	if autoLock < 60 || autoLock > 3600 || autoLock%60 != 0 || clip < 10 || clip > 30 ||
		length < vault.MinGenLength || length > vault.MaxGenLength || flags&0x0F == 0 || flags&0xF0 != 0 || count > vault.MaxItems {
		return vault.Vault{}, damagedPayload
	}
	v := vault.Vault{Settings: vault.Settings{
		AutoLock:       time.Duration(autoLock) * time.Second,
		ClipboardClear: time.Duration(clip) * time.Second,
		Generator: vault.GeneratorSettings{
			Length: int(length), Upper: flags&1 != 0, Lower: flags&2 != 0, Digits: flags&4 != 0, Symbols: flags&8 != 0,
		},
	}}
	var at int
	var err error
	switch version {
	case cryptobox.VersionLogin, cryptobox.VersionTyped:
		at, err = decodeOldItems(p, box, version, int(count), &v)
	case cryptobox.VersionItems:
		at, err = decodeItems(p, box, int(count), &v)
	default:
		err = damagedPayload
	}
	if err != nil {
		return vault.Vault{}, err
	}
	if rest := p[at:]; len(rest) >= padBlock || bytes.Count(rest, []byte{0}) != len(rest) {
		return vault.Vault{}, damagedPayload
	}
	return v, nil
}

func decodeItems(p []byte, box *memseal.Box, count int, v *vault.Vault) (int, error) {
	nFolders := int(binary.BigEndian.Uint16(p[payloadHeader:]))
	if nFolders > vault.MaxFolders || nFolders > (len(p)-folderHeader)/19 {
		return 0, damagedPayload
	}
	folders := make(map[vault.ID]bool, nFolders)
	at := folderHeader
	for range nFolders {
		if len(p)-at < 18 {
			return 0, damagedPayload
		}
		folder := vault.Folder{ID: vault.ID(p[at : at+16])}
		size := int(binary.BigEndian.Uint16(p[at+16:]))
		at += 18
		if size < 1 || size > 4*vault.MaxFolderName || size > len(p)-at || folder.ID == (vault.ID{}) || folders[folder.ID] {
			return 0, damagedPayload
		}
		folder.Name = string(p[at : at+size])
		at += size
		if !utf8.ValidString(folder.Name) || utf8.RuneCountInString(folder.Name) > vault.MaxFolderName ||
			slices.ContainsFunc(v.Folders, func(other vault.Folder) bool { return strings.EqualFold(other.Name, folder.Name) }) {
			return 0, damagedPayload
		}
		folders[folder.ID] = true
		v.Folders = append(v.Folders, folder)
	}
	const smallestItem = itemHead + 2 + 1 + 4 + 4 + 1 + credentialHead + 2 + 4 + 1
	if count > (len(p)-at)/smallestItem {
		return 0, damagedPayload
	}
	v.Items = make([]vault.Item, 0, min(count, 1024))
	items, credentials := map[vault.ID]bool{}, map[vault.ID]bool{}
	for range count {
		if len(p)-at < itemHead {
			return 0, damagedPayload
		}
		item := vault.Item{ID: vault.ID(p[at : at+16]), Folder: vault.ID(p[at+32 : at+48])}
		created := int64(binary.BigEndian.Uint64(p[at+16:])) // #nosec G115 -- signed Unix milliseconds
		updated := int64(binary.BigEndian.Uint64(p[at+24:])) // #nosec G115 -- signed Unix milliseconds
		at += itemHead
		if items[item.ID] || updated < created || item.Folder != (vault.ID{}) && !folders[item.Folder] {
			return 0, damagedPayload
		}
		items[item.ID] = true
		item.CreatedAt, item.UpdatedAt = time.UnixMilli(created).UTC(), time.UnixMilli(updated).UTC()
		n, _, err := readFields(p[at:], box, item.ID, itemFields(&item))
		if err != nil {
			return 0, err
		}
		at += n
		if at >= len(p) {
			return 0, damagedPayload
		}
		nCred := int(p[at])
		at++
		if nCred < 1 || nCred > vault.MaxCredentials || nCred > (len(p)-at)/(credentialHead+2+4+1) {
			return 0, damagedPayload
		}
		item.Credentials = make([]vault.Credential, 0, nCred)
		for range nCred {
			if len(p)-at < credentialHead {
				return 0, damagedPayload
			}
			c := vault.Credential{ID: vault.ID(p[at : at+16]), Kind: vault.CredentialKind(p[at+16])}
			at += credentialHead
			fields := credentialFields(&c)
			if credentials[c.ID] || fields == nil {
				return 0, damagedPayload
			}
			credentials[c.ID] = true
			n, short, err := readFields(p[at:], box, c.ID, fields)
			if err != nil {
				return 0, err
			}
			at += n
			c.Short = short
			if c.Kind == vault.KindFile {
				c.FileSize = len(c.File) - memseal.Overhead
			}
			item.Credentials = append(item.Credentials, c)
		}
		v.Items = append(v.Items, item)
	}
	return at, nil
}
