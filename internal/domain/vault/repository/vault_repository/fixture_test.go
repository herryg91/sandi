package vault_repository_test

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"testing"
	"time"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/domain/vault/repository/vault_repository"
	"github.com/herryg91/sandi/internal/pkg/filestore"
)

const (
	fixturePath = "../../../../../testdata/vault-v1.sandi"
	// The released v1 file is frozen: its checksum is independent of the test writer (spec 003, T002).
	fixtureSHA256 = "74d58e8b258b988cb33c9555bda3dcf2cb1e60d12d160519d1387e8419ddaed9"
)

var fixtureSettings = vault.Settings{
	AutoLock: 10 * time.Minute, ClipboardClear: 20 * time.Second,
	Generator: vault.GeneratorSettings{Length: 24, Upper: true, Lower: true, Digits: true},
}

var fixtureItems = []struct{ title, url, username, password, notes string }{
	{"Example Mail", "https://mail.example.com", "sam@example.com", "fake-pw-1-not-real", "fake recovery note"},
	{"Example Bank ✓", "", "sam", "fake-pw-2-not-real", ""},
}

func TestFixture_V1Frozen(t *testing.T) {
	sum := sha256.Sum256(readFile(t, fixturePath))
	if got := hex.EncodeToString(sum[:]); got != fixtureSHA256 {
		t.Fatalf("testdata/vault-v1.sandi changed: sha256 %s", got)
	}
}

// TestFixture_V1Opens: every released format keeps opening (Principle V).
func TestFixture_V1Opens(t *testing.T) {
	path, _ := filepath.Abs(fixturePath)
	loc := vault.Location(filestore.FileURI(path))
	repo := vault_repository.New(filestore.Desktop{}, filestore.Files{})
	defer repo.Close()
	v, err := repo.Open(ctx, loc, []byte(master))
	if err != nil {
		t.Fatalf("testdata/vault-v1.sandi does not open: %v", err)
	}
	if v.Settings != fixtureSettings || len(v.Items) != len(fixtureItems) {
		t.Fatalf("fixture: %+v", v)
	}
	for i, f := range fixtureItems {
		e := v.Items[i]
		if len(e.Credentials) != 1 || e.Credentials[0].ID != e.ID || e.Credentials[0].Name != "" || e.Folder != (vault.ID{}) {
			t.Fatalf("item %d: legacy conversion changed the credential ID, name or folder", i)
		}
		c := e.Credentials[0]
		pw, _ := repo.Reveal(vault.SecretOwner{ID: e.ID, Field: vault.SecretPassword}, c.Password)
		notes, _ := repo.Reveal(vault.SecretOwner{ID: e.ID, Field: vault.SecretNotes}, e.Notes)
		if e.Title != f.title || e.URL != f.url || c.Username != f.username || string(pw) != f.password || string(notes) != f.notes ||
			!e.CreatedAt.Equal(time.Date(2026, 12, 15, 12, i, 0, 0, time.UTC)) {
			t.Errorf("entry %d: %+v %q %q", i, e, pw, notes)
		}
	}
}
