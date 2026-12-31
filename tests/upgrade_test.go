package tests

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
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
	h.tap("Add item")
	h.tap("Secret Text")
	e := h.entries()
	e[1].SetText(title)
	e[3].SetText(text)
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
	if e := h.entries(); e[1].Text != "Codes" || e[3].Text != "DEMO-01\n" || h.button("Save").Disabled() {
		t.Fatal("Cancel did not return to the draft")
	}
	h.tap("Save")
	h.tap("Upgrade and save")
	h.waitShows("Vault upgraded")
	h.tap("OK")
	h.waitShows("Codes")
	kept, _ := filepath.Glob(filepath.Join(h.home, "Old.sandi.pre-v3-*.bak"))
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

func TestUpgrade_LoginAsks(t *testing.T) {
	h, path := startV1(t, filestore.Desktop{})
	h.tap("Add item")
	h.entries()[1].SetText("New login")
	h.tap("Save")
	h.waitShows("Upgrade this vault?")
	if h.shows("Not a web address") {
		t.Fatal("the upgrade showed an empty removed URL list")
	}
	h.tap("Upgrade and save")
	h.waitShows("Vault upgraded")
	if version(readFile(t, path)) != 3 {
		t.Fatal("a confirmed login save did not upgrade the vault")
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
	if e := h.entries(); e[3].Text != "DEMO-01" {
		t.Fatal("cancelling the folder lost the draft")
	}

	h.tap("Save")
	h.copyTo("Old.sandi")
	h.waitShows("A file with this name already exists")
	if e := h.entries(); e[3].Text != "DEMO-01" || !bytes.Equal(readFile(t, path), before) {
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
	if err := os.WriteFile(path, readFile(t, "../testdata/vault-v2.sandi"), 0o600); err != nil {
		t.Fatal(err)
	}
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
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	h := startOn(t, test.NewTempApp(t), home, store)
	path := h.create()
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

func TestUpgrade_RemovedURLAndDraft(t *testing.T) {
	before := legacyURLSample(t)
	h, path := startLegacy(t, filestore.Desktop{}, before, "Demo music")
	h.list().Select(0)
	h.waitShows("Music app")
	h.tap("Reveal")
	h.copyPassword()
	if h.shows("Upgrade this vault?") || !bytes.Equal(readFile(t, path), before) {
		t.Fatal("reading or copying changed the vault")
	}
	h.tap("Edit")
	h.entries()[1].SetText("Renamed sample")
	h.tap("Save")
	h.waitShows("Upgrade this vault?")
	h.waitShows("Music app")
	if !h.speaks("Music app") {
		t.Errorf("the removed URL is not read out: %v", h.spoken())
	}
	h.waitShows("Renamed sample")
	h.tap("Cancel")
	if h.entries()[1].Text != "Renamed sample" || h.entries()[2].Text != "Music app" ||
		!bytes.Equal(readFile(t, path), before) {
		t.Fatal("declining lost the draft or changed the file")
	}
	h.tap("Save")
	h.waitShows("Music app")
	h.tap("Upgrade and save")
	h.waitShows("Vault upgraded")
	h.tap("OK")
	old := openCopy(t, path)
	rows, err := rowsOf(old.ListItems("", nil))
	if err != nil || len(rows) != 1 || rows[0].URL != "" || rows[0].Title != "Renamed sample" {
		t.Fatalf("after upgrade: %+v, %v", rows, err)
	}
	copies, _ := filepath.Glob(filepath.Join(h.home, "Old.sandi.pre-v3-*.bak"))
	if len(copies) != 1 || !bytes.Equal(readFile(t, copies[0]), before) {
		t.Fatal("the previous file was not kept intact")
	}
	h.add("Another item", "", "")
	if h.shows("Upgrade this vault?") {
		t.Fatal("a v3 vault asked to upgrade")
	}
}

// An upgrade beside an open form changes the stored URL: a URL that was not touched in the form is no reason to refuse it.
func TestUpgrade_BesideAnOpenForm(t *testing.T) {
	h, path := startLegacy(t, filestore.Desktop{}, legacyURLSample(t), "Demo music")
	h.list().Select(0)
	h.tap("Edit")
	h.entries()[1].SetText("Renamed sample")
	h.tap("All items")
	h.tap("New folder")
	h.entries()[0].SetText("Work")
	h.tap("Create folder")
	h.waitShows("Upgrade this vault?")
	h.tap("Upgrade and save")
	h.waitShows("Vault upgraded")
	h.tap("OK")
	h.tap("Save")
	rows, err := rowsOf(openCopy(t, path).ListItems("", nil))
	if err != nil || len(rows) != 1 || rows[0].URL != "" || rows[0].Title != "Renamed sample" {
		t.Fatalf("after the edit: %+v, %v", rows, err)
	}
	h.tap("Edit")
	h.entries()[2].SetText("https://demo.example")
	h.tap("Save")
	if rows, err = rowsOf(openCopy(t, path).ListItems("", nil)); err != nil || rows[0].URL != "https://demo.example" {
		t.Fatalf("after a new URL: %+v, %v", rows, err)
	}
}

func TestUpgrade_InvalidURLKeepsForm(t *testing.T) {
	h := start(t)
	h.create()
	h.tap("Add item")
	h.entries()[1].SetText("New login")
	h.entries()[2].SetText("shop.example.com")
	h.tap("Save")
	h.waitShows("Start with http:// or https://")
	if h.entries()[2].Text != "shop.example.com" || h.button("Save").Disabled() {
		t.Fatal("invalid URL lost the draft")
	}
	h.entries()[2].SetText("HTTPS://shop.example.com")
	h.tap("Save")
	h.waitShows("New login")
}

// A merge as the first change of an older vault: its preview, the question and the result say the same (FR-024).
func TestUpgrade_MergeIsTheFirstSave(t *testing.T) {
	before := legacyURLSample(t, "Demo radio", "Demo video")
	h, path := startLegacy(t, filestore.Desktop{}, before, "Demo music")
	h.tap("Select")
	h.tap("Select Demo music, Login")
	h.tap("Select Demo radio, Login")
	h.tap("Merge")
	h.waitShows("Added to the notes: Music app")
	h.tap("Merge items")
	h.waitShows("Upgrade this vault?")
	if !h.shows("Demo video") || !bytes.Equal(readFile(t, path), before) {
		t.Fatal("the question misses the other URL, or the vault changed before the answer")
	}
	h.tap("Upgrade and save")
	h.waitShows("Vault upgraded")
	h.tap("OK")
	saved := openCopy(t, path)
	rows, err := rowsOf(saved.ListItems("", nil))
	if err != nil || len(rows) != 2 || rows[0].Title != "Demo music" || rows[0].URL != "" || len(rows[0].Credentials) != 2 || rows[1].URL != "" {
		t.Fatalf("after the merge: %+v, %v", rows, err)
	}
	notes, err := saved.Reveal(rows[0].ID, vault.SecretNotes)
	if err != nil || strings.Count(string(notes), "Music app") != 2 {
		t.Fatalf("notes %q, %v", notes, err)
	}
	for _, c := range rows[0].Credentials {
		if pw, err := saved.Reveal(c.ID, vault.SecretPassword); err != nil || string(pw) != "example-password" {
			t.Errorf("%s: password %q, %v", c.Name, pw, err)
		}
	}
}
