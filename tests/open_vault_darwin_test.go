//go:build !ios

package tests

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/herryg91/sandi/internal/domain/preference"
	"github.com/herryg91/sandi/internal/domain/preference/repository/preference_repository"
	"github.com/herryg91/sandi/internal/pkg/filestore"
)

// Story 3, SC-004: two vaults with one name, a renamed one and a custom folder, across launches.
func TestMacOpen_SameNameAcrossLaunches(t *testing.T) {
	h := start(t)
	files := map[string]string{
		"Passwords.sandi":        "../testdata/vault-v1.sandi",
		".sandi/Passwords.sandi": "../testdata/vault-v3.sandi",
		"Documents/Work":         "../testdata/vault-v2.sandi",
		"Documents/photo.jpg":    "helpers_test.go",
	}
	for path, from := range files {
		full := filepath.Join(h.home, path)
		if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, readFile(t, from), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	uri := func(path string) string { return filestore.FileURI(filepath.Join(h.home, path)) }
	relaunch := func(path string) {
		t.Helper()
		h = startIn(t, h.fa, h.home)
		if !h.hasText("~/"+path) || h.lastVault() != uri(path) {
			t.Fatalf("this launch offers %q, want %s", h.lastVault(), path)
		}
	}
	if err := preference.New(preference_repository.New(h.fa.Preferences())).SetLastVault(uri("Passwords.sandi")); err != nil {
		t.Fatal(err)
	}

	relaunch("Passwords.sandi")
	h.unlock(master)
	h.waitShows("Example Mail")
	h.app.LockNow()
	relaunch("Passwords.sandi")

	// From the former default to a renamed vault in Documents.
	h.tap("Open a different vault")
	h.tap("Open vault")
	h.waitButton("Documents")
	if !h.hasText(h.home) {
		t.Fatal("Open vault does not start in the folder of the last vault")
	}
	h.tap("Documents")
	h.waitButton("Work")
	h.tap("photo.jpg")
	h.waitShows("This file is not a Sandi vault")
	h.tap("OK")
	if h.lastVault() != uri("Passwords.sandi") {
		t.Fatal("a file that is no vault is remembered")
	}
	h.tap("Open vault")
	h.waitButton("Work")
	h.tap("Work")
	h.waitShows("~/Documents/Work")
	h.unlock("not-the-password")
	h.waitShows("Wrong master password or damaged vault file")
	if h.lastVault() != uri("Passwords.sandi") {
		t.Fatal("a refused unlock changed the remembered vault")
	}
	h.unlock(master)
	h.waitButton("Add item")
	h.app.LockNow()
	relaunch("Documents/Work")

	// One click from Documents to the default folder; the file there still has to be chosen.
	h.tap("Open a different vault")
	h.tap("Open vault")
	h.waitButton("Work")
	h.tap("Sandi folder")
	h.waitButton("Passwords.sandi")
	if !h.hasText("~/.sandi") || h.lastVault() != uri("Documents/Work") || len(h.rawEntries()) != 0 {
		t.Fatal("the shortcut did more than show the folder")
	}
	h.tap("Passwords.sandi")
	h.waitShows("~/.sandi/Passwords.sandi")
	relaunch("Documents/Work")
	h.tap("Open a different vault")
	h.tap("Open vault")
	h.waitButton("Work")
	h.tap("Sandi folder")
	h.waitButton("Passwords.sandi")
	h.tap("Passwords.sandi")
	h.unlock(master)
	h.waitButton("Add item")
	h.app.LockNow()
	relaunch(".sandi/Passwords.sandi")

	for path, from := range files {
		if !bytes.Equal(readFile(t, filepath.Join(h.home, path)), readFile(t, from)) {
			t.Errorf("%s changed", path)
		}
	}
	if entries, err := os.ReadDir(filepath.Join(h.home, ".sandi")); err != nil || len(entries) != 1 {
		t.Errorf("the default folder holds %v, %v", entries, err)
	}
}

// Browse opens Fyne's picker in the folder in view; dismissing it goes back there, and a file it returns is opened.
func TestMacOpen_Browse(t *testing.T) {
	h := start(t)
	path := h.create()
	h.app.LockNow()
	documents := filepath.Join(h.home, "Documents")
	if err := os.Mkdir(documents, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(documents, "Work.sandi"), readFile(t, path), 0o600); err != nil {
		t.Fatal(err)
	}
	h.tap("Open a different vault")
	h.tap("Open vault")
	h.waitButton("Passwords.sandi")
	h.tap("Parent folder")
	h.waitButton("Documents")
	h.tap("Documents")
	h.waitButton("Work.sandi")
	h.tap("Browse…")
	if h.overlays() != 2 {
		t.Fatal("Browse did not open the picker over the dialog")
	}
	h.pickerButton("Cancel")
	if h.overlays() != 1 || !h.hasText("~/Documents") {
		t.Fatal("dismissing Browse did not go back to the folder in view")
	}
	h.tap("Browse…")
	h.pickerItem("Work")
	h.pickerButton("Open")
	h.waitShows("~/Documents/Work.sandi")
	if h.overlays() != 0 || h.lastVault() != filestore.FileURI(path) {
		t.Fatal("a dialog stays, or the file is remembered before it is unlocked")
	}
	h.unlock(master)
	h.waitButton("Add item")
	if h.lastVault() != filestore.FileURI(filepath.Join(documents, "Work.sandi")) {
		t.Fatal("the vault from Browse is not remembered")
	}
}

// Another creation that is cancelled or refused leaves the vault of the next launch alone.
func TestMacOpen_CancelledCreationKeepsLastVault(t *testing.T) {
	h := start(t)
	path := h.create()
	h.app.LockNow()
	h.tap("Open a different vault")
	h.tap("Create new vault")
	h.fillMaster()
	h.tap("Create vault")
	h.waitShows("A file with this name already exists")
	h.tap("‹ Back")
	again := startIn(t, h.fa, h.home)
	if !again.hasText("~/.sandi/Passwords.sandi") || again.lastVault() != filestore.FileURI(path) {
		t.Fatalf("the next launch offers %q", again.lastVault())
	}
}
