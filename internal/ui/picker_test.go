//go:build !android

package ui

import (
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/test"

	"github.com/herryg91/sandi/internal/domain/vault"
)

// A file picker opens in the folder last picked, else the vault's folder, else home; a folder
// that is gone is skipped.
func TestPickerStartsInLastFolder(t *testing.T) {
	test.NewTempApp(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home) // os.UserHomeDir reads this one on Windows
	vaultDir := filepath.Join(t.TempDir(), "deep", "inside")
	pickedDir := filepath.Join(t.TempDir(), "backups")
	for _, d := range []string{vaultDir, pickedDir} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	lister := func(p string) fyne.ListableURI {
		l, err := storage.ListerForURI(storage.NewFileURI(p))
		if err != nil {
			t.Fatal(err)
		}
		return l
	}
	a := &App{}
	check := func(step, want string) {
		t.Helper()
		got := a.pickerStart()
		if got == nil || filepath.Clean(got.Path()) != want {
			t.Errorf("%s: picker opens in %v, want %s", step, got, want)
		}
	}

	check("no vault yet", home)
	a.loc = vault.Location(storage.NewFileURI(filepath.Join(vaultDir, "Passwords.sandi")).String())
	check("a vault is known", vaultDir)
	a.lastFolder = lister(pickedDir)
	check("a folder was picked", pickedDir)
	if err := os.RemoveAll(pickedDir); err != nil {
		t.Fatal(err)
	}
	check("the picked folder is gone", vaultDir)
	if err := os.RemoveAll(vaultDir); err != nil {
		t.Fatal(err)
	}
	check("the vault's folder is gone too", home)
}
