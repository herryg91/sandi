package tests

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/filestore"
)

// unsafeStore is a folder that cannot replace the vault at loc safely.
type unsafeStore struct {
	filestore.Desktop
	loc string
}

func (s *unsafeStore) CheckSafe(loc string) error {
	if s.loc != "" && loc == s.loc {
		return apperror.New(apperror.VaultUnsafeStorage, "")
	}
	return s.Desktop.CheckSafe(loc)
}

func (h *harness) draftText(title, text string) {
	h.t.Helper()
	h.tap("Add entry")
	h.tap("Secret Text")
	e := h.entries()
	e[1].SetText(title)
	e[2].SetText(text)
	h.tap("Save")
}

// copyTo answers the dialog about unsafe storage with a copy called name in the home folder.
func (h *harness) copyTo(name string) {
	h.t.Helper()
	h.tap("Save as a copy")
	h.tap("Choose folder")
	for _, o := range h.objects() {
		if b, ok := o.(*widget.Button); ok && b.Text == "Open" {
			b.OnTapped()
			break
		}
	}
	h.waitShows(filepath.Base(h.home))
	h.entries()[0].SetText(name)
	cancel, choose := h.button("Cancel"), h.button("Choose folder")
	test.Tap(h.button("Save copy"))
	if !cancel.Disabled() || !choose.Disabled() {
		h.t.Error("Cancel or Choose folder still works while the copy is written")
	}
}

func TestUpgrade_AskThenKeepOldCopy(t *testing.T) {
	h, path := startV1(t, filestore.Desktop{})
	before := readFile(t, path)
	h.draftText("Codes", "DEMO-01\n")
	h.waitShows("Upgrade this vault?")
	h.tap("Cancel")
	if !bytes.Equal(readFile(t, path), before) {
		t.Fatal("Cancel changed the vault")
	}
	if e := h.entries(); e[1].Text != "Codes" || e[2].Text != "DEMO-01\n" || h.button("Save").Disabled() {
		t.Fatal("Cancel did not return to the draft")
	}
	h.tap("Save")
	h.tap("Upgrade and save")
	h.waitShows("Vault upgraded")
	h.tap("OK")
	h.waitShows("Codes")
	kept, _ := filepath.Glob(filepath.Join(h.home, "Old.sandi.pre-v2-*.bak"))
	if len(kept) != 1 || !bytes.Equal(readFile(t, kept[0]), before) {
		t.Fatalf("the old vault was not kept as it was: %v", kept)
	}
	h.draftText("More codes", "DEMO-02")
	h.waitShows("More codes")
	if h.shows("Upgrade this vault?") {
		t.Error("asked again after the upgrade")
	}
}

// A lock drops the question and the draft with it.
func TestUpgrade_LockDropsRequest(t *testing.T) {
	h, path := startV1(t, filestore.Desktop{})
	before := readFile(t, path)
	h.draftText("Codes", "DEMO-01")
	yes := h.button("Upgrade and save")
	h.app.LockNow()
	yes.OnTapped()
	h.unlock(master)
	h.waitShows("Unsaved changes discarded")
	if h.shows("Upgrade this vault?") || !bytes.Equal(readFile(t, path), before) {
		t.Error("the request survived the lock")
	}
}

// A login on an old vault saves without a question.
func TestUpgrade_LoginNeedsNone(t *testing.T) {
	h, _ := startV1(t, filestore.Desktop{})
	h.add("New login", "sam", "fake-password-1")
	if h.shows("Upgrade this vault?") {
		t.Error("a login asked for an upgrade")
	}
}

func TestUpgrade_UnsafeStorageSavesElsewhere(t *testing.T) {
	store := &unsafeStore{}
	h, path := startV1(t, store)
	store.loc = filestore.FileURI(path)
	before := readFile(t, path)
	h.draftText("Codes", "DEMO-01")
	h.waitShows("Unable to upgrade this vault")
	if !h.shows("Older versions of Sandi cannot open the new copy.") {
		t.Error("the compatibility of the copy is not explained")
	}
	h.tap("Save as a copy")
	h.waitShows("File name")
	h.tap("Cancel")
	if e := h.entries(); e[2].Text != "DEMO-01" {
		t.Fatal("cancelling the folder lost the draft")
	}

	h.tap("Save")
	h.copyTo("Old.sandi")
	h.waitShows("A file with this name already exists")
	if e := h.entries(); e[2].Text != "DEMO-01" || !bytes.Equal(readFile(t, path), before) {
		t.Fatal("a failed copy lost the draft or changed the vault")
	}
	h.tap("Save")
	h.copyTo("Moved.sandi")
	h.waitShows("Saved as a copy")
	h.tap("OK")
	h.waitShows("Codes")
	if h.app.Win.Title() != "Sandi — Moved.sandi" || !bytes.Equal(readFile(t, path), before) {
		t.Errorf("title %q, original changed %v", h.app.Win.Title(), !bytes.Equal(readFile(t, path), before))
	}
	if _, err := os.Stat(filepath.Join(h.home, "Moved.sandi")); err != nil {
		t.Error(err)
	}
}

// The file changed in a folder that cannot replace it: Save mine as a copy ends in another folder.
func TestUpgrade_UnsafeStorageInConflict(t *testing.T) {
	store := &unsafeStore{}
	h, path := startV1(t, store)
	store.loc = filestore.FileURI(path)
	changeOnOtherDevice(t, path, "Theirs")
	theirs := readFile(t, path)
	h.draftText("Codes", "DEMO-01")
	h.waitShows("Unable to upgrade this vault")
	h.copyTo("First.sandi")
	h.waitShows("changed on another device")
	h.tap("Save mine as a copy")
	h.waitShows("Unable to upgrade this vault")
	h.copyTo("Moved.sandi")
	h.waitShows("Saved as a copy")
	if got := titles(t, filepath.Join(h.home, "Moved.sandi")); got["Codes"] != vault.KindText {
		t.Errorf("the copy holds %v", got)
	}
	if !bytes.Equal(readFile(t, path), theirs) {
		t.Error("the copy changed the original")
	}
}

// The same version on unsafe storage says nothing about upgrades.
func TestUpgrade_SameVersionUnsafe(t *testing.T) {
	store := &unsafeStore{}
	h, path := startV1(t, store)
	store.loc = filestore.FileURI(path)
	h.tap("Settings")
	h.entries()[0].SetText("7")
	h.tap("Save")
	h.waitShows("Unable to save this vault")
	if h.shows("upgrade") || h.shows("Older versions") {
		t.Error("a plain save speaks of an upgrade")
	}
	h.tap("Cancel")
	if h.entries()[0].Text != "7" {
		t.Error("the settings draft was lost")
	}
}
