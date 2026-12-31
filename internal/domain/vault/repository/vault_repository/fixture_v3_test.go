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
	fixtureV3Path   = "../../../../../testdata/vault-v3.sandi"
	fixtureV3SHA256 = "5de54775946994239773fad7069d27764d3216524d18281043796235dc1afa74"
)

// The second folder is empty.
var fixtureV3Folders = []vault.Folder{{ID: vault.ID{1}, Name: "Lima folder ✓"}, {ID: vault.ID{2}, Name: "Mike empty"}}

type fixtureV3Credential struct {
	id                 vault.ID
	kind               vault.CredentialKind
	name, username     string
	password, filename string
	text               string
	file               []byte
}

// fixtureV3Items are the items in file order; no two IDs are equal, so an ID read from the wrong place shows.
var fixtureV3Items = []struct {
	id, folder        vault.ID
	title, url, notes string
	credentials       []fixtureV3Credential
}{
	{id: vault.ID{10}, folder: vault.ID{1}, title: "Alpha bank", url: "https://bravo.invalid", notes: "charlie note\n🗝 演示", credentials: []fixtureV3Credential{
		{id: vault.ID{20}, kind: vault.KindLogin, name: "Delta login", username: "echo-user", password: "fake-foxtrot-password"},
		{id: vault.ID{21}, kind: vault.KindText, name: "Golf PIN", text: "HOTEL-01"},
		{id: vault.ID{22}, kind: vault.KindFile, name: "India key", filename: "juliett.demo.bin", file: fixtureV2File},
	}},
	{id: vault.ID{11}, folder: vault.ID{1}, title: "Kilo codes", credentials: []fixtureV3Credential{
		{id: vault.ID{23}, kind: vault.KindText, text: "KILO-01\r\n\n\t  KILO-02  \n"},
	}},
	{id: vault.ID{12}, title: "November login", url: "http://november.invalid/path", credentials: []fixtureV3Credential{
		{id: vault.ID{24}, kind: vault.KindLogin, name: "Oscar", username: "papa"},
	}},
}

func TestFixture_V3Frozen(t *testing.T) {
	sum := sha256.Sum256(readFile(t, fixtureV3Path))
	if got := hex.EncodeToString(sum[:]); got != fixtureV3SHA256 {
		t.Fatalf("testdata/vault-v3.sandi changed: sha256 %s", got)
	}
}

// TestFixture_V3Opens: folders, items and credentials keep opening, with every value exact (Principle V).
func TestFixture_V3Opens(t *testing.T) {
	path, _ := filepath.Abs(fixtureV3Path)
	repo := vault_repository.New(filestore.Desktop{}, filestore.Files{})
	defer repo.Close()
	v, err := repo.Open(ctx, vault.Location(filestore.FileURI(path)), []byte(master))
	if err != nil {
		t.Fatalf("testdata/vault-v3.sandi does not open: %v", err)
	}
	if v.Settings != fixtureV2Settings || len(v.Items) != len(fixtureV3Items) || len(v.Folders) != len(fixtureV3Folders) {
		t.Fatalf("settings %+v, %d items, %d folders", v.Settings, len(v.Items), len(v.Folders))
	}
	for i, f := range fixtureV3Folders {
		if v.Folders[i] != f {
			t.Errorf("folder %d: %+v", i, v.Folders[i])
		}
	}
	same := func(what string, owner vault.ID, field vault.SecretField, sealed vault.Secret, want []byte) {
		got, err := repo.Reveal(vault.SecretOwner{ID: owner, Field: field}, sealed)
		if err != nil || !bytes.Equal(got, want) {
			t.Errorf("%s %s: %d bytes, want %d (%v)", what, field, len(got), len(want), err)
		}
	}
	for i, f := range fixtureV3Items {
		item := v.Items[i]
		if item.ID != f.id || item.Folder != f.folder || item.Title != f.title || item.URL != f.url || len(item.Credentials) != len(f.credentials) ||
			!item.CreatedAt.Equal(time.Date(2026, 12, 31, 9, i, 0, 0, time.UTC)) || !item.UpdatedAt.Equal(time.Date(2026, 12, 31, 10, i, 0, 0, time.UTC)) {
			t.Fatalf("item %d: %+v", i, item)
		}
		same(f.title, f.id, vault.SecretNotes, item.Notes, []byte(f.notes))
		for j, want := range f.credentials {
			c := item.Credentials[j]
			if c.ID != want.id || c.Kind != want.kind || c.Name != want.name || c.Username != want.username || !c.BodyMatchesKind() ||
				c.FileSize != len(want.file) || c.Short != (want.text == "HOTEL-01") {
				t.Errorf("item %d credential %d: %+v", i, j, c)
			}
			same(f.title, want.id, vault.SecretPassword, c.Password, []byte(want.password))
			same(f.title, want.id, vault.SecretText, c.Text, []byte(want.text))
			same(f.title, want.id, vault.SecretFilename, c.FileName, []byte(want.filename))
			same(f.title, want.id, vault.SecretFile, c.File, want.file)
		}
	}
}
