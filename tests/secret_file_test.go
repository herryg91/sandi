package tests

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/filestore"
	"github.com/herryg91/sandi/internal/ui"
)

func TestSecretFile_DownloadOneCredentialFromItem(t *testing.T) {
	h := start(t)
	path := h.create()
	h.addFile("Keys", "one.key", []byte("first sample"))
	rows, err := rowsOf(openCopy(t, path).ListItems("", nil))
	if err != nil || len(rows) != 1 {
		t.Fatalf("list: %v", err)
	}
	h.tap("Add credential")
	h.tap("Secret File")
	h.upload("Upload file", writeSample(t, "two.key", []byte("second sample")), "two.key")
	h.tap("Save")
	h.list().Select(1)
	out := t.TempDir()
	if name := h.approve(out).Text; name != "one.key" {
		t.Fatalf("approved %q", name)
	}
	h.tap("Download")
	h.waitShows("File downloaded")
	files, err := os.ReadDir(out)
	if err != nil || len(files) != 1 || files[0].Name() != "one.key" || string(readFile(t, filepath.Join(out, "one.key"))) != "first sample" {
		t.Fatalf("files: %v, %v", files, err)
	}
	v := openCopy(t, path)
	item, err := v.Item(rows[0].ID)
	if err != nil || len(item.Credentials) != 2 {
		t.Fatalf("item: %v", err)
	}
	ctx := context.Background()
	req, err := v.BeginDownload(ctx, item.Credentials[1].ID, []byte(master))
	if err != nil || req.Name != "two.key" {
		t.Fatalf("second approval: %+v, %v", req, err)
	}
	v.CancelTransfer(req.ID)
}

// fakePicker stands for the system's file and folder pickers: a test gives the answer when it wants.
type fakePicker struct {
	answer func(vault.Location, error)
	asked  string
	open   int
}

func (p *fakePicker) ask(kind string, answer func(vault.Location, error)) func() {
	p.asked, p.answer = kind, answer
	p.open++
	closed := false
	return func() {
		if !closed {
			closed = true
			p.open--
		}
	}
}

func (p *fakePicker) File(answer func(vault.Location, error)) func() { return p.ask("file", answer) }
func (p *fakePicker) Folder(answer func(vault.Location, error)) func() {
	return p.ask("folder", answer)
}

// choose answers the open picker with path, or with nothing for "".
func (h *harness) choose(kind, path string) {
	h.t.Helper()
	if h.pick.asked != kind || h.pick.open != 1 {
		h.t.Fatalf("%d pickers are open, the last for a %q, want a %q", h.pick.open, h.pick.asked, kind)
	}
	loc := vault.Location("")
	if path != "" {
		loc = vault.Location(filestore.FileURI(path))
	}
	h.pick.answer(loc, nil)
	h.objects()
}

// upload picks path on the open form and waits until the form shows want.
func (h *harness) upload(button, path, want string) {
	h.t.Helper()
	h.tap(button)
	h.choose("file", path)
	h.waitShows(want)
	if h.pick.open != 0 {
		h.t.Error("the picker's access was not given up")
	}
}

// addFile saves a secret file and leaves its details on screen.
func (h *harness) addFile(title, name string, data []byte) {
	h.t.Helper()
	h.tap("Add item")
	h.tap("Secret File")
	h.entries()[1].SetText(title)
	h.upload("Upload file", writeSample(h.t, name, data), name)
	h.tap("Save")
	h.waitShows(title)
	h.button("Download")
}

// approve opens the download of the entry on screen and gets as far as the file name.
func (h *harness) approve(folder string) *ui.Entry {
	h.t.Helper()
	h.tap("Download")
	if !h.shows("Anyone with access to this copy can read it without your vault password.") {
		h.t.Fatal("no warning before the download")
	}
	h.entries()[0].SetText(master)
	h.tap("Choose folder")
	h.choose("folder", folder)
	return h.entries()[0]
}

func TestSecretFile_RoundTrip(t *testing.T) {
	h := start(t)
	h.create()
	for name, data := range map[string][]byte{
		"one.bin":   {0},
		"id key 演":  []byte("\x00\xff\r\n\tfake key\n"),
		"large.bin": bytes.Repeat([]byte{0, 1, 0xfe, 0xff}, vault.MaxFile/4),
	} {
		h.addFile("T "+name, name, data)
		h.app.LockNow()
		h.unlock(master)
		h.waitShows("T " + name)
		for i := range h.list().Length() {
			h.list().Select(i)
			if h.shows(name) && len(h.buttons("Download")) > 0 && h.detailsOf(name) {
				break
			}
		}
		if len(h.buttons("Copy"))+len(h.buttons("Reveal"))+len(h.buttons("Show")) > 0 {
			t.Error("a file offers a copy or a preview")
		}
		dir := t.TempDir()
		if got := h.approve(dir).Text; got != name {
			t.Errorf("suggested %q, want %q", got, name)
		}
		if left, _ := os.ReadDir(dir); len(left) != 0 {
			t.Error("a file was made before the last confirmation")
		}
		h.tap("Download")
		h.waitShows("File downloaded")
		if got, err := os.ReadFile(filepath.Join(dir, name)); err != nil || !bytes.Equal(got, data) {
			t.Errorf("%s: %d bytes came back, want the same %d, %v", name, len(got), len(data), err)
		}
		if h.pick.open != 0 {
			t.Error("the folder's access was not given up")
		}
		h.tap("OK")
	}
}

