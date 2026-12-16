package vault

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"
)

// Summaries applies data-model.md "Search rule": every word of query, in title, URL or username; sorted by title, then username.
func (v *vault) Summaries(query string) ([]EntrySummary, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.state != StateUnlocked && v.state != StateConflict {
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
			out = append(out, EntrySummary{ID: e.ID, Title: e.Title, URL: e.URL, Username: e.Username})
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
	if v.state != StateUnlocked && v.state != StateConflict {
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
	if v.state != StateUnlocked && v.state != StateConflict {
		return nil, errLocked
	}
	i, err := v.find(id)
	if err != nil {
		return nil, err
	}
	secret := v.data.Entries[i].Password
	if field == SecretNotes {
		secret = v.data.Entries[i].Notes
	}
	return v.repo.Reveal(SecretOwner{Entry: id, Field: field}, secret)
}

func (v *vault) AddEntry(ctx context.Context, in EntryInput) (EntrySummary, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.ready(); err != nil {
		return EntrySummary{}, err
	}
	if err := in.validate(); err != nil {
		return EntrySummary{}, err
	}
	if len(v.data.Entries) >= MaxEntries {
		return EntrySummary{}, errTooManyEntries
	}
	id, err := v.repo.NewEntryID()
	if err != nil {
		return EntrySummary{}, err
	}
	password, err := v.repo.Seal(SecretOwner{Entry: id, Field: SecretPassword}, in.Password)
	if err != nil {
		return EntrySummary{}, err
	}
	notes, err := v.repo.Seal(SecretOwner{Entry: id, Field: SecretNotes}, in.Notes)
	if err != nil {
		return EntrySummary{}, err
	}
	now := time.Now().UTC()
	e := Entry{
		ID: id, Title: strings.TrimSpace(in.Title), URL: in.URL, Username: in.Username,
		Password: password, Notes: notes, CreatedAt: now, UpdatedAt: now,
	}
	next := Vault{Settings: v.data.Settings, Entries: append(slices.Clone(v.data.Entries), e)}
	v.lastActive = time.Now()
	if err := v.save(ctx, next, "Added "+e.Title); err != nil {
		return EntrySummary{}, err
	}
	return EntrySummary{ID: e.ID, Title: e.Title, URL: e.URL, Username: e.Username}, nil
}

func (v *vault) UpdateEntry(ctx context.Context, id EntryID, in EntryInput) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.ready(); err != nil {
		return err
	}
	if err := in.validate(); err != nil {
		return err
	}
	i, err := v.find(id)
	if err != nil {
		return err
	}
	e := v.data.Entries[i]
	if in.PasswordChanged {
		e.Password, err = v.repo.Seal(SecretOwner{Entry: id, Field: SecretPassword}, in.Password)
		if err != nil {
			return err
		}
	}
	e.Notes, err = v.repo.Seal(SecretOwner{Entry: id, Field: SecretNotes}, in.Notes)
	if err != nil {
		return err
	}
	e.Title = strings.TrimSpace(in.Title)
	e.URL = in.URL
	e.Username = in.Username
	// Never before CreatedAt, which another device with a clock ahead may have written: the file
	// format requires updated ≥ created, and a vault that breaks it does not open.
	e.UpdatedAt = time.Now().UTC()
	if e.UpdatedAt.Before(e.CreatedAt) {
		e.UpdatedAt = e.CreatedAt
	}
	next := Vault{Settings: v.data.Settings, Entries: slices.Clone(v.data.Entries)}
	next.Entries[i] = e
	v.lastActive = time.Now()
	return v.save(ctx, next, "Edited "+e.Title)
}

func (v *vault) DeleteEntry(ctx context.Context, id EntryID) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.ready(); err != nil {
		return err
	}
	i, err := v.find(id)
	if err != nil {
		return err
	}
	title := v.data.Entries[i].Title
	next := Vault{Settings: v.data.Settings, Entries: slices.Delete(slices.Clone(v.data.Entries), i, i+1)}
	v.lastActive = time.Now()
	return v.save(ctx, next, "Deleted "+title)
}
