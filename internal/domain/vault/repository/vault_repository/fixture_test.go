package vault_repository_test

import (
	"flag"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/herryg91/onepass/internal/domain/vault"
	"github.com/herryg91/onepass/internal/domain/vault/repository/vault_repository"
	"github.com/herryg91/onepass/internal/pkg/filestore"
)

var update = flag.Bool("update", false, "write testdata/vault-v1.onepass again (only when the format version changes)")

const fixturePath = "../../../../../testdata/vault-v1.onepass"

var fixtureSettings = vault.Settings{
	AutoLock: 10 * time.Minute, ClipboardClear: 20 * time.Second,
	Generator: vault.GeneratorSettings{Length: 24, Upper: true, Lower: true, Digits: true},
}

var fixtureEntries = []struct{ title, url, username, password, notes string }{
	{"Example Mail", "https://mail.example.com", "sam@example.com", "fake-pw-1-not-real", "fake recovery note"},
	{"Example Bank ✓", "", "sam", "fake-pw-2-not-real", ""},
}

// TestFixture_V1Opens: every released format keeps opening (Principle V). Regenerate with -update only on purpose.
func TestFixture_V1Opens(t *testing.T) {
	path, _ := filepath.Abs(fixturePath)
	loc := vault.Location(filestore.FileURI(path))
	if *update {
		_ = os.Remove(path)
		repo := vault_repository.New(filestore.Desktop{})
		if err := repo.Create(ctx, loc, []byte(master), vault.Vault{Settings: fixtureSettings}); err != nil {
			t.Fatal(err)
		}
		v := vault.Vault{Settings: fixtureSettings}
		for i, f := range fixtureEntries {
			id := vault.EntryID{byte(i + 1)}
			pw, _ := repo.Seal(vault.SecretOwner{Entry: id, Field: vault.SecretPassword}, []byte(f.password))
			notes, _ := repo.Seal(vault.SecretOwner{Entry: id, Field: vault.SecretNotes}, []byte(f.notes))
			at := time.Date(2026, 12, 15, 12, i, 0, 0, time.UTC)
			v.Entries = append(v.Entries, vault.Entry{ID: id, Title: f.title, URL: f.url, Username: f.username, Password: pw, Notes: notes, CreatedAt: at, UpdatedAt: at})
		}
		if err := repo.Save(ctx, v); err != nil {
			t.Fatal(err)
		}
		repo.Close()
		_ = os.Remove(path + ".bak")
	}

	repo := vault_repository.New(filestore.Desktop{})
	defer repo.Close()
	v, err := repo.Open(ctx, loc, []byte(master))
	if err != nil {
		t.Fatalf("testdata/vault-v1.onepass does not open: %v", err)
	}
	if v.Settings != fixtureSettings || len(v.Entries) != len(fixtureEntries) {
		t.Fatalf("fixture: %+v", v)
	}
	for i, f := range fixtureEntries {
		e := v.Entries[i]
		pw, _ := repo.Reveal(vault.SecretOwner{Entry: e.ID, Field: vault.SecretPassword}, e.Password)
		notes, _ := repo.Reveal(vault.SecretOwner{Entry: e.ID, Field: vault.SecretNotes}, e.Notes)
		if e.Title != f.title || e.URL != f.url || e.Username != f.username || string(pw) != f.password || string(notes) != f.notes ||
			!e.CreatedAt.Equal(time.Date(2026, 12, 15, 12, i, 0, 0, time.UTC)) {
			t.Errorf("entry %d: %+v %q %q", i, e, pw, notes)
		}
	}
}
