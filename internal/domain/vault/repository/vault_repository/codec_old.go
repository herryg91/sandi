package vault_repository

import (
	"encoding/binary"
	"time"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/cryptobox"
	"github.com/herryg91/sandi/internal/pkg/memseal"
)

func legacyFields(item *vault.Item, c *vault.Credential, version uint16) []wireField {
	common := itemFields(item)
	title, url, notes := common[0], common[1], common[2]
	body := credentialFields(c)
	if body == nil {
		return nil
	}
	if version == cryptobox.VersionLogin {
		title.prefix = 4
		return []wireField{title, url, body[1], body[2], notes}
	}
	fields := []wireField{title, notes}
	if c.Kind == vault.KindLogin {
		fields = append(fields, url)
	}
	return append(fields, body[1:]...)
}

func decodeOldItems(p []byte, box *memseal.Box, version uint16, count int, v *vault.Vault) (int, error) {
	if count > (len(p)-payloadHeader)/(recordHead+2+1+4+4+1) {
		return 0, damagedPayload
	}
	v.Items = make([]vault.Item, 0, min(count, 1024))
	seen := map[vault.ID]bool{}
	at := payloadHeader
	for range count {
		if len(p)-at < recordHead || version == cryptobox.VersionTyped && len(p)-at == recordHead {
			return 0, damagedPayload
		}
		item := vault.Item{ID: vault.ID(p[at : at+16])}
		created := int64(binary.BigEndian.Uint64(p[at+16:])) // #nosec G115 -- signed Unix milliseconds
		updated := int64(binary.BigEndian.Uint64(p[at+24:])) // #nosec G115 -- signed Unix milliseconds
		at += recordHead
		if seen[item.ID] || updated < created {
			return 0, damagedPayload
		}
		seen[item.ID] = true
		item.CreatedAt, item.UpdatedAt = time.UnixMilli(created).UTC(), time.UnixMilli(updated).UTC()
		c := vault.Credential{ID: item.ID, Kind: vault.KindLogin}
		if version == cryptobox.VersionTyped {
			c.Kind = vault.CredentialKind(p[at])
			at++
		}
		fields := legacyFields(&item, &c, version)
		if fields == nil {
			return 0, damagedPayload
		}
		n, short, err := readFields(p[at:], box, item.ID, fields)
		if err != nil {
			return 0, err
		}
		at += n
		c.Short = short
		if c.Kind == vault.KindFile {
			c.FileSize = len(c.File) - memseal.Overhead
		}
		item.Credentials = []vault.Credential{c}
		v.Items = append(v.Items, item)
	}
	return at, nil
}
