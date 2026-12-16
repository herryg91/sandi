package vault_repository_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/herryg91/onepass/internal/domain/vault"
	"github.com/herryg91/onepass/internal/domain/vault/repository/vault_repository"
	"github.com/herryg91/onepass/internal/pkg/apperror"
	"github.com/herryg91/onepass/internal/pkg/filestore"
)

func TestCreateSaveOpen_RoundTrip(t *testing.T) {
	repo, loc, dir := newVault(t)
	if err := repo.Create(ctx, loc, []byte(master), vault.Vault{Settings: vault.DefaultSettings}); !apperror.Is(err, apperror.VaultExists) {
		t.Errorf("create over an existing vault: %v", err)
	}
	before := readFile(t, filepath.Join(dir, "pwd.onepass"))

	other := vault_repository.New(filestore.Desktop{})
	defer other.Close()
	v, err := other.Open(ctx, loc, []byte(master))
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Entries) != 1 || v.Entries[0].Title != fixtureSecrets[0] || v.Settings != vault.DefaultSettings {
		t.Fatalf("opened %+v", v)
	}
	pw, err := other.Reveal(vault.SecretOwner{Entry: v.Entries[0].ID, Field: vault.SecretPassword}, v.Entries[0].Password)
	if err != nil || string(pw) != fixtureSecrets[3] {
		t.Errorf("reveal: %q %v", pw, err)
	}
	if _, err := other.Reveal(vault.SecretOwner{Entry: v.Entries[0].ID, Field: vault.SecretNotes}, v.Entries[0].Password); err == nil {
		t.Error("a password opened as notes")
	}

	v.Entries = nil
	if err := other.Save(ctx, v); err != nil {
		t.Fatal(err)
	}
	if bak := readFile(t, filepath.Join(dir, "pwd.onepass.bak")); !bytes.Equal(bak, before) {
		t.Error(".bak is not the previous file")
	}
	other.Close()
	if err := other.Save(ctx, v); !apperror.Is(err, apperror.VaultLocked) {
		t.Errorf("save after close: %v", err)
	}
}

// T01: the vault file holds no fixture secret in any common encoding.
func TestLeak_NoPlaintextInFile(t *testing.T) {
	_, _, dir := newVault(t)
	assertNoSecrets(t, "pwd.onepass", readFile(t, filepath.Join(dir, "pwd.onepass")))
}

// T23: a swapped or deleted .bak does not stop the vault opening, and the next save writes a fresh one.
func TestReplace_BackupTampered(t *testing.T) {
	repo, loc, dir := newVault(t)
	bakPath := filepath.Join(dir, "pwd.onepass.bak")
	for name, tamper := range map[string]func() error{
		"garbage": func() error { return os.WriteFile(bakPath, []byte("not a vault"), 0o600) },
		"deleted": func() error { return os.Remove(bakPath) },
	} {
		if err := tamper(); err != nil {
			t.Fatal(err)
		}
		current := readFile(t, filepath.Join(dir, "pwd.onepass"))
		v, err := repo.Open(ctx, loc, []byte(master))
		if err != nil {
			t.Fatalf("%s: open: %v", name, err)
		}
		if err := repo.Save(ctx, v); err != nil {
			t.Fatalf("%s: save: %v", name, err)
		}
		if !bytes.Equal(readFile(t, bakPath), current) {
			t.Errorf("%s: the next save did not write a fresh .bak", name)
		}
	}
}

func BenchmarkUnlock(b *testing.B) {
	repo, loc, _ := newVault(b)
	for range b.N {
		if _, err := repo.Open(ctx, loc, []byte(master)); err != nil {
			b.Fatal(err)
		}
	}
}
