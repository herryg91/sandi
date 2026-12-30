package vault

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	"github.com/herryg91/sandi/internal/pkg/apperror"
)

// Summaries applies data-model.md "Search rule": every word of query, in title, URL or username; sorted by title, then username.
func (v *vault) Summaries(query string) ([]EntrySummary, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if !v.state.Open() {
		return nil, errLocked
	}
	words := strings.Fields(strings.ToLower(query))
	out := []EntrySummary{}
	for _, e := range v.data.Entries {
		hay := strings.ToLower(e.Title + "\n" + e.URL + "\n" + e.Username)
		match := true
		for _, w := range words {
			if !strings.Contains(hay, w) {
				match = false
				break
			}
		}
		if match {
			out = append(out, e.Summary())
		}
	}
	slices.SortStableFunc(out, func(a, b EntrySummary) int {
		return cmp.Or(
			cmp.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title)),
			cmp.Compare(strings.ToLower(a.Username), strings.ToLower(b.Username)),
		)
	})
	return out, nil
}

func (v *vault) Entry(id EntryID) (Entry, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if !v.state.Open() {
		return Entry{}, errLocked
	}
	i, err := v.find(id)
	if err != nil {
		return Entry{}, err
	}
	return v.data.Entries[i], nil
}

func (v *vault) Reveal(id EntryID, field SecretField) ([]byte, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if !v.state.Open() {
		return nil, errLocked
	}
	i, err := v.find(id)
	if err != nil {
		return nil, err
	}
	e := v.data.Entries[i]
	var secret Secret
	switch {
	case field == SecretNotes:
		secret = e.Notes
	case field == SecretPassword && e.Kind == KindLogin:
		secret = e.Password
	case field == SecretText && e.Kind == KindText:
		secret = e.Text
	case field == SecretFilename && e.Kind == KindFile:
		secret = e.FileName
	default:
		// Other pairs do not exist, and a file's bytes leave only through a download.
		return nil, apperror.New(apperror.EntryKindInvalid, "")
	}
	return v.repo.Reveal(SecretOwner{Entry: id, Field: field}, secret)
}

func (v *vault) AddEntry(ctx context.Context, in EntryInput) (SaveOutcome, error) {
	v.saving.Lock()
	defer v.saving.Unlock()
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.ready(); err != nil {
		return SaveOutcome{}, err
	}
	if err := in.validate(); err != nil {
		return SaveOutcome{}, err
	}
	if in.Kind == KindText && len(in.Text) == 0 || in.Kind == KindFile && in.FileDraft == 0 {
		return SaveOutcome{}, apperror.New(apperror.EntrySecretRequired, "")
	}
	if len(v.data.Entries) >= MaxEntries {
		return SaveOutcome{}, errTooManyEntries
	}
	id, err := v.repo.NewEntryID()
	if err != nil {
		return SaveOutcome{}, err
	}
	if in.Kind == KindFile && v.editor != nil {
		// The file is sealed for the ID reserved when it was chosen, which must still be free.
		id = v.editor.entry
	}
	if _, err := v.find(id); err == nil {
		return SaveOutcome{}, apperror.New(apperror.EntryFileUnreadable, "")
	}
	now := time.Now().UTC()
	e, err := v.fill(Entry{ID: id, Kind: in.Kind, CreatedAt: now, UpdatedAt: now}, in)
	if err != nil {
		return SaveOutcome{}, err
	}
	next := Vault{Settings: v.data.Settings, Entries: append(slices.Clone(v.data.Entries), e)}
	v.lastActive = time.Now()
	return v.save(ctx, pendingSave{
		op: SaveOperation{Vault: next}, desc: "Added " + e.Title, from: v.state,
		entry: e.Summary(),
	}, "")
}

func (v *vault) UpdateEntry(ctx context.Context, id EntryID, in EntryInput) (SaveOutcome, error) {
	v.saving.Lock()
	defer v.saving.Unlock()
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.ready(); err != nil {
		return SaveOutcome{}, err
	}
	if err := in.validate(); err != nil {
		return SaveOutcome{}, err
	}
	i, err := v.find(id)
	if err != nil {
		return SaveOutcome{}, err
	}
	if v.data.Entries[i].Kind != in.Kind {
		return SaveOutcome{}, apperror.New(apperror.EntryKindInvalid, "")
	}
	e, err := v.fill(v.data.Entries[i], in)
	if err != nil {
		return SaveOutcome{}, err
	}
	// Never before CreatedAt, which another device with a clock ahead may have written: the file
	// format requires updated ≥ created, and a vault that breaks it does not open.
	e.UpdatedAt = time.Now().UTC()
	if e.UpdatedAt.Before(e.CreatedAt) {
		e.UpdatedAt = e.CreatedAt
	}
	next := Vault{Settings: v.data.Settings, Entries: slices.Clone(v.data.Entries)}
	next.Entries[i] = e
	v.lastActive = time.Now()
	return v.save(ctx, pendingSave{
		op: SaveOperation{Vault: next}, desc: "Edited " + e.Title, from: v.state,
		entry: e.Summary(),
	}, "")
}

func (v *vault) DeleteEntry(ctx context.Context, id EntryID) (SaveOutcome, error) {
	v.saving.Lock()
	defer v.saving.Unlock()
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.ready(); err != nil {
		return SaveOutcome{}, err
	}
	i, err := v.find(id)
	if err != nil {
		return SaveOutcome{}, err
	}
	title := v.data.Entries[i].Title
	next := Vault{Settings: v.data.Settings, Entries: slices.Delete(slices.Clone(v.data.Entries), i, i+1)}
	v.lastActive = time.Now()
	return v.save(ctx, pendingSave{op: SaveOperation{Vault: next}, desc: "Deleted " + title, from: v.state}, "")
}
