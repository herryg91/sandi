package vault_repository_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/domain/vault/repository/vault_repository"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/filestore"
)

func TestCreateSaveOpen_RoundTrip(t *testing.T) {
	repo, loc, dir := newVault(t)
	if err := repo.Create(ctx, loc, []byte(master), vault.Vault{Settings: vault.DefaultSettings}); !apperror.Is(err, apperror.VaultExists) {
		t.Errorf("create over an existing vault: %v", err)
	}
	before := readFile(t, filepath.Join(dir, "pwd.sandi"))

	other := vault_repository.New(filestore.Desktop{}, filestore.Files{})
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
	if err := save(other, v); err != nil {
		t.Fatal(err)
	}
	if bak := readFile(t, filepath.Join(dir, "pwd.sandi.bak")); !bytes.Equal(bak, before) {
		t.Error(".bak is not the previous file")
	}
	other.Close()
	if err := save(other, v); !apperror.Is(err, apperror.VaultLocked) {
		t.Errorf("save after close: %v", err)
	}
}

// T01: the vault file holds no fixture secret in any common encoding.
func TestLeak_NoPlaintextInFile(t *testing.T) {
	_, _, dir := newVault(t)
	assertNoSecrets(t, "pwd.sandi", readFile(t, filepath.Join(dir, "pwd.sandi")))
}

// T23: a swapped or deleted .bak does not stop the vault opening, and the next save writes a fresh one.
func TestReplace_BackupTampered(t *testing.T) {
	repo, loc, dir := newVault(t)
	bakPath := filepath.Join(dir, "pwd.sandi.bak")
	for name, tamper := range map[string]func() error{
		"garbage": func() error { return os.WriteFile(bakPath, []byte("not a vault"), 0o600) },
		"deleted": func() error { return os.Remove(bakPath) },
	} {
		if err := tamper(); err != nil {
			t.Fatal(err)
		}
		current := readFile(t, filepath.Join(dir, "pwd.sandi"))
		v, err := repo.Open(ctx, loc, []byte(master))
		if err != nil {
			t.Fatalf("%s: open: %v", name, err)
		}
		if err := save(repo, v); err != nil {
			t.Fatalf("%s: save: %v", name, err)
		}
		if !bytes.Equal(readFile(t, bakPath), current) {
			t.Errorf("%s: the next save did not write a fresh .bak", name)
		}
	}
}

// mixedVault is spec 003's SC-004 vault: 800 logins, 150 short texts and 50 small files.
func mixedVault(b *testing.B, repo vault.IRepositoryVault) vault.Vault {
	b.Helper()
	v := vault.Vault{Settings: vault.DefaultSettings}
	now := time.Now().UTC()
	for i := range 1000 {
		id, err := repo.NewEntryID()
		if err != nil {
			b.Fatal(err)
		}
		seal := func(field vault.SecretField, plain []byte) vault.Secret {
			s, err := repo.Seal(vault.SecretOwner{Entry: id, Field: field}, plain)
			if err != nil {
				b.Fatal(err)
			}
			return s
		}
		e := vault.Entry{ID: id, Kind: vault.KindLogin, Title: fmt.Sprintf("Site %d", i), CreatedAt: now, UpdatedAt: now}
		switch {
		case i%20 == 0:
			body := bytes.Repeat([]byte{0, 1, 2, 3}, 1024)
			e.Kind, e.FileSize = vault.KindFile, len(body)
			e.FileName, e.File = seal(vault.SecretFilename, []byte("sample.bin")), seal(vault.SecretFile, body)
		case i%20 < 4:
			e.Kind, e.Text = vault.KindText, seal(vault.SecretText, bytes.Repeat([]byte("DEMO-01\n"), 32))
		default:
			e.URL, e.Username, e.Password = "https://site.example", "sam@example.com", seal(vault.SecretPassword, []byte("fake-password-Xq81!"))
		}
		v.Entries = append(v.Entries, e)
	}
	return v
}

func BenchmarkUnlock(b *testing.B) {
	for _, name := range []string{"one login", "mixed 1000"} {
		b.Run(name, func(b *testing.B) {
			repo, loc, _ := newVault(b)
			if name == "mixed 1000" {
				if err := save(repo, mixedVault(b, repo)); err != nil {
					b.Fatal(err)
				}
			}
			b.ResetTimer()
			for range b.N {
				if _, err := repo.Open(ctx, loc, []byte(master)); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
