package safekeeping

import (
	"context"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
)

// Copy takes only the field and kind pairs below; anything else, and an empty value, never reaches the clipboard.
func (u *usecase) Copy(_ context.Context, id vault.ID, field CopyField) (ClipboardNotice, error) {
	u.vault.Touch()
	s, err := u.vault.Settings()
	if err != nil {
		return ClipboardNotice{}, err
	}
	item, c, err := u.vault.Credential(id)
	if err != nil {
		return ClipboardNotice{}, err
	}
	var value []byte
	var what string
	switch {
	case field == CopyFieldUsername && c.Kind == vault.KindLogin:
		what, value = "Username", []byte(c.Username)
	case field == CopyFieldPassword && c.Kind == vault.KindLogin:
		what = "Password"
		value, err = u.vault.Reveal(id, vault.SecretPassword)
	case field == CopyFieldText && c.Kind == vault.KindText && !u.CanCopy(c.Summary()):
		return ClipboardNotice{}, apperror.New(apperror.ClipboardUnavailable, "")
	case field == CopyFieldText && c.Kind == vault.KindText:
		what = "Secret text"
		value, err = u.vault.Reveal(id, vault.SecretText)
	default:
		return ClipboardNotice{}, apperror.New(apperror.ItemKindInvalid, "")
	}
	if err != nil {
		return ClipboardNotice{}, err
	}
	defer clear(value)
	if len(value) == 0 {
		return ClipboardNotice{}, apperror.New(apperror.ItemSecretRequired, "There is nothing to copy")
	}
	at, err := u.clip.Copy(value, s.ClipboardClear)
	if err != nil {
		return ClipboardNotice{}, err
	}
	if len(item.Credentials) > 1 && field != CopyFieldUsername {
		what = c.Summary().Name
	}
	return ClipboardNotice{What: what, ClearsAt: at}, nil
}

func (u *usecase) CanCopy(c vault.CredentialSummary) bool {
	return c.HasSecret && (c.Kind == vault.KindLogin || c.Kind == vault.KindText && (c.Short || u.clip.Guarded()))
}
