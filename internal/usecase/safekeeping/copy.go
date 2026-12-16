package safekeeping

import (
	"context"

	"github.com/herryg91/onepass/internal/domain/vault"
)

// Copy opens one field, hands it to the clipboard with the vault's clear time, and zeroes it (FR-014, FR-015).
func (u *usecase) Copy(_ context.Context, id vault.EntryID, field CopyField) (ClipboardNotice, error) {
	u.vault.Touch()
	s, err := u.vault.Settings()
	if err != nil {
		return ClipboardNotice{}, err
	}
	var value []byte
	what := "Password"
	if field == CopyFieldUsername {
		e, err := u.vault.Entry(id)
		if err != nil {
			return ClipboardNotice{}, err
		}
		value = []byte(e.Username)
		what = "Username"
	} else {
		value, err = u.vault.Reveal(id, vault.SecretPassword)
		if err != nil {
			return ClipboardNotice{}, err
		}
	}
	defer clear(value)
	at, err := u.clip.Copy(value, s.ClipboardClear)
	if err != nil {
		return ClipboardNotice{}, err
	}
	return ClipboardNotice{What: what, ClearsAt: at}, nil
}
