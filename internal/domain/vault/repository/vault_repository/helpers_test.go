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

	"github.com/herryg91/onepass/internal/domain/vault"
	"github.com/herryg91/onepass/internal/domain/vault/repository/vault_repository"
	"github.com/herryg91/onepass/internal/pkg/filestore"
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
	loc := vault.Location(filestore.FileURI(filepath.Join(dir, "pwd.onepass")))
	repo := vault_repository.New(filestore.Desktop{})
	if err := repo.Create(ctx, loc, []byte(master), vault.Vault{Settings: vault.DefaultSettings}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(repo.Close)
	id, _ := repo.NewEntryID()
	pw, _ := repo.Seal(vault.SecretOwner{Entry: id, Field: vault.SecretPassword}, []byte(fixtureSecrets[3]))
	notes, _ := repo.Seal(vault.SecretOwner{Entry: id, Field: vault.SecretNotes}, []byte(fixtureSecrets[4]))
	now := time.Now().UTC()
	v := vault.Vault{Settings: vault.DefaultSettings, Entries: []vault.Entry{{
		ID: id, Title: fixtureSecrets[0], URL: fixtureSecrets[1], Username: fixtureSecrets[2],
		Password: pw, Notes: notes, CreatedAt: now, UpdatedAt: now,
	}}}
	if err := repo.Save(ctx, v); err != nil {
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
