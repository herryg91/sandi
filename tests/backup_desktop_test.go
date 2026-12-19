//go:build !android

package tests

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func TestBackupDesktopSettingsSave(t *testing.T) {
	h := start(t)
	path := h.create()
	h.add("Synthetic entry", "sample", "test-only-entry-password")
	before := readFile(t, path)
	h.tap("Settings")
	h.tap("Save backup as…")
	found := false
	for _, obj := range h.objects() {
		if button, ok := obj.(*widget.Button); ok && button.Visible() && button.Text == "Save" {
			test.Tap(button)
			found = true
			break
		}
	}
	if !found {
		t.Fatal("folder confirmation button missing")
	}
	h.waitShows("Backup saved to")
	h.waitShows("drive.google.com")
	files, err := filepath.Glob(filepath.Join(h.home, "Sandi-*.sandi"))
	if err != nil || len(files) != 1 {
		t.Fatalf("copy: %v %v", files, err)
	}
	h.waitShows(filepath.Base(files[0]))
	if !bytes.Equal(readFile(t, files[0]), before) || !bytes.Equal(readFile(t, path), before) {
		t.Fatal("save did not preserve the original vault bytes")
	}
}

func TestBackupDesktopCancelAndRetry(t *testing.T) {
	h := start(t)
	h.create()
	h.tap("Settings")
	pressPicker := func(label string) {
		t.Helper()
		for _, obj := range h.objects() {
			if button, ok := obj.(*widget.Button); ok && button.Visible() && button.Text == label {
				test.Tap(button)
				return
			}
		}
		t.Fatalf("picker action %q missing", label)
	}
	save := h.button("Save backup as…")
	test.Tap(save)
	test.Tap(save)
	if !save.Disabled() {
		t.Fatal("duplicate tap was accepted")
	}
	pressPicker("Cancel")
	h.waitShows("To use an earlier version")
	if save.Disabled() {
		t.Fatal("cancel did not release the request")
	}

	// Remove only the destination after the picker has opened it.
	destination := filepath.Join(t.TempDir(), "destination")
	if err := os.Mkdir(destination, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", destination)
	t.Setenv("USERPROFILE", destination)
	test.Tap(save)
	moved := destination + "-moved"
	if err := os.Rename(destination, moved); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := os.Stat(moved); err == nil {
			_ = os.Rename(moved, destination)
		}
	})
	pressPicker("Save")
	h.waitShows("Could not save the backup")
	if err := os.Rename(moved, destination); err != nil {
		t.Fatal(err)
	}
	test.Tap(save)
	pressPicker("Save")
	h.waitShows("Backup saved to")
}
