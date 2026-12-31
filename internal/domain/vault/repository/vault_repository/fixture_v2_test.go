package vault_repository_test

import (
	"bytes"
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
	fixtureV2Path   = "../../../../../testdata/vault-v2.sandi"
	fixtureV2SHA256 = "ff429f7fc71f5bc5aa4efee25adf01455f824b20002d1a3585f803282b7c9252"
)

var fixtureV2Settings = vault.Settings{
	AutoLock: 15 * time.Minute, ClipboardClear: 25 * time.Second,
	Generator: vault.GeneratorSettings{Length: 32, Upper: true, Lower: true, Symbols: true},
}

// fixtureV2File holds every byte value, zero included, and ends in the middle of a round.
var fixtureV2File = func() []byte {
	b := make([]byte, 700)
	for i := range b {
		b[i] = byte(i)
	}
	return b
}()

// fixtureV2Items are the records in file order; each has its own words, so a search test can tell the fields apart.
var fixtureV2Items = []struct {
	kind                        vault.CredentialKind
	title, notes, url, username string
	password, text, filename    string
	file                        []byte
}{
	{kind: vault.KindLogin, title: "Alpha login", notes: "bravo note", url: "https://charlie.invalid", username: "delta-user", password: "fake-echo-password"},
	{kind: vault.KindLogin, title: "Title only ✓"},
	{kind: vault.KindText, title: "Foxtrot codes", notes: "golf note", text: "HOTEL-01\r\n\n\t  HOTEL-02 演示 🗝  \n"},
	{kind: vault.KindFile, title: "India key", notes: "juliett note", filename: "kilo.demo.bin", file: fixtureV2File},
}

func TestFixture_V2Frozen(t *testing.T) {
	sum := sha256.Sum256(readFile(t, fixtureV2Path))
	if got := hex.EncodeToString(sum[:]); got != fixtureV2SHA256 {
		t.Fatalf("testdata/vault-v2.sandi changed: sha256 %s", got)
	}
}

// TestFixture_V2Opens: the typed format keeps opening, with every value exact (Principle V).
func TestFixture_V2Opens(t *testing.T) {
	path, _ := filepath.Abs(fixtureV2Path)
	repo := vault_repository.New(filestore.Desktop{}, filestore.Files{})
	defer repo.Close()
	v, err := repo.Open(ctx, vault.Location(filestore.FileURI(path)), []byte(master))
	if err != nil {
		t.Fatalf("testdata/vault-v2.sandi does not open: %v", err)
	}
	if v.Settings != fixtureV2Settings || len(v.Items) != len(fixtureV2Items) {
		t.Fatalf("settings %+v, %d entries", v.Settings, len(v.Items))
	}
	for i, f := range fixtureV2Items {
		e := v.Items[i]
		if len(e.Credentials) != 1 || e.Credentials[0].ID != e.ID || e.Credentials[0].Name != "" || e.Folder != (vault.ID{}) {
			t.Fatalf("item %d: legacy conversion changed the credential ID, name or folder", i)
		}
		c := e.Credentials[0]
		if c.Kind != f.kind || e.Title != f.title || e.URL != f.url || c.Username != f.username || !c.BodyMatchesKind() || c.FileSize != len(f.file) ||
			!e.CreatedAt.Equal(time.Date(2026, 12, 29, 9, i, 0, 0, time.UTC)) || !e.UpdatedAt.Equal(time.Date(2026, 12, 29, 10, i, 0, 0, time.UTC)) {
			t.Errorf("entry %d: %+v", i, e)
		}
		for _, s := range []struct {
			field  vault.SecretField
			sealed vault.Secret
			want   []byte
		}{
			{vault.SecretNotes, e.Notes, []byte(f.notes)},
			{vault.SecretPassword, c.Password, []byte(f.password)},
			{vault.SecretText, c.Text, []byte(f.text)},
			{vault.SecretFilename, c.FileName, []byte(f.filename)},
			{vault.SecretFile, c.File, f.file},
		} {
			got, err := repo.Reveal(vault.SecretOwner{ID: e.ID, Field: s.field}, s.sealed)
			if err != nil || !bytes.Equal(got, s.want) {
				t.Errorf("entry %d %s: %d bytes, want %d (%v)", i, s.field, len(got), len(s.want), err)
			}
		}
	}
}
