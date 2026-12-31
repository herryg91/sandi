package tests

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/domain/vault/repository/vault_repository"
	"github.com/herryg91/sandi/internal/pkg/filestore"
)

// changeOnOtherDevice adds an entry through a second, independent vault on the same file.
func changeOnOtherDevice(t *testing.T, path, title string) {
	t.Helper()
	other := vault.New(vault_repository.New(filestore.Desktop{}, filestore.Files{}))
	ctx := context.Background()
	if err := other.Open(ctx, vault.Location(filestore.FileURI(path)), []byte(master)); err != nil {
		t.Fatal(err)
	}
	if _, err := other.AddItem(ctx, vault.ItemInput{Title: title, Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, PasswordChanged: true, Password: []byte("fake-password-9"), Name: "User password"}}}); err != nil {
		t.Fatal(err)
	}
	other.Lock()
}

// saveConflicting saves an entry on this device after the file changed, and waits for the dialog.
func (h *harness) saveConflicting(title string) {
	h.t.Helper()
	h.tap("Add item")
	h.entries()[1].SetText(title)
	h.tap("Save")
	h.waitShows("changed on another device")
}

// Story 6 #1–#2: Reload theirs names the dropped change and shows their entries.
func TestStory6_ConflictReloadTheirs(t *testing.T) {
	h := start(t)
	path := h.create()
	changeOnOtherDevice(t, path, "From the phone")
	h.saveConflicting("From the laptop")
	h.tap("Reload theirs")
	h.waitShows("Your change was discarded: Added From the laptop")
	if !h.shows("From the phone") {
		t.Error("their entry is not in the list after Reload theirs")
	}
}

// Story 6 #3: Keep mine writes this device's version; theirs is kept in the .bak.
func TestStory6_ConflictKeepMine(t *testing.T) {
	h := start(t)
	path := h.create()
	changeOnOtherDevice(t, path, "From the phone")
	h.saveConflicting("From the laptop")
	h.tap("Keep mine")
	h.waitShows("From the laptop")
	if h.shows("From the phone") {
		t.Error("their entry is shown after Keep mine")
	}
	if _, err := os.Stat(path + ".bak"); err != nil {
		t.Errorf("no .bak with their version: %v", err)
	}
}

// Story 6 #4: Save mine as a copy writes a new file, which becomes the open vault; theirs is untouched.
func TestStory6_ConflictSaveCopy(t *testing.T) {
	h := start(t)
	path := h.create()
	changeOnOtherDevice(t, path, "From the phone")
	before := readFile(t, path)
	h.saveConflicting("From the laptop")
	h.tap("Save mine as a copy")
	h.waitShows("Saved as a copy")
	if !strings.Contains(h.app.Win.Title(), "(conflict ") {
		t.Errorf("window title %q is not the copy", h.app.Win.Title())
	}
	if !bytes.Equal(readFile(t, path), before) {
		t.Error("their file changed")
	}
	copies, _ := filepath.Glob(filepath.Join(h.home, "Passwords (conflict *).sandi"))
	if len(copies) != 1 {
		t.Errorf("copies: %v", copies)
	}
}
