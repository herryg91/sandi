package safekeeping

import (
	"context"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
)

// Copy takes only the field and kind pairs below; anything else, and an empty value, never reaches the clipboard.
func (u *usecase) Copy(_ context.Context, id vault.EntryID, field CopyField) (ClipboardNotice, error) {
	u.vault.Touch()
	s, err := u.vault.Settings()
	if err != nil {
		return ClipboardNotice{}, err
	}
	e, err := u.vault.Entry(id)
	if err != nil {
		return ClipboardNotice{}, err
	}
	var value []byte
	var what string
	switch {
	case field == CopyFieldUsername && e.Kind == vault.KindLogin:
		what, value = "Username", []byte(e.Username)
	case field == CopyFieldPassword && e.Kind == vault.KindLogin:
		what = "Password"
		value, err = u.vault.Reveal(id, vault.SecretPassword)
	case field == CopyFieldText && e.Kind == vault.KindText && !u.clip.Guarded():
		return ClipboardNotice{}, apperror.New(apperror.ClipboardUnavailable, "")
	case field == CopyFieldText && e.Kind == vault.KindText:
		what = "Secret text"
		value, err = u.vault.Reveal(id, vault.SecretText)
	default:
		return ClipboardNotice{}, apperror.New(apperror.EntryKindInvalid, "")
	}
	if err != nil {
		return ClipboardNotice{}, err
	}
	defer clear(value)
	if len(value) == 0 {
		return ClipboardNotice{}, apperror.New(apperror.EntrySecretRequired, "There is nothing to copy")
	}
	at, err := u.clip.Copy(value, s.ClipboardClear)
	if err != nil {
		return ClipboardNotice{}, err
	}
	return ClipboardNotice{What: what, ClearsAt: at}, nil
}

func (u *usecase) CanCopyText() bool { return u.clip.Guarded() }
