package vault

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/herryg91/sandi/internal/pkg/apperror"
)

func (v *vault) AddFolder(ctx context.Context, name string) (SaveOutcome, error) {
	v.saving.Lock()
	defer v.saving.Unlock()
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.ready(); err != nil {
		return SaveOutcome{}, err
	}
	if name == "" {
		return SaveOutcome{}, apperror.New(apperror.FolderNameInvalid, "")
	}
	next := v.data
	id, err := v.chooseFolder(&next, FolderChoice{Name: name})
	if err != nil {
		return SaveOutcome{}, err
	}
	v.lastActive = time.Now()
	return v.save(ctx, pendingSave{op: SaveOperation{Vault: next}, from: v.state,
		desc: "Created folder " + strings.TrimSpace(name), folder: id}, "")
}

func (v *vault) RenameFolder(ctx context.Context, id ID, name string) (SaveOutcome, error) {
	v.saving.Lock()
	defer v.saving.Unlock()
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.ready(); err != nil {
		return SaveOutcome{}, err
	}
	i := slices.IndexFunc(v.data.Folders, func(f Folder) bool { return f.ID == id })
	if i < 0 {
		return SaveOutcome{}, apperror.New(apperror.FolderNotFound, "")
	}
	var others []string
	for _, f := range v.data.Folders {
		if f.ID != id {
			others = append(others, f.Name)
		}
	}
	name, err := NormalizeFolderName(name, others)
	if err != nil {
		return SaveOutcome{}, err
	}
	next := v.data
	next.Folders = slices.Clone(next.Folders)
	next.Folders[i].Name = name
	v.lastActive = time.Now()
	return v.save(ctx, pendingSave{op: SaveOperation{Vault: next}, from: v.state, desc: "Renamed folder " + name, folder: id}, "")
}

func (v *vault) DeleteFolder(ctx context.Context, id ID, withItems bool) (SaveOutcome, error) {
	v.saving.Lock()
	defer v.saving.Unlock()
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.ready(); err != nil {
		return SaveOutcome{}, err
	}
	i := slices.IndexFunc(v.data.Folders, func(f Folder) bool { return f.ID == id })
	if i < 0 {
		return SaveOutcome{}, apperror.New(apperror.FolderNotFound, "")
	}
	next := v.data
	next.Folders = slices.Delete(slices.Clone(next.Folders), i, i+1)
	next.Items = make([]Item, 0, len(v.data.Items))
	now := time.Now().UTC()
	removed := 0
	for _, item := range v.data.Items {
		if item.Folder == id {
			if withItems {
				removed++
				continue
			}
			item.Folder = ID{}
			item.UpdatedAt = later(now, item.CreatedAt)
		}
		next.Items = append(next.Items, item)
	}
	desc := "Deleted folder " + v.data.Folders[i].Name
	if withItems && removed > 0 {
		desc += " and " + countItems(removed)
	}
	v.lastActive = now
	return v.save(ctx, pendingSave{op: SaveOperation{Vault: next}, from: v.state, desc: desc}, "")
}

func (v *vault) MoveItems(ctx context.Context, ids []ID, choice FolderChoice) (SaveOutcome, error) {
	v.saving.Lock()
	defer v.saving.Unlock()
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.ready(); err != nil {
		return SaveOutcome{}, err
	}
	if len(ids) == 0 {
		return SaveOutcome{}, errItemNotFound
	}
	selected := make(map[ID]bool, len(ids))
	for _, id := range ids {
		selected[id] = true
	}
	next := v.data
	next.Items = slices.Clone(next.Items)
	folder, err := v.chooseFolder(&next, choice)
	if err != nil {
		return SaveOutcome{}, err
	}
	now := time.Now().UTC()
	moved := 0
	for i, item := range next.Items {
		if !selected[item.ID] {
			continue
		}
		moved++
		if item.Folder != folder {
			next.Items[i].Folder = folder
			next.Items[i].UpdatedAt = later(now, item.CreatedAt)
		}
	}
	if moved != len(selected) {
		return SaveOutcome{}, errItemNotFound
	}
	name := NoFolder
	for _, f := range next.Folders {
		if f.ID == folder {
			name = f.Name
		}
	}
	v.lastActive = now
	return v.save(ctx, pendingSave{op: SaveOperation{Vault: next}, from: v.state,
		desc: "Moved " + countItems(moved) + " to " + name, folder: folder}, "")
}
