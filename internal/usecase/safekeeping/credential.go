package safekeeping

import (
	"context"

	"github.com/herryg91/sandi/internal/domain/vault"
)

func (u *usecase) Credential(_ context.Context, id vault.ID) (vault.CredentialView, error) {
	u.vault.Touch()
	item, c, err := u.vault.Credential(id)
	if err != nil {
		return vault.CredentialView{}, err
	}
	itemView, err := u.itemView(item)
	if err != nil {
		return vault.CredentialView{}, err
	}
	summary := c.Summary()
	view := vault.CredentialView{
		ItemView: itemView, Credential: summary, Username: c.Username, FileSize: c.FileSize,
		CanReveal:   c.Kind != vault.KindFile && summary.HasSecret,
		CanCopy:     u.CanCopy(summary),
		CanDownload: c.Kind == vault.KindFile,
	}
	if c.Kind == vault.KindFile {
		name, err := u.vault.Reveal(c.ID, vault.SecretFilename)
		if err != nil {
			clear(view.Notes)
			return vault.CredentialView{}, err
		}
		view.FileName = string(name)
		clear(name)
	}
	return view, nil
}

func (u *usecase) RevealPassword(_ context.Context, id vault.ID) ([]byte, error) {
	u.vault.Touch()
	return u.vault.Reveal(id, vault.SecretPassword)
}

func (u *usecase) RevealText(_ context.Context, id vault.ID) ([]byte, error) {
	u.vault.Touch()
	return u.vault.Reveal(id, vault.SecretText)
}

func (u *usecase) AddCredential(ctx context.Context, item vault.ID, input vault.CredentialInput) (vault.SaveOutcome, error) {
	return u.vault.AddCredential(ctx, item, input)
}

func (u *usecase) UpdateCredential(ctx context.Context, id vault.ID, input vault.CredentialInput) (vault.SaveOutcome, error) {
	return u.vault.UpdateCredential(ctx, id, input)
}

func (u *usecase) DeleteCredential(ctx context.Context, id vault.ID) (vault.SaveOutcome, error) {
	return u.vault.DeleteCredential(ctx, id)
}
