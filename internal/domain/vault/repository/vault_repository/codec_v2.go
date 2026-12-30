package vault_repository

import (
	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/cryptobox"
)

// typedFields is the record of format 2 after its kind: title, notes, then the body; nil for an unknown kind.
func typedFields(e *vault.Entry) []wireField {
	common := []wireField{
		{prefix: 2, text: &e.Title, min: 1, max: 4 * vault.MaxTitle, chars: vault.MaxTitle},
		{prefix: 4, secret: &e.Notes, owner: vault.SecretNotes, max: vault.MaxNotes},
	}
	switch e.Kind {
	case vault.KindLogin:
		return append(common,
			wireField{prefix: 4, text: &e.URL, max: 4 * vault.MaxURL, chars: vault.MaxURL},
			wireField{prefix: 4, text: &e.Username, max: 4 * vault.MaxUsername, chars: vault.MaxUsername},
			wireField{prefix: 4, secret: &e.Password, owner: vault.SecretPassword, max: vault.MaxPassword, opaque: true})
	case vault.KindText:
		return append(common,
			wireField{prefix: 4, secret: &e.Text, owner: vault.SecretText, min: 1, max: vault.MaxText})
	case vault.KindFile:
		return append(common,
			wireField{prefix: 4, secret: &e.FileName, owner: vault.SecretFilename, min: 1, max: cryptobox.MaxPayload, leaf: true},
			wireField{prefix: 4, secret: &e.File, owner: vault.SecretFile, min: 1, max: vault.MaxFile, opaque: true})
	}
	return nil
}
