package tests

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/filestore"
)

// changeType adds a secret text through another vault on the same file, upgrading it if it is an old one.
func changeType(t *testing.T, path, title string) {
	t.Helper()
	ctx := context.Background()
	v := openCopy(t, path)
	out, err := v.AddItem(ctx, vault.ItemInput{Title: title, Credentials: []vault.CredentialInput{{Kind: vault.KindText, Text: []byte("theirs"), Name: "Secret"}}})
	if err == nil && out.Upgrade != nil {
		_, err = v.DecideUpgrade(ctx, out.Upgrade.ID, true)
	}
	if err != nil {
		t.Fatal(err)
	}
	v.Lock()
}

// titles are the entries of the vault file at path.
func titles(t *testing.T, path string) map[string]vault.CredentialKind {
	t.Helper()
	list, err := rowsOf(openCopy(t, path).ListItems("", nil))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]vault.CredentialKind{}
	for _, e := range list {
		out[e.Title] = e.Credentials[0].Kind
	}
	return out
}

// Another device upgraded the file: keeping mine never brings back the older version.
func TestTypedConflict_KeepMineNeverDowngrades(t *testing.T) {
	h, path := startV1(t, filestore.Desktop{})
	changeType(t, path, "Theirs")
	theirs := readFile(t, path)
	h.tap("Add item")
	h.entries()[1].SetText("Mine")
	h.tap("Save")
	h.tap("Upgrade and save")
	h.waitShows("changed on another device")
	h.tap("Keep mine")
	h.waitShows("Upgrade this vault?")
	h.tap("Upgrade and save")
	h.waitShows("Mine")
	got := titles(t, path)
	if _, there := got["Theirs"]; there || version(readFile(t, path)) != 3 {
		t.Errorf("version %d with %v", version(readFile(t, path)), got)
	}
	if !bytes.Equal(readFile(t, path+".bak"), theirs) {
		t.Error("their version is not in the .bak")
	}
	// The next save works without another question.
	h.draftText("Later", "x")
	h.waitShows("Later")
	if titles(t, path)["Later"] != vault.KindText {
		t.Error("the later save is missing")
	}
}

// Mine needs a newer version than theirs: the upgrade is asked for, and No writes nothing.
func TestTypedConflict_RejectedUpgrade(t *testing.T) {
	h, path := startV1(t, filestore.Desktop{})
	h.draftText("Codes", "mine")
	h.waitShows("Upgrade this vault?")
	if err := os.WriteFile(path, readFile(t, "../testdata/vault-v2.sandi"), 0o600); err != nil {
		t.Fatal(err)
	}
	theirs := readFile(t, path)
	h.tap("Upgrade and save")
	h.waitShows("changed on another device")
	h.tap("Keep mine")
	h.waitShows("Upgrade this vault?")
	h.tap("Cancel")
	if !bytes.Equal(readFile(t, path), theirs) {
		t.Fatal("a rejected upgrade wrote to the vault")
	}
	h.waitShows("changed on another device")
	h.tap("Save mine as a copy")
	h.waitShows("Upgrade this vault?")
	h.tap("Upgrade and save")
	h.waitShows("Saved as a copy")
	copies, _ := filepath.Glob(filepath.Join(h.home, "Old (conflict *).sandi"))
	if len(copies) != 1 || titles(t, copies[0])["Codes"] != vault.KindText || version(readFile(t, copies[0])) != 3 {
		t.Errorf("copies %v", copies)
	}
	if !bytes.Equal(readFile(t, path), theirs) || version(readFile(t, path)) != 2 {
		t.Error("the copy changed the original")
	}
}

// Reload theirs shows their types; a deletion happens only when it is confirmed.
func TestTypedConflict_ReloadAndDelete(t *testing.T) {
	h := start(t)
	path := h.create()
	h.addFile("Key", "id.key", []byte("fake"))
	changeType(t, path, "Theirs")
	h.saveConflicting("Mine")
	h.tap("Reload theirs")
	h.waitShows("Your change was discarded: Added Mine")
	h.tap("OK")
	if !h.shows("Theirs") || !h.shows("Key") {
		t.Fatal("their entries are not shown")
	}
	h.list().Select(0)
	h.tap("Delete")
	h.tap("Cancel")
	if len(titles(t, path)) != 2 {
		t.Error("a cancelled deletion removed an entry")
	}
	h.tap("Delete")
	h.tap("Delete")
	h.waitShows("Theirs")
	if got := titles(t, path); len(got) != 1 || got["Theirs"] != vault.KindText {
		t.Errorf("left after the deletion: %v", got)
	}
}