// detailsOf reports whether the details pane shows the file called name: only there the name is a path text of its own.
func (h *harness) detailsOf(name string) bool {
	for _, o := range h.objects() {
		if v, ok := o.(*ui.Text); ok && v.String() == name {
			return true
		}
	}
	return false
}

func TestSecretFile_AddNeedsAnAcceptedFile(t *testing.T) {
	h := start(t)
	h.create()
	h.tap("Add item")
	h.tap("Secret File")
	h.entries()[1].SetText("Key")
	if !h.shows("File · 1 byte to 256 KB") || !h.shows("Save stores a copy in this vault. The original stays on your device.") {
		t.Error("the limits or the hint are missing")
	}
	disabled := func(step string, want bool) {
		t.Helper()
		if h.button("Save").Disabled() != want {
			t.Errorf("%s: Save disabled is %v", step, !want)
		}
	}
	disabled("no file", true)
	h.tap("Upload file")
	h.choose("file", "")
	disabled("picker cancelled", true)
	big := writeSample(t, "big", make([]byte, vault.MaxFile+1))
	h.upload("Upload file", big, "File exceeds the 256 KB limit. Choose a smaller file.")
	disabled("too large", true)
	h.upload("Upload file", writeSample(t, "none", nil), "An empty file cannot be saved")
	disabled("empty", true)
	h.upload("Upload file", writeSample(t, "id.key", []byte("0123456789")), "< 0.01 KB (10 bytes)")
	disabled("accepted", false)
	h.upload("Upload new file", big, "File exceeds the 256 KB limit. Your previous selection is unchanged.")
	if disabled("rejected replacement", false); !h.shows("id.key") {
		t.Error("the accepted file is no longer shown")
	}
	h.tap("Upload new file")
	h.pick.answer("", errors.New("picker broke"))
	h.objects()
	disabled("picker failed", false)
	h.tap("Save")
	h.button("Download")
	if !h.shows("id.key") || !h.shows("< 0.01 KB (10 bytes)") {
		t.Error("the saved file is not the accepted one")
	}
}

func TestSecretFile_EditKeepsOrReplaces(t *testing.T) {
	h := start(t)
	h.create()
	h.addFile("Key", "first.key", []byte("first"))
	h.tap("Edit")
	h.entries()[1].SetText("Renamed")
	h.upload("Upload new file", writeSample(t, "big", make([]byte, vault.MaxFile+1)), "Your previous selection is unchanged.")
	h.tap("Save")
	h.waitShows("Renamed")
	dir := t.TempDir()
	h.approve(dir)
	h.tap("Download")
	h.waitShows("File downloaded")
	h.tap("OK")
	if got, _ := os.ReadFile(filepath.Join(dir, "first.key")); string(got) != "first" {
		t.Errorf("a title edit changed the file to %q", got)
	}
	h.tap("Edit")
	h.upload("Upload new file", writeSample(t, "second.key", []byte("second")), "second.key")
	h.tap("Save")
	h.button("Download")
	if name := h.approve(dir); name.Text != "second.key" {
		t.Errorf("suggested %q", name.Text)
	}
	h.tap("Download")
	h.waitShows("File downloaded")
	if got, _ := os.ReadFile(filepath.Join(dir, "second.key")); string(got) != "second" {
		t.Errorf("the replacement came back as %q", got)
	}
}

// Changing the type discards a chosen file, after asking.
func TestSecretFile_TypeChangeDropsTheFile(t *testing.T) {
	h := start(t)
	h.create()
	h.tap("Add item")
	h.tap("Secret File")
	h.entries()[1].SetText("Key")
	h.upload("Upload file", writeSample(t, "id.key", []byte("x")), "id.key")
	h.tap("Secret Text")
	h.tap("Keep editing")
	if !h.shows("id.key") {
		t.Fatal("Keep editing dropped the file")
	}
	h.tap("Secret Text")
	h.tap("Discard and change")
	h.tap("Secret File")
	if h.shows("id.key") || !h.button("Save").Disabled() {
		t.Error("the discarded file is still there")
	}
}

