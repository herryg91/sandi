package safekeeping

import (
	"context"

	"github.com/herryg91/onepass/internal/domain/vault"
	"github.com/herryg91/onepass/internal/pkg/passgen"
)

// GeneratePassword returns a new password the caller zeroes (FR-017, FR-018).
func (u *usecase) GeneratePassword(_ context.Context, opt vault.GeneratorSettings) ([]byte, error) {
	u.vault.Touch()
	return passgen.Generate(passgen.Options{
		Length: opt.Length, Upper: opt.Upper, Lower: opt.Lower, Digits: opt.Digits, Symbols: opt.Symbols,
	})
}

// CopyGenerated copies a generated password with the same clear time as Copy (FR-019).
func (u *usecase) CopyGenerated(_ context.Context, password []byte) (ClipboardNotice, error) {
	u.vault.Touch()
	s, err := u.vault.Settings()
	if err != nil {
		return ClipboardNotice{}, err
	}
	at, err := u.clip.Copy(password, s.ClipboardClear)
	if err != nil {
		return ClipboardNotice{}, err
	}
	return ClipboardNotice{What: "Password", ClearsAt: at}, nil
}
