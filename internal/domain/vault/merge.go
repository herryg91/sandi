package vault

import (
	"context"
	"fmt"
	"time"

	"github.com/herryg91/sandi/internal/pkg/apperror"
)

// MergePlan is what a merge will save. MovedURLs go from a URL field to the notes.
type MergePlan struct {
	Keep        ID
	Title, URL  string
	Folder      ID
	Credentials []CredentialSummary
	MovedURLs   []string
	JoinNotes   bool
}

// PlanMerge writes nothing and opens nothing.
func (v *vault) PlanMerge(keep ID, ids []ID) (MergePlan, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if !v.state.Open() {
		return MergePlan{}, errLocked
	}
	plan, _, _, err := v.planMerge(keep, ids)
	return plan, err
}

// MergeItems works the plan out again from the vault and opens only the notes, which it joins.
func (v *vault) MergeItems(ctx context.Context, keep ID, ids []ID) (SaveOutcome, error) {
	v.saving.Lock()
	defer v.saving.Unlock()
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.ready(); err != nil {
		return SaveOutcome{}, err
	}
	plan, merged, sources, err := v.planMerge(keep, ids)
	if err != nil {
		return SaveOutcome{}, err
	}
	notes := make([]byte, 0, MaxNotes)
	defer func() { clear(notes) }()
	appendNote := func(text []byte, separator string) error {
		if len(text) == 0 {
			return nil
		}
		if len(notes) == 0 {
			separator = ""
		}
		if len(notes)+len(separator)+len(text) > MaxNotes {
			return apperror.New(apperror.MergeNotesTooLong, "")
		}
		notes = append(notes, separator...)
		notes = append(notes, text...)
		return nil
	}
	for _, item := range sources {
		if len(item.Notes) == 0 {
			continue
		}
		n, err := v.repo.Reveal(SecretOwner{ID: item.ID, Field: SecretNotes}, item.Notes)
		if err != nil {
			return SaveOutcome{}, err
		}
		err = appendNote(n, "\n\n")
		clear(n)
		if err != nil {
			return SaveOutcome{}, err
		}
	}
	for i, text := range plan.MovedURLs {
		sep := "\n"
		if i == 0 {
			sep = "\n\n"
		}
		if err := appendNote([]byte(text), sep); err != nil {
			return SaveOutcome{}, err
		}
	}
	merged.Notes, err = v.repo.Seal(SecretOwner{ID: keep, Field: SecretNotes}, notes)
	if err != nil {
		return SaveOutcome{}, err
	}
	selected := make(map[ID]bool, len(ids))
	for _, id := range ids {
		selected[id] = true
	}
	now := time.Now().UTC()
	merged.UpdatedAt = later(now, merged.CreatedAt)
	next := v.data
	next.Items = make([]Item, 0, len(v.data.Items)-len(ids)+1)
	for _, item := range v.data.Items {
		switch {
		case item.ID == keep:
			next.Items = append(next.Items, merged)
		case !selected[item.ID]:
			next.Items = append(next.Items, item)
		}
	}
	v.lastActive = now
	return v.save(ctx, pendingSave{op: SaveOperation{Vault: next}, from: v.state, item: merged.Summary(), folder: merged.Folder,
		desc: fmt.Sprintf("Merged %d items into %s", len(ids), merged.Title)}, "")
}
