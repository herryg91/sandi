package tests

import (
	"bytes"
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/domain/vault/repository/vault_repository"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/filestore"
)

// openCopy opens a vault file outside the app, as another device does.
func openCopy(t *testing.T, path string) vault.IVault {
	t.Helper()
	v := vault.New(vault_repository.New(filestore.Desktop{}, filestore.Files{}))
	if err := v.Open(context.Background(), vault.Location(filestore.FileURI(path)), []byte(master)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(v.Lock)
	return v
}

// backup saves a dated backup into the home folder from Settings and returns its path.
func (h *harness) backup() string {
	h.t.Helper()
	h.tap("Settings")
	h.tap("Save backup as…")
	for _, o := range h.objects() {
		if b, ok := o.(*widget.Button); ok && b.Visible() && b.Text == "Save" {
			test.Tap(b)
			break
		}
	}
	h.waitShows("Backup saved to")
	files, _ := filepath.Glob(filepath.Join(h.home, "Sandi-*.sandi"))
	if len(files) != 1 {
		h.t.Fatalf("backups: %v", files)
	}
	return files[0]
}

func version(file []byte) uint16 { return binary.BigEndian.Uint16(file[8:]) }

// A backup of all three types is the saved file itself, and its copy lives on its own.
func TestTypedBackup_AllTypes(t *testing.T) {
	ctx := context.Background()
	h := start(t)
	path := h.create()
	text, file := string(textSample(65536)), fileSample(262144)
	h.add("Login", "sam@example.com", "fake-password-1")
	h.draftText("Text", text)
	h.waitShows("Text")
	h.addFile("File", "id 演.key", file)
	saved := readFile(t, path)
	copied := h.backup()
	if !bytes.Equal(readFile(t, copied), saved) || !bytes.Equal(readFile(t, path), saved) {
		t.Fatal("the backup is not the saved file")
	}

	v := openCopy(t, copied)
	list, _ := v.Summaries("")
	if len(list) != 3 {
		t.Fatalf("%d entries in the backup", len(list))
	}
	out := t.TempDir()
	for _, e := range list {
		switch e.Kind {
		case vault.KindLogin:
			if pw, err := v.Reveal(e.ID, vault.SecretPassword); err != nil || string(pw) != "fake-password-1" || e.Username != "sam@example.com" {
				t.Errorf("login: %q, %v", pw, err)
			}
		case vault.KindText:
			if got, err := v.Reveal(e.ID, vault.SecretText); err != nil || string(got) != text {
				t.Errorf("text: %d bytes, %v", len(got), err)
			}
		case vault.KindFile:
			req, err := v.BeginDownload(ctx, e.ID, []byte(master))
			if err != nil || req.Name != "id 演.key" {
				t.Fatalf("%+v, %v", req, err)
			}
			if err := v.FinishDownload(ctx, req.ID, vault.Location(filestore.FileURI(out)), req.Name); err != nil {
				t.Fatal(err)
			}
			if got := readFile(t, filepath.Join(out, req.Name)); !bytes.Equal(got, file) {
				t.Errorf("file: %d other bytes", len(got))
			}
		}
	}
	if _, err := v.DeleteEntry(ctx, list[0].ID); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(readFile(t, path), saved) {
		t.Error("a change in the copy reached the original")
	}
}

// A version 1 vault stays one, with its settings and fields, through a login edit, a settings change and a backup.
func TestTypedBackup_Version1(t *testing.T) {
	ctx := context.Background()
	h, path := startV1(t, filestore.Desktop{})
	before := openCopy(t, path)
	was, _ := before.Summaries("")
	settings, _ := before.Settings()
	h.add("New login", "", "")
	h.waitShows("New login")
	copied := h.backup()
	if v := version(readFile(t, copied)); v != 1 {
		t.Errorf("the backup has version %d", v)
	}
	after := openCopy(t, copied)
	if got, _ := after.Settings(); got != settings {
		t.Errorf("settings %+v, were %+v", got, settings)
	}
	now, _ := after.Summaries("")
	if len(now) != len(was)+1 {
		t.Fatalf("%d entries, were %d", len(now), len(was))
	}
	for _, old := range was {
		a, _ := before.Entry(old.ID)
		b, err := after.Entry(old.ID)
		if err != nil || a.Title != b.Title || a.URL != b.URL || a.Username != b.Username || !a.CreatedAt.Equal(b.CreatedAt) || !a.UpdatedAt.Equal(b.UpdatedAt) {
			t.Errorf("%q changed: %v", old.Title, err)
		}
		for _, field := range []vault.SecretField{vault.SecretPassword, vault.SecretNotes} {
			x, _ := before.Reveal(old.ID, field)
			y, _ := after.Reveal(old.ID, field)
			if !bytes.Equal(x, y) {
				t.Errorf("%q: another %s", old.Title, field)
			}
		}
	}
	// Changing the copy to a newer version leaves the original at version 1.
	out, err := after.AddEntry(ctx, vault.EntryInput{Kind: vault.KindText, Title: "Codes", Text: []byte("x")})
	if err != nil || out.Upgrade == nil {
		t.Fatalf("%+v, %v", out, err)
	}
	if _, err := after.DecideUpgrade(ctx, out.Upgrade.ID, true); err != nil {
		t.Fatal(err)
	}
	if version(readFile(t, copied)) != 2 || version(readFile(t, path)) != 1 {
		t.Error("the upgrade of the copy is missing, or reached the original")
	}
}

// failingStore fails every write while broken.
type failingStore struct {
	filestore.Desktop
	broken bool
}

func (s *failingStore) WriteAtomic(loc string, data, bak []byte) error {
	if s.broken {
		return apperror.New(apperror.VaultSaveFailed, "")
	}
	return s.Desktop.WriteAtomic(loc, data, bak)
}

// A typed change that is only in memory cannot be backed up or downloaded; a later save writes it.
func TestTypedBackup_NeedsASavedVault(t *testing.T) {
	store := &failingStore{}
	h := start(t)
	h = startOn(t, h.fa, h.home, store)
	path := h.create()
	h.addFile("Key", "id.key", []byte("fake"))
	saved := readFile(t, path)
	store.broken = true
	h.tap("Edit")
	h.entries()[1].SetText("Renamed")
	h.tap("Save")
	deadline := time.Now().Add(10 * time.Second)
	for len(h.app.Win.Canvas().Overlays().List()) == 0 && time.Now().Before(deadline) {
		h.objects()
		time.Sleep(10 * time.Millisecond)
	}
	h.tap("OK")
	h.list().Select(0)
	h.tap("Download")
	h.entries()[0].SetText(master)
	h.tap("Choose folder")
	if h.pick.asked == "folder" {
		t.Error("a folder was asked for with a change that is not saved")
	}
	h.tap("Cancel")
	h.tap("Settings")
	if !h.shows("not saved") && !h.button("Save backup as…").Disabled() {
		h.tap("Save backup as…")
		if files, _ := filepath.Glob(filepath.Join(h.home, "Sandi-*.sandi")); len(files) != 0 {
			t.Errorf("backed up an unsaved vault: %v", files)
		}
	}
	if !bytes.Equal(readFile(t, path), saved) {
		t.Error("the vault file changed although writes fail")
	}
	store.broken = false
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
}