func TestSecretFile_DownloadStops(t *testing.T) {
	h := start(t)
	h.create()
	h.addFile("Key", "id.key", []byte("fake"))
	dir := t.TempDir()
	left := func(step string, want int) {
		t.Helper()
		if got, _ := os.ReadDir(dir); len(got) != want {
			t.Errorf("%s: %d files, want %d", step, len(got), want)
		}
	}

	h.tap("Download")
	pw := h.entries()[0]
	pw.SetText("wrong")
	h.tap("Choose folder")
	if !h.shows("Wrong master password. Nothing was downloaded") || pw.Text != "" || h.pick.asked == "folder" {
		t.Error("a wrong password went on, or stayed in the field")
	}
	h.tap("Cancel")

	h.tap("Download")
	h.entries()[0].SetText(master)
	h.tap("Choose folder")
	h.choose("folder", "")
	if len(h.app.Win.Canvas().Overlays().List()) != 0 {
		t.Error("a dialog is open after the folder picker was cancelled")
	}

	name := h.approve(dir)
	if name.SetText(""); !h.button("Download").Disabled() {
		t.Error("a download without a name is offered")
	}
	h.tap("Cancel")
	left("cancelled at the name", 0)

	for bad, msg := range map[string]string{"../x": "This name or folder can't be used", "NUL": "This name or folder can't be used"} {
		h.approve(dir).SetText(bad)
		h.tap("Download")
		h.waitShows(msg)
		h.tap("OK")
	}
	left("unusable names", 0)

	p := filepath.Join(dir, "id.key")
	if err := os.WriteFile(p, []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	h.approve(dir)
	h.tap("Download")
	h.waitShows("A file with this name already exists and was not changed.")
	h.tap("OK")
	if got, _ := os.ReadFile(p); string(got) != "mine" {
		t.Error("an existing file was changed")
	}
	h.approve(dir).SetText("other.key")
	h.tap("Download")
	h.waitShows("File downloaded")
	left("another name", 2)
}

// A lock at any step drops the picker, the file and the approval; a late answer does nothing.
func TestSecretFile_LockDropsEverything(t *testing.T) {
	h := start(t)
	h.create()
	h.addFile("Key", "id.key", []byte("fake"))
	dir := t.TempDir()
	unlock := func(step string) {
		t.Helper()
		if h.pick.open != 0 {
			t.Errorf("%s: the picker is still open", step)
		}
		h.pick.answer(vault.Location(filestore.FileURI(dir)), nil)
		h.objects()
		if len(h.app.Win.Canvas().Overlays().List()) != 0 || h.shows("Save the copy") {
			t.Errorf("%s: a late answer opened something on a locked vault", step)
		}
		h.unlock(master)
		h.waitShows("Key")
		if h.shows("Unsaved changes discarded") {
			h.tap("OK")
		}
	}

	h.tap("Add item")
	h.tap("Secret File")
	h.tap("Upload file")
	h.app.LockNow()
	unlock("file picker")

	h.list().Select(0)
	h.tap("Download")
	h.entries()[0].SetText(master)
	h.tap("Choose folder")
	h.app.LockNow()
	unlock("folder picker")

	h.list().Select(0)
	h.approve(dir)
	h.app.LockNow()
	if h.shows("Save the copy") {
		t.Error("the confirmation is still open on a locked vault")
	}
	unlock("confirmation")
	if got, _ := os.ReadDir(dir); len(got) != 0 {
		t.Errorf("files after the locks: %v", got)
	}
}

// Away for longer than allowed: the answer of the picker is dropped, as the vault locks first.
func TestSecretFile_LockWhileAway(t *testing.T) {
	h := start(t)
	h.create()
	h.tap("Add item")
	h.tap("Secret File")
	h.tap("Upload file")
	answer := h.pick.answer
	h.app.LockNow()
	answer(vault.Location(filestore.FileURI(writeSample(t, "late.key", []byte("late")))), nil)
	time.Sleep(50 * time.Millisecond)
	if h.shows("late.key") {
		t.Error("a file was accepted after the lock")
	}
	if len(h.entries()) != 1 {
		t.Error("not on the unlock screen")
	}
}

// Nothing of a file reaches the clipboard, and neither the list nor the title shows its name.
func TestSideLeak_SecretFile(t *testing.T) {
	h := start(t)
	h.create()
	h.addFile("Key", "private-name.key", []byte("fake-body"))
	if got := h.fa.Clipboard().Content(); got != "" {
		t.Errorf("clipboard holds %q", got)
	}
	if strings.Contains(h.app.Win.Title(), "private-name") {
		t.Error("the window title names the file")
	}
	h.tap("Add item")
	if h.shows("private-name") {
		t.Error("the list shows the file's name")
	}
	for _, o := range h.objects() {
		if b, ok := o.(*ui.Button); ok && b.AccessibilityLabel() == "Copy" {
			t.Error("the list offers to copy a file")
		}
	}
	h.app.LockNow()
	if h.shows("private-name") {
		t.Error("the file's name is on screen after a lock")
	}
	_ = filepath.WalkDir(h.home, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && (bytes.Contains(readFile(t, p), []byte("private-name")) || bytes.Contains(readFile(t, p), []byte("fake-body"))) {
			t.Errorf("%s holds the name or the bytes", filepath.Base(p))
		}
		return nil
	})
}
