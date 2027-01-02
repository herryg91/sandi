//go:build !ios

package tests

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/herryg91/sandi/internal/domain/preference"
	"github.com/herryg91/sandi/internal/domain/preference/repository/preference_repository"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/filestore"
)

// unconfirmedStore publishes the first new vault and then cannot tell whether it did.
type unconfirmedStore struct {
	filestore.Desktop
	writes int
}

func (s *unconfirmedStore) WriteInitial(loc string, data []byte, homeChild string) error {
	s.writes++
	if err := s.Desktop.WriteInitial(loc, data, homeChild); err != nil || s.writes > 1 {
		return err
	}
	return apperror.New(apperror.VaultCreateUnconfirmed, "")
}

func (h *harness) lastVault() string {
	last, _ := preference.New(preference_repository.New(h.fa.Preferences())).LastVault()
	return last
}

// Story 2 #4, SC-003: every refusal says why, touches nothing, and another folder works without starting over.
func TestMacCreate_RefusedThenElsewhere(t *testing.T) {
	store := &unconfirmedStore{}
	for _, tc := range []struct {
		name, message string
		store         filestore.Store
		setup         func(t *testing.T, h *harness, folder string)
		custom        bool
	}{
		{name: "name taken", message: "A file with this name already exists", setup: func(t *testing.T, _ *harness, folder string) {
			if err := os.Mkdir(folder, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(folder, "Passwords.sandi"), []byte("original"), 0o600); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "default is a file", message: "This folder is unavailable. Choose another folder.", setup: func(t *testing.T, _ *harness, folder string) {
			if err := os.WriteFile(folder, []byte("original"), 0o600); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "default is read-only", message: "Can't save: Sandi has no permission to write to this folder", setup: func(t *testing.T, _ *harness, folder string) {
			if err := os.Mkdir(folder, 0o500); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(folder, 0o700) })
		}},
		{name: "custom folder is gone", message: "This folder is unavailable. Choose another folder.", custom: true, setup: func(t *testing.T, _ *harness, folder string) {
			if err := os.Remove(folder); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "not confirmed", message: "The file may have been created.", store: store, setup: func(*testing.T, *harness, string) {}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := start(t)
			if tc.store != nil {
				h = startOn(t, h.fa, h.home, tc.store)
			}
			for _, name := range []string{"Gone", "Writable"} {
				if err := os.Mkdir(filepath.Join(h.home, name), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			const before = "file:///earlier/Passwords.sandi"
			if err := preference.New(preference_repository.New(h.fa.Preferences())).SetLastVault(before); err != nil {
				t.Fatal(err)
			}
			h.tap("Create new vault")
			folder := filepath.Join(h.home, ".sandi")
			if tc.custom {
				folder = filepath.Join(h.home, "Gone")
				h.tap("Change")
				h.pickFolder("Gone")
				h.tap("Use this file")
			}
			tc.setup(t, h, folder)
			shown := "~/" + filepath.Base(folder) + "/Passwords.sandi"
			h.fillMaster()
			h.tap("Create vault")
			h.waitShows(tc.message)
			if !h.hasText(shown) || h.lastVault() != before || h.button("Change").Disabled() || h.button("Create vault").Disabled() {
				t.Fatal("a refusal changed the path or the remembered vault, or blocks the retry")
			}
			if store.writes > 1 {
				t.Fatal("an uncertain write was repeated")
			}
			if _, err := os.Lstat(filepath.Join(h.home, "Passwords.sandi")); !os.IsNotExist(err) {
				t.Fatalf("a vault went to the home folder: %v", err)
			}
			if tc.custom {
				if _, err := os.Lstat(folder); !os.IsNotExist(err) {
					t.Fatalf("the missing folder was made again: %v", err)
				}
			}

			h.tap("Change")
			h.pickFolder("Writable")
			h.tap("Use this file")
			if h.shows(tc.message) {
				t.Error("the reason stays after another folder is confirmed")
			}
			h.tap("Create vault")
			h.waitShows("No items yet")
			made := filepath.Join(h.home, "Writable", "Passwords.sandi")
			if _, err := os.Stat(made); err != nil || h.lastVault() != filestore.FileURI(made) {
				t.Fatalf("the retry: %v, remembered %q", err, h.lastVault())
			}
			for _, kept := range []string{folder, filepath.Join(folder, "Passwords.sandi")} {
				if info, err := os.Stat(kept); err == nil && info.Mode().IsRegular() && tc.store == nil && string(readFile(t, kept)) != "original" {
					t.Fatal("the file that was there changed")
				}
			}
		})
	}
}

// Story 2 #5: with no known home folder, the user chooses one, and nothing is written to the working folder.
func TestMacCreate_UnknownHome(t *testing.T) {
	h := start(t)
	base := h.home
	t.Setenv("HOME", "")
	h.tap("Create new vault")
	if !h.hasText("Choose a folder") {
		t.Fatal("the form suggests a folder without a home")
	}
	h.fillMaster()
	h.tap("Create vault")
	h.waitShows("Choose where to save the vault")
	h.tap("Change")
	if !h.button("Use this file").Disabled() || len(h.buttons("Use default folder")) != 0 || h.rawEntries()[0].Text != "Passwords" {
		t.Fatal("the dialog can be confirmed without a folder, or offers a default")
	}
	// Fyne opens its picker in the folder it saw last when Sandi has none to offer.
	h.fa.Preferences().SetString("fyne:fileDialogLastFolder", filestore.FileURI(base))
	h.pickFolder("")
	h.tap("Use this file")
	h.tap("Create vault")
	h.waitShows("No items yet")
	if _, err := os.Stat(filepath.Join(base, "Passwords.sandi")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat("Passwords.sandi"); !os.IsNotExist(err) {
		t.Fatalf("a vault in the working folder: %v", err)
	}
}
