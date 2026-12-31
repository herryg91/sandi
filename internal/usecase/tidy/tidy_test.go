package tidy_test

import (
	"context"
	"testing"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/usecase/tidy"
)

type fakeVault struct {
	vault.IVault
	name        string
	id          vault.ID
	deleteItems bool
}

func (f *fakeVault) AddFolder(_ context.Context, name string) (vault.SaveOutcome, error) {
	f.name = name
	return vault.SaveOutcome{Folder: f.id}, nil
}

func (f *fakeVault) RenameFolder(_ context.Context, id vault.ID, name string) (vault.SaveOutcome, error) {
	f.id, f.name = id, name
	return vault.SaveOutcome{}, nil
}

func (f *fakeVault) DeleteFolder(_ context.Context, id vault.ID, withItems bool) (vault.SaveOutcome, error) {
	f.id, f.deleteItems = id, withItems
	return vault.SaveOutcome{}, nil
}

func (f *fakeVault) MoveItems(_ context.Context, ids []vault.ID, folder vault.FolderChoice) (vault.SaveOutcome, error) {
	f.id, f.name = ids[0], folder.Name
	return vault.SaveOutcome{}, nil
}

func TestFolderActionsUseTheOpenVault(t *testing.T) {
	ctx := context.Background()
	id := vault.ID{38}
	f := &fakeVault{id: id}
	u := tidy.New(f)
	if out, err := u.AddFolder(ctx, "Work"); err != nil || out.Folder != id || f.name != "Work" {
		t.Fatalf("add: %+v %v, %q", out, err, f.name)
	}
	if _, err := u.RenameFolder(ctx, id, "Projects"); err != nil || f.id != id || f.name != "Projects" {
		t.Fatalf("rename: %v", err)
	}
	if _, err := u.DeleteFolder(ctx, id, true); err != nil || f.id != id || !f.deleteItems {
		t.Fatalf("delete: %v", err)
	}
	if _, err := u.MoveItems(ctx, []vault.ID{{7}}, vault.FolderChoice{Name: "Home"}); err != nil || f.id != (vault.ID{7}) || f.name != "Home" {
		t.Fatalf("move: %v", err)
	}
}
