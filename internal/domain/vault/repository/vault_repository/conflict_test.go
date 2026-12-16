package vault_repository_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/herryg91/onepass/internal/domain/vault"
	"github.com/herryg91/onepass/internal/domain/vault/repository/vault_repository"
	"github.com/herryg91/onepass/internal/pkg/apperror"
	"github.com/herryg91/onepass/internal/pkg/filestore"
)

// T20: a file changed on disk since it was read blocks the save, and nothing is overwritten.
func TestReplace_ChangedOnDiskBlocksSave(t *testing.T) {
	mine, loc, dir := newVault(t)
	theirs := vault_repository.New(filestore.Desktop{})
	defer theirs.Close()
	v, err := theirs.Open(ctx, loc, []byte(master))
	if err != nil {
		t.Fatal(err)
	}
	v.Entries = nil
	if err := theirs.Save(ctx, v); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "pwd.onepass")
	onDisk := readFile(t, path)
	if err := mine.Save(ctx, vault.Vault{Settings: vault.DefaultSettings}); !apperror.Is(err, apperror.VaultChangedOnDisk) {
		t.Fatalf("save over a changed file: %v", err)
	}
	if !bytes.Equal(readFile(t, path), onDisk) {
		t.Error("the changed file was overwritten")
	}
	_ = os.Remove(path)
	if err := mine.Save(ctx, vault.Vault{Settings: vault.DefaultSettings}); !apperror.Is(err, apperror.VaultChangedOnDisk) {
		t.Errorf("save over a missing file: %v", err)
	}
}

func TestConflict_KeepMineSaveCopyReload(t *testing.T) {
	mine, loc, dir := newVault(t)
	theirs := vault_repository.New(filestore.Desktop{})
	defer theirs.Close()
	tv, _ := theirs.Open(ctx, loc, []byte(master))
	tv.Entries = nil
	_ = theirs.Save(ctx, tv)
	path := filepath.Join(dir, "pwd.onepass")

	reloaded, err := mine.Reload(ctx)
	if err != nil || len(reloaded.Entries) != 0 {
		t.Fatalf("reload: %d entries, %v", len(reloaded.Entries), err)
	}
	_ = theirs.Save(ctx, tv)
	theirFile := readFile(t, path)

	if err := mine.SaveOver(ctx, vault.Vault{Settings: vault.DefaultSettings}); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(readFile(t, filepath.Join(dir, "pwd.onepass.bak")), theirFile) {
		t.Error("keep mine: their file is not the .bak")
	}

	original := readFile(t, path)
	var names []string
	for range 2 {
		r := vault_repository.New(filestore.Desktop{})
		defer r.Close()
		rv, err := r.Open(ctx, loc, []byte(master))
		if err != nil {
			t.Fatal(err)
		}
		c, err := r.SaveCopy(ctx, rv)
		if err != nil {
			t.Fatal(err)
		}
		names = append(names, filestore.Desktop{}.Name(string(c)))
	}
	if !strings.HasPrefix(names[0], "pwd (conflict ") || !strings.HasSuffix(names[1], " 2).onepass") {
		t.Errorf("copy names: %q %q", names[0], names[1])
	}
	if !bytes.Equal(readFile(t, path), original) {
		t.Error("the original changed")
	}
}

// T02: .bak, conflict copies and temp files hold no fixture secret.
func TestLeak_NoPlaintextInSiblings(t *testing.T) {
	repo, _, dir := newVault(t)
	v, _ := repo.Reload(ctx)
	if _, err := repo.SaveCopy(ctx, v); err != nil {
		t.Fatal(err)
	}
	names, _ := filepath.Glob(filepath.Join(dir, "*"))
	hidden, _ := filepath.Glob(filepath.Join(dir, ".*"))
	for _, p := range append(names, hidden...) {
		assertNoSecrets(t, filepath.Base(p), readFile(t, p))
	}
	if len(names) < 3 {
		t.Errorf("expected the vault, its .bak and a copy: %v", names)
	}
}
