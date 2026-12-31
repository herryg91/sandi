package vault_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
)

func TestFolders_CreateRenameAndDelete(t *testing.T) {
	v, repo := unlocked(t)
	for _, name := range []string{" ", "All items", "no Folder"} {
		if _, err := v.AddFolder(ctx, name); err == nil {
			t.Errorf("allowed folder name %q", name)
		}
	}
	if _, err := v.AddFolder(ctx, " Work "); err != nil {
		t.Fatal(err)
	}
	id := repo.disk.Folders[0].ID
	if _, err := v.AddFolder(ctx, "work"); !apperror.Is(err, apperror.FolderExists) {
		t.Fatal("allowed a duplicate folder name")
	}
	if _, err := v.RenameFolder(ctx, id, " Projects "); err != nil || repo.disk.Folders[0].Name != "Projects" {
		t.Fatalf("rename: %v", err)
	}
	credential := vault.CredentialInput{Kind: vault.KindLogin, Name: "User password"}
	item, err := v.AddItem(ctx, vault.ItemInput{Title: "One", Folder: vault.FolderChoice{ID: id}, Credentials: []vault.CredentialInput{credential}})
	if err != nil || item.Item.Folder != id {
		t.Fatalf("add to folder: %+v, %v", item, err)
	}
	saved, err := v.AddItem(ctx, vault.ItemInput{Title: "Two", Folder: vault.FolderChoice{Name: "Personal"}, Credentials: []vault.CredentialInput{credential}})
	if err != nil || saved.Item.Folder == (vault.ID{}) || len(repo.disk.Folders) != 2 {
		t.Fatalf("add and create folder: %+v, %v", saved, err)
	}
	if _, err := v.DeleteFolder(ctx, id, false); err != nil || repo.disk.Items[0].Folder != (vault.ID{}) {
		t.Fatalf("keep items: %v", err)
	}
	if _, err := v.DeleteFolder(ctx, saved.Item.Folder, true); err != nil || len(repo.disk.Items) != 1 || len(repo.disk.Folders) != 0 {
		t.Fatalf("delete items and folder: %v", err)
	}
}

func TestFolders_LimitAndMove(t *testing.T) {
	v, repo := unlocked(t)
	for i := range vault.MaxFolders - 1 {
		if _, err := v.AddFolder(ctx, fmt.Sprint("Folder ", i)); err != nil {
			t.Fatal(err)
		}
	}
	ids := make([]vault.ID, 0, 50)
	for i := range 50 {
		out, err := v.AddItem(ctx, vault.ItemInput{Title: fmt.Sprint("Demo ", i), Credentials: []vault.CredentialInput{
			{Kind: vault.KindLogin, Name: "User password"},
		}})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, out.Item.ID)
	}
	before := repo.disk
	if _, err := v.MoveItems(ctx, append(append([]vault.ID(nil), ids...), vault.ID{253, 254}), vault.FolderChoice{Name: "Work"}); err == nil ||
		!reflect.DeepEqual(repo.disk, before) {
		t.Fatal("a move with an unknown item changed the vault")
	}
	saves := len(repo.saved)
	if _, err := v.MoveItems(ctx, ids, vault.FolderChoice{Name: "Work"}); err != nil || len(repo.saved) != saves+1 {
		t.Fatalf("move: %v, saves %d", err, len(repo.saved)-saves)
	}
	last := repo.disk.Folders[vault.MaxFolders-1].ID
	for _, item := range repo.disk.Items {
		if item.Folder != last {
			t.Fatalf("%q was not moved", item.Title)
		}
	}
	if _, err := v.AddFolder(ctx, "Over the limit"); !apperror.Is(err, apperror.FolderLimit) {
		t.Fatalf("folder limit: %v", err)
	}
}

func TestListing_FolderCountsAndOutsideMatches(t *testing.T) {
	v, _ := unlocked(t)
	add := func(title, folder string) vault.ID {
		t.Helper()
		out, err := v.AddItem(ctx, vault.ItemInput{Title: title, Folder: vault.FolderChoice{Name: folder}, Credentials: []vault.CredentialInput{
			{Kind: vault.KindLogin, Name: "User password"},
		}})
		if err != nil {
			t.Fatal(err)
		}
		return out.Item.Folder
	}
	work := add("Demo", "Work")
	add("Demo", "Personal")
	unfiled := add("Other", "")
	got, err := v.ListItems("demo", &work)
	if err != nil || len(got.Rows) != 1 || got.Elsewhere != 1 || got.AllCount != 3 || got.UnfiledCount != 1 ||
		len(got.Folders) != 2 || got.Folders[0].Name != "Personal" || got.Folders[0].Count != 1 {
		t.Fatalf("Work listing: %+v %v", got, err)
	}
	if got, err = v.ListItems(" ", &work); err != nil || got.Elsewhere != 0 {
		t.Fatalf("without a search %d items are named as found elsewhere, %v", got.Elsewhere, err)
	}
	got, err = v.ListItems("", &unfiled)
	if err != nil || len(got.Rows) != 1 || got.Rows[0].Title != "Other" {
		t.Fatalf("unfiled listing: %+v %v", got, err)
	}
}

// Only an item that really changes its folder gets a new time, and the change names one item as one.
func TestFolder_MoveDatesOnlyChanges(t *testing.T) {
	v, repo := unlocked(t)
	var ids []vault.ID
	for _, folder := range []string{"Work", ""} {
		out, err := v.AddItem(ctx, vault.ItemInput{Title: "Demo", Folder: vault.FolderChoice{Name: folder}, Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, Name: "User password"}}})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, out.Item.ID)
	}
	before := repo.disk
	work := before.Folders[0].ID
	for !time.Now().After(before.Items[1].UpdatedAt) { // the clock of Windows moves in steps
		time.Sleep(time.Millisecond)
	}
	if _, err := v.MoveItems(ctx, ids, vault.FolderChoice{ID: work}); err != nil {
		t.Fatal(err)
	}
	if !repo.disk.Items[0].UpdatedAt.Equal(before.Items[0].UpdatedAt) || !repo.disk.Items[1].UpdatedAt.After(before.Items[1].UpdatedAt) {
		t.Error("the times do not tell which item was moved")
	}
	repo.saveErr = apperror.New(apperror.VaultChangedOnDisk, "")
	_, _ = v.MoveItems(ctx, ids[:1], vault.FolderChoice{})
	if got := v.PendingChange(); got != "Moved 1 item to No folder" {
		t.Errorf("the change reads %q", got)
	}
}

func TestNormalizeFolderName(t *testing.T) {
	long := strings.Repeat("a", vault.MaxFolderName)
	for _, c := range []struct {
		in, want string
		code     apperror.Code
	}{
		{" Work ", "Work", ""}, {long, long, ""},
		{"", "", apperror.FolderNameInvalid}, {"  ", "", apperror.FolderNameInvalid}, {long + "a", "", apperror.FolderNameInvalid},
		{"no FOLDER", "", apperror.FolderNameReserved}, {"All items", "", apperror.FolderNameReserved},
		{"personal", "", apperror.FolderExists},
	} {
		got, err := vault.NormalizeFolderName(c.in, []string{"Personal"})
		if got != c.want || (c.code == "") != (err == nil) || c.code != "" && !apperror.Is(err, c.code) {
			t.Errorf("%q: %q, %v", c.in, got, err)
		}
	}
}
