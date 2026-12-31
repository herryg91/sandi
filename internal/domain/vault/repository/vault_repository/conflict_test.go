package vault_repository_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/domain/vault/repository/vault_repository"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/filestore"
)

// T20: a file changed on disk since it was read blocks the save, and nothing is overwritten.
func TestReplace_ChangedOnDiskBlocksSave(t *testing.T) {
	mine, loc, dir := newVault(t)
	theirs := vault_repository.New(filestore.Desktop{}, filestore.Files{})
	defer theirs.Close()
	v, err := theirs.Open(ctx, loc, []byte(master))
	if err != nil {
		t.Fatal(err)
	}
	v.Items = nil
	if err := save(theirs, v); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "pwd.sandi")
	onDisk := readFile(t, path)
	if err := save(mine, vault.Vault{Settings: vault.DefaultSettings}); !apperror.Is(err, apperror.VaultChangedOnDisk) {
		t.Fatalf("save over a changed file: %v", err)
	}
	if !bytes.Equal(readFile(t, path), onDisk) {
		t.Error("the changed file was overwritten")
	}
	_ = os.Remove(path)
	if err := save(mine, vault.Vault{Settings: vault.DefaultSettings}); !apperror.Is(err, apperror.VaultChangedOnDisk) {
		t.Errorf("save over a missing file: %v", err)
	}
}

func TestConflict_KeepMineSaveCopyReload(t *testing.T) {
	mine, loc, dir := newVault(t)
	theirs := vault_repository.New(filestore.Desktop{}, filestore.Files{})
	defer theirs.Close()
	tv, _ := theirs.Open(ctx, loc, []byte(master))
	tv.Items = nil
	_ = save(theirs, tv)
	path := filepath.Join(dir, "pwd.sandi")

	reloaded, err := mine.Reload(ctx)
	if err != nil || len(reloaded.Items) != 0 {
		t.Fatalf("reload: %d entries, %v", len(reloaded.Items), err)
	}
	_ = save(theirs, tv)
	theirFile := readFile(t, path)

	if _, err := saveOver(mine, vault.Vault{Settings: vault.DefaultSettings}); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(readFile(t, filepath.Join(dir, "pwd.sandi.bak")), theirFile) {
		t.Error("keep mine: their file is not the .bak")
	}

	original := readFile(t, path)
	var names []string
	for range 2 {
		r := vault_repository.New(filestore.Desktop{}, filestore.Files{})
		defer r.Close()
		rv, err := r.Open(ctx, loc, []byte(master))
		if err != nil {
			t.Fatal(err)
		}
		c, err := r.SaveCopy(ctx, vault.SaveOperation{Vault: rv, Check: vault.SaveCheck{Target: vault.FormatItems}, Authorize: always})
		if err != nil {
			t.Fatal(err)
		}
		names = append(names, filestore.Desktop{}.Name(string(c)))
	}
	if !strings.HasPrefix(names[0], "pwd (conflict ") || !strings.HasPrefix(names[1], "pwd (conflict ") || names[0] == names[1] {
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
	if _, err := repo.SaveCopy(ctx, vault.SaveOperation{Vault: v, Check: vault.SaveCheck{Target: vault.FormatItems}, Authorize: always}); err != nil {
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

// A conflict copy keeps the extension of the vault it was made from, or has none if the vault had none.
func TestConflict_CopyKeepsExtension(t *testing.T) {
	cases := map[string]string{"pwd.sandi": ").sandi", "pwd.vault": ").vault", "pwd": ")"}
	for file, suffix := range cases {
		loc := vault.Location(filestore.FileURI(filepath.Join(t.TempDir(), file)))
		repo := vault_repository.New(filestore.Desktop{}, filestore.Files{})
		if err := repo.Create(ctx, loc, []byte(master), vault.Vault{Settings: vault.DefaultSettings}); err != nil {
			t.Fatal(err)
		}
		c, err := repo.SaveCopy(ctx, vault.SaveOperation{Vault: vault.Vault{Settings: vault.DefaultSettings}, Check: vault.SaveCheck{Target: vault.FormatItems}, Authorize: always})
		repo.Close()
		if err != nil {
			t.Fatal(err)
		}
		name := filestore.Desktop{}.Name(string(c))
		if !strings.HasPrefix(name, "pwd (conflict ") || !strings.HasSuffix(name, suffix) {
			t.Errorf("%s: copy named %q, want it to end in %q", file, name, suffix)
		}
	}
}
