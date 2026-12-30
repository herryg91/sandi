package safekeeping

import (
	"context"

	"github.com/herryg91/sandi/internal/domain/vault"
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
	view := EntryView{
		Summary: e.Summary(), Notes: notes, CreatedAt: e.CreatedAt, UpdatedAt: e.UpdatedAt,
		CanReveal:   e.Kind != vault.KindFile && e.Summary().HasSecret,
		CanCopy:     e.Kind == vault.KindLogin && e.Summary().HasSecret || e.Kind == vault.KindText && u.clip.Guarded(),
		CanDownload: e.Kind == vault.KindFile,
		FileSize:    e.FileSize,
	}
	if e.Kind != vault.KindFile {
		return view, nil
	}
	name, err := u.vault.Reveal(id, vault.SecretFilename)
	if err != nil {
		clear(notes)
		return EntryView{}, err
	}
	// S7: the name becomes a string for its label.
	view.FileName = string(name)
	clear(name)
	return view, nil
}

func (u *usecase) RevealPassword(_ context.Context, id vault.EntryID) ([]byte, error) {
	u.vault.Touch()
	return u.vault.Reveal(id, vault.SecretPassword)
}

func (u *usecase) RevealText(_ context.Context, id vault.EntryID) ([]byte, error) {
	u.vault.Touch()
	return u.vault.Reveal(id, vault.SecretText)
}

func (u *usecase) AddEntry(ctx context.Context, in vault.EntryInput) (vault.SaveOutcome, error) {
	return u.vault.AddEntry(ctx, in)
}

func (u *usecase) UpdateEntry(ctx context.Context, id vault.EntryID, in vault.EntryInput) (vault.SaveOutcome, error) {
	return u.vault.UpdateEntry(ctx, id, in)
}

func (u *usecase) DeleteEntry(ctx context.Context, id vault.EntryID) (vault.SaveOutcome, error) {
	return u.vault.DeleteEntry(ctx, id)
}
