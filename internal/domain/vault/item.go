package vault

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	"github.com/herryg91/sandi/internal/pkg/apperror"
)

// ListItems sorts by title, then by the stored order (data-model.md "What the screens get").
func (v *vault) ListItems(query string, folder *ID) (Listing, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if !v.state.Open() {
		return Listing{}, errLocked
	}
	words := strings.Fields(strings.ToLower(query))
	found := func(text string) bool {
		return !slices.ContainsFunc(words, func(w string) bool { return !strings.Contains(text, w) })
	}
	out := Listing{Rows: make([]ItemSummary, 0, len(v.data.Items)), AllCount: len(v.data.Items)}
	counts := make(map[ID]int, len(v.data.Folders))
	for _, item := range v.data.Items {
		counts[item.Folder]++
		outer := strings.ToLower(item.Title + "\n" + item.URL)
		inOuter := found(outer)
		if !inOuter {
			var all strings.Builder
			all.WriteString(outer)
			for _, c := range item.Credentials {
				all.WriteString("\n" + strings.ToLower(c.Name) + "\n" + strings.ToLower(c.Username))
			}
			if !found(all.String()) {
				continue
			}
		}
		if folder != nil && item.Folder != *folder {
			if len(words) > 0 {
				out.Elsewhere++
			}
			continue
		}
		row := item.Summary()
		row.Open = len(item.Credentials) > 1 && !inOuter
		out.Rows = append(out.Rows, row)
	}
	slices.SortStableFunc(out.Rows, func(a, b ItemSummary) int {
		return cmp.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title))
	})
	out.UnfiledCount = counts[ID{}]
	out.Folders = make([]FolderSummary, 0, len(v.data.Folders))
	for _, f := range v.data.Folders {
		out.Folders = append(out.Folders, FolderSummary{ID: f.ID, Name: f.Name, Count: counts[f.ID]})
	}
	slices.SortStableFunc(out.Folders, func(a, b FolderSummary) int {
		return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return out, nil
}

func (v *vault) Item(id ID) (Item, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if !v.state.Open() {
		return Item{}, errLocked
	}
	i, err := v.find(id)
	if err != nil {
		return Item{}, err
	}
	item := v.data.Items[i]
	item.Credentials = slices.Clone(item.Credentials)
	return item, nil
}

func (v *vault) Reveal(id ID, field SecretField) ([]byte, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if !v.state.Open() {
		return nil, errLocked
	}
	if field == SecretNotes {
		i, err := v.find(id)
		if err != nil {
			return nil, err
		}
		return v.repo.Reveal(SecretOwner{ID: id, Field: field}, v.data.Items[i].Notes)
	}
	i, j, err := v.findCredential(id)
	if err != nil {
		return nil, err
	}
	c := v.data.Items[i].Credentials[j]
	var secret Secret
	switch {
	case field == SecretPassword && c.Kind == KindLogin:
		secret = c.Password
	case field == SecretText && c.Kind == KindText:
		secret = c.Text
	case field == SecretFilename && c.Kind == KindFile:
		secret = c.FileName
	default:
		return nil, apperror.New(apperror.ItemKindInvalid, "")
	}
	return v.repo.Reveal(SecretOwner{ID: id, Field: field}, secret)
}

func (v *vault) AddItem(ctx context.Context, in ItemInput) (SaveOutcome, error) {
	v.saving.Lock()
	defer v.saving.Unlock()
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.ready(); err != nil {
		return SaveOutcome{}, err
	}
	if err := validateItemFields(in.Title, in.Notes); err != nil {
		return SaveOutcome{}, err
	}
	url, err := NormalizeURL(in.URL, false)
	if err != nil {
		return SaveOutcome{}, err
	}
	if len(in.Credentials) < 1 {
		return SaveOutcome{}, apperror.New(apperror.ItemCredentialRequired, "")
	}
	if len(in.Credentials) > MaxCredentials {
		return SaveOutcome{}, apperror.New(apperror.ItemCredentialsFull, "")
	}
	if len(v.data.Items) >= MaxItems {
		return SaveOutcome{}, errTooManyItems
	}
	id, err := v.repo.NewID()
	if err != nil {
		return SaveOutcome{}, err
	}
	next := v.data
	folder, err := v.chooseFolder(&next, in.Folder)
	if err != nil {
		return SaveOutcome{}, err
	}
	now := time.Now().UTC()
	item := Item{ID: id, Folder: folder, Title: strings.TrimSpace(in.Title), URL: url, CreatedAt: now, UpdatedAt: now}
	item.Notes, err = v.repo.Seal(SecretOwner{ID: id, Field: SecretNotes}, in.Notes)
	if err != nil {
		return SaveOutcome{}, err
	}
	item.Credentials = make([]Credential, 0, len(in.Credentials))
	seen := make(map[ID]bool, len(in.Credentials))
	consumesFiles := false
	for _, input := range in.Credentials {
		c, err := v.fillCredential(Credential{Kind: input.Kind}, input)
		if err != nil {
			return SaveOutcome{}, err
		}
		// One chosen file cannot be stored twice.
		if seen[c.ID] {
			return SaveOutcome{}, apperror.New(apperror.ItemFileUnreadable, "")
		}
		seen[c.ID] = true
		consumesFiles = consumesFiles || input.FileDraft != 0
		item.Credentials = append(item.Credentials, c)
	}
	next.Items = append(slices.Clone(v.data.Items), item)
	v.lastActive = time.Now()
	return v.save(ctx, pendingSave{
		op: SaveOperation{Vault: next}, desc: "Added " + item.Title, from: v.state,
		item: item.Summary(), consumesFiles: consumesFiles,
	}, "")
}

func (v *vault) UpdateItem(ctx context.Context, id ID, in ItemEdit) (SaveOutcome, error) {
	v.saving.Lock()
	defer v.saving.Unlock()
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.ready(); err != nil {
		return SaveOutcome{}, err
	}
	if err := validateItemFields(in.Title, in.Notes); err != nil {
		return SaveOutcome{}, err
	}
	i, err := v.find(id)
	if err != nil {
		return SaveOutcome{}, err
	}
	item := v.data.Items[i]
	item.Credentials = slices.Clone(item.Credentials)
	if in.Credential != nil {
		if len(item.Credentials) != 1 {
			return SaveOutcome{}, apperror.New(apperror.ItemKindInvalid, "")
		}
		item.Credentials[0], err = v.fillCredential(item.Credentials[0], *in.Credential)
		if err != nil {
			return SaveOutcome{}, err
		}
	}
	if in.Order != nil {
		if in.Credential != nil || len(in.Order) != len(item.Credentials) {
			return SaveOutcome{}, apperror.New(apperror.ItemOrderInvalid, "")
		}
		byID := make(map[ID]Credential, len(item.Credentials))
		for _, c := range item.Credentials {
			byID[c.ID] = c
		}
		for j, id := range in.Order {
			c, ok := byID[id]
			if !ok {
				return SaveOutcome{}, apperror.New(apperror.ItemOrderInvalid, "")
			}
			delete(byID, id)
			item.Credentials[j] = c
		}
	}
	// In a vault that is not upgraded, a text that was not touched stays until the upgrade question lists it.
	if in.URL != item.URL {
		item.URL, err = NormalizeURL(in.URL, false)
		if err != nil {
			return SaveOutcome{}, err
		}
	}
	next := v.data
	folder, err := v.chooseFolder(&next, in.Folder)
	if err != nil {
		return SaveOutcome{}, err
	}
	item.Title, item.Folder = strings.TrimSpace(in.Title), folder
	item.Notes, err = v.repo.Seal(SecretOwner{ID: id, Field: SecretNotes}, in.Notes)
	if err != nil {
		return SaveOutcome{}, err
	}
	item.UpdatedAt = later(time.Now().UTC(), item.CreatedAt)
	next.Items = slices.Clone(v.data.Items)
	next.Items[i] = item
	v.lastActive = time.Now()
	return v.save(ctx, pendingSave{
		op: SaveOperation{Vault: next}, desc: "Edited " + item.Title, from: v.state,
		item: item.Summary(), consumesFiles: in.Credential != nil && in.Credential.FileDraft != 0,
	}, "")
}

func (v *vault) DeleteItem(ctx context.Context, id ID) (SaveOutcome, error) {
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
	title := v.data.Items[i].Title
	next := v.data
	next.Items = slices.Delete(slices.Clone(v.data.Items), i, i+1)
	v.lastActive = time.Now()
	return v.save(ctx, pendingSave{op: SaveOperation{Vault: next}, desc: "Deleted " + title, from: v.state}, "")
}
