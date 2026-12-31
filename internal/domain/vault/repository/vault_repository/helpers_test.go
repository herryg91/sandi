package vault_repository_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/domain/vault/repository/vault_repository"
	"github.com/herryg91/sandi/internal/pkg/filestore"
)

const master = "test-only-not-a-real-password"

var ctx = context.Background()

// Fixture secrets: every title, URL, username, password and note the tests put in a vault (threat-scenarios.md).
var fixtureSecrets = []string{
	"GitHubFakeTitle", "https://fake-site.example", "fakeuser@example.com", "fake-password-Xq81!", "fake note about a fake account",
}

// newVault creates a vault in a temp folder holding one entry with every fixture secret.
func newVault(t testing.TB) (vault.IRepositoryVault, vault.Location, string) {
	t.Helper()
	dir := t.TempDir()
	loc := vault.Location(filestore.FileURI(filepath.Join(dir, "pwd.sandi")))
	repo := vault_repository.New(filestore.Desktop{}, filestore.Files{})
	if err := repo.Create(ctx, loc, []byte(master), vault.Vault{Settings: vault.DefaultSettings}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(repo.Close)
	id, _ := repo.NewID()
	pw, _ := repo.Seal(vault.SecretOwner{ID: id, Field: vault.SecretPassword}, []byte(fixtureSecrets[3]))
	notes, _ := repo.Seal(vault.SecretOwner{ID: id, Field: vault.SecretNotes}, []byte(fixtureSecrets[4]))
	now := time.Now().UTC()
	v := vault.Vault{Settings: vault.DefaultSettings, Items: []vault.Item{{
		ID:          id,
		Title:       fixtureSecrets[0],
		URL:         fixtureSecrets[1],
		Notes:       notes,
		CreatedAt:   now,
		UpdatedAt:   now,
		Credentials: []vault.Credential{{ID: id, Kind: vault.KindLogin, Username: fixtureSecrets[2], Password: pw}},
	}}}
	if err := save(repo, v); err != nil {
		t.Fatal(err)
	}
	return repo, loc, dir
}

// assertNoSecrets fails if data holds any fixture secret as UTF-8, lowercase, UTF-16LE or base64.
func assertNoSecrets(t *testing.T, name string, data []byte) {
	t.Helper()
	for _, s := range fixtureSecrets {
		var u16 []byte
		for _, c := range utf16.Encode([]rune(s)) {
			u16 = append(u16, byte(c), byte(c>>8))
		}
		for _, form := range [][]byte{[]byte(s), []byte(strings.ToLower(s)), u16, []byte(base64.StdEncoding.EncodeToString([]byte(s)))} {
			if bytes.Contains(data, form) {
				t.Errorf("%s contains a fixture secret (%q)", name, s)
			}
		}
	}
}

func readFile(t testing.TB, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func always() bool { return true }

// save checks and writes v the way the domain does for an ordinary change.
func save(repo vault.IRepositoryVault, v vault.Vault) error {
	check, err := repo.CheckSave(ctx, v, false)
	if err != nil {
		return err
	}
	_, err = repo.Save(ctx, vault.SaveOperation{Vault: v, Check: check, Authorize: always})
	return err
}

// saveOver is "Keep mine": the check looks at the file on disk, whoever wrote it.
func saveOver(repo vault.IRepositoryVault, v vault.Vault) (vault.Location, error) {
	check, err := repo.CheckSave(ctx, v, true)
	if err != nil {
		return "", err
	}
	return repo.Save(ctx, vault.SaveOperation{Vault: v, Check: check, Authorize: always})
}

// faultyStore is a real folder whose steps a test can make fail or interleave with another writer.
type faultyStore struct {
	filestore.Desktop
	// before runs ahead of the named step and may fail it: "safe", "new" or "atomic".
	before map[string]func(loc string) error
	steps  []string
}

func (s *faultyStore) step(name, loc string) error {
	s.steps = append(s.steps, name)
	if f := s.before[name]; f != nil {
		return f(loc)
	}
	return nil
}

func (s *faultyStore) CheckSafe(loc string) error {
	if err := s.step("safe", loc); err != nil {
		return err
	}
	return s.Desktop.CheckSafe(loc)
}

func (s *faultyStore) WriteNew(loc string, data []byte) error {
	if err := s.step("new", loc); err != nil {
		return err
	}
	return s.Desktop.WriteNew(loc, data)
}

func (s *faultyStore) WriteAtomic(loc string, data, backup []byte) error {
	if err := s.step("atomic", loc); err != nil {
		return err
	}
	return s.Desktop.WriteAtomic(loc, data, backup)
}
