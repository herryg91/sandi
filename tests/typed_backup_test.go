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

// backup saves a dated backup beside the vault at path from Settings and returns its path.
func (h *harness) backup(path string) string {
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
	files, _ := filepath.Glob(filepath.Join(filepath.Dir(path), "Sandi-*.sandi"))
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
	copied := h.backup(path)
	if !bytes.Equal(readFile(t, copied), saved) || !bytes.Equal(readFile(t, path), saved) {
		t.Fatal("the backup is not the saved file")
	}

	v := openCopy(t, copied)
	list, _ := rowsOf(v.ListItems("", nil))
	if len(list) != 3 {
		t.Fatalf("%d items in the backup", len(list))
	}
	out := t.TempDir()
	for _, e := range list {
		item, err := v.Item(e.ID)
		if err != nil {
			t.Fatal(err)
		}
		switch item.Credentials[0].Kind {
		case vault.KindLogin:
			if pw, err := v.Reveal(e.Credentials[0].ID, vault.SecretPassword); err != nil || string(pw) != "fake-password-1" || item.Credentials[0].Username != "sam@example.com" {
				t.Errorf("login: %q, %v", pw, err)
			}
		case vault.KindText:
			if got, err := v.Reveal(e.Credentials[0].ID, vault.SecretText); err != nil || string(got) != text {
				t.Errorf("text: %d bytes, %v", len(got), err)
			}
		case vault.KindFile:
			req, err := v.BeginDownload(ctx, e.Credentials[0].ID, []byte(master))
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
	if _, err := v.DeleteItem(ctx, list[0].ID); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(readFile(t, path), saved) {
		t.Error("a change in the copy reached the original")
	}
}

// A backup made from version 1 preserves its format, settings and item fields.
func TestTypedBackup_Version1(t *testing.T) {
	ctx := context.Background()
	h, path := startV1(t, filestore.Desktop{})
	before := openCopy(t, path)
	was, _ := rowsOf(before.ListItems("", nil))
	settings, _ := before.Settings()
	copied := h.backup(path)
	if v := version(readFile(t, copied)); v != 1 {
		t.Errorf("the backup has version %d", v)
	}
	after := openCopy(t, copied)
	if got, _ := after.Settings(); got != settings {
		t.Errorf("settings %+v, were %+v", got, settings)
	}
	now, _ := rowsOf(after.ListItems("", nil))
	if len(now) != len(was) {
		t.Fatalf("%d items, were %d", len(now), len(was))
	}
	for _, old := range was {
		a, _ := before.Item(old.ID)
		b, err := after.Item(old.ID)
		if err != nil || a.Title != b.Title || a.URL != b.URL || a.Credentials[0].Username != b.Credentials[0].Username || !a.CreatedAt.Equal(b.CreatedAt) || !a.UpdatedAt.Equal(b.UpdatedAt) {
			t.Errorf("%q changed: %v", old.Title, err)
		}
		for field, id := range map[vault.SecretField]vault.ID{vault.SecretPassword: a.Credentials[0].ID, vault.SecretNotes: old.ID} {
			x, _ := before.Reveal(id, field)
			y, _ := after.Reveal(id, field)
			if !bytes.Equal(x, y) {
				t.Errorf("%q: another %s", old.Title, field)
			}
		}
	}
	// Changing the copy to a newer version leaves the original at version 1.
	out, err := after.AddItem(ctx, vault.ItemInput{Title: "Codes", Credentials: []vault.CredentialInput{{Kind: vault.KindText, Text: []byte("x"), Name: "Secret"}}})
	if err != nil || out.Upgrade == nil {
		t.Fatalf("%+v, %v", out, err)
	}
	if _, err := after.DecideUpgrade(ctx, out.Upgrade.ID, true); err != nil {
		t.Fatal(err)
	}
	if version(readFile(t, copied)) != 3 || version(readFile(t, path)) != 1 {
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
		if files, _ := filepath.Glob(filepath.Join(filepath.Dir(path), "Sandi-*.sandi")); len(files) != 0 {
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

// A backup keeps the folders, an empty one too, and every credential of an item in its order.
func TestTypedBackup_FoldersAndCredentials(t *testing.T) {
	h, path := startWith(t, login("Loose", ""), vault.ItemInput{
		Title: "Demo bank", URL: "https://bank.example.com", Notes: []byte("sample note"), Folder: vault.FolderChoice{Name: "Work"},
		Credentials: []vault.CredentialInput{
			{Kind: vault.KindText, Name: "PIN", Text: []byte("1234")},
			{Kind: vault.KindLogin, Name: "User password", Username: "sam", Password: []byte("fake-password-1")},
		},
	})
	h.tap("All items")
	h.tap("New folder")
	h.entries()[0].SetText("Empty")
	h.tap("Create folder")
	h.button("Empty")
	copied := h.backup(path)
	if !bytes.Equal(readFile(t, copied), readFile(t, path)) {
		t.Fatal("the backup is not the saved file")
	}
	v := openCopy(t, copied)
	list, err := v.ListItems("bank", nil)
	if err != nil || len(list.Folders) != 2 || list.Folders[0].Name != "Empty" || list.Folders[1].Count != 1 || len(list.Rows) != 1 {
		t.Fatalf("%+v, %v", list, err)
	}
	row := list.Rows[0]
	if row.Folder != list.Folders[1].ID || len(row.Credentials) != 2 || row.Credentials[0].Name != "PIN" {
		t.Fatalf("%+v", row)
	}
	for _, c := range []struct {
		id    vault.ID
		field vault.SecretField
		want  string
	}{
		{row.ID, vault.SecretNotes, "sample note"}, {row.Credentials[0].ID, vault.SecretText, "1234"}, {row.Credentials[1].ID, vault.SecretPassword, "fake-password-1"},
	} {
		if got, err := v.Reveal(c.id, c.field); err != nil || string(got) != c.want {
			t.Errorf("%s: %q, %v", c.field, got, err)
		}
	}
}
