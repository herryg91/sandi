package safekeeping

import (
	"context"

	"github.com/herryg91/onepass/internal/domain/vault"
)

func (u *usecase) ListEntries(_ context.Context, query string) ([]vault.EntrySummary, error) {
	u.vault.Touch()
	return u.vault.Summaries(query)
}

func (u *usecase) Entry(_ context.Context, id vault.EntryID) (EntryView, error) {
	u.vault.Touch()
	e, err := u.vault.Entry(id)
	if err != nil {
		return EntryView{}, err
	}
	notes, err := u.vault.Reveal(id, vault.SecretNotes)
	if err != nil {
		return EntryView{}, err
	}
	return EntryView{
		Summary:     vault.EntrySummary{ID: e.ID, Title: e.Title, URL: e.URL, Username: e.Username},
		HasPassword: len(e.Password) > 0,
		Notes:       notes,
		CreatedAt:   e.CreatedAt,
		UpdatedAt:   e.UpdatedAt,
	}, nil
}

func (u *usecase) RevealPassword(_ context.Context, id vault.EntryID) ([]byte, error) {
	u.vault.Touch()
	return u.vault.Reveal(id, vault.SecretPassword)
}

func (u *usecase) AddEntry(ctx context.Context, in vault.EntryInput) (vault.EntrySummary, error) {
	return u.vault.AddEntry(ctx, in)
}

func (u *usecase) UpdateEntry(ctx context.Context, id vault.EntryID, in vault.EntryInput) error {
	return u.vault.UpdateEntry(ctx, id, in)
}

func (u *usecase) DeleteEntry(ctx context.Context, id vault.EntryID) error {
	return u.vault.DeleteEntry(ctx, id)
}
