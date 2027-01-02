//go:build !ios

package filestore

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/herryg91/sandi/internal/pkg/apperror"
)

func TestInitialDestinations(t *testing.T) {
	for _, tc := range []struct {
		name, parent string
		setup        string
		code         apperror.Code
	}{
		{"default", ".sandi", "", ""},
		{"existing", ".sandi", "directory", ""},
		{"explicit", "Documents", "directory", ""},
		{"missing custom", "Documents", "", apperror.VaultFolderUnavailable},
		{"missing ancestor", "child/.sandi", "", apperror.VaultFolderUnavailable},
		{"unrelated child", "Documents/.sandi", "parent", apperror.VaultFolderUnavailable},
		{"blocked", ".sandi", "file", apperror.VaultFolderUnavailable},
		{"symlink", ".sandi", "link", apperror.VaultFolderUnavailable},
		{"dangling", ".sandi", "dangling", apperror.VaultFolderUnavailable},
		{"read-only", ".sandi", "read-only", apperror.VaultNoWritePermission},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base := t.TempDir()
			t.Setenv("HOME", base)
			dir := filepath.Join(base, tc.parent)
			switch tc.setup {
			case "parent":
				if err := os.Mkdir(filepath.Dir(dir), 0o750); err != nil {
					t.Fatal(err)
				}
			case "directory", "read-only":
				if err := os.Mkdir(dir, 0o750); err != nil {
					t.Fatal(err)
				}
				if tc.setup == "read-only" {
					if err := os.Chmod(dir, 0o500); err != nil {
						t.Fatal(err)
					}
					t.Cleanup(func() { _ = os.Chmod(dir, 0o750) })
				}
			case "file":
				if err := os.WriteFile(dir, []byte("original"), 0o600); err != nil {
					t.Fatal(err)
				}
			case "link", "dangling":
				target := base
				if tc.setup == "dangling" {
					target = filepath.Join(base, "absent")
				}
				if err := os.Symlink(target, dir); err != nil {
					t.Fatal(err)
				}
			}
			name := filepath.Join(dir, "Work #1 %20.sandi")
			payload := []byte("sealed fixture")
			err := (Desktop{}).WriteInitial(FileURI(name), payload, ".sandi")
			if tc.code != "" {
				if !apperror.Is(err, tc.code) {
					t.Fatalf("want %s, got %v", tc.code, err)
				}
				if tc.setup == "" || tc.setup == "parent" {
					if _, err := os.Lstat(dir); !os.IsNotExist(err) {
						t.Fatalf("a refused folder was created: %v", err)
					}
					if _, err := os.Lstat(filepath.Join(base, ".sandi")); !os.IsNotExist(err) {
						t.Fatalf("the default folder was created for another one: %v", err)
					}
				}
				if tc.setup == "file" {
					if data, err := os.ReadFile(dir); err != nil || string(data) != "original" {
						t.Fatalf("blocked path changed: %v", err)
					}
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got, err := os.ReadFile(name); err != nil || !bytes.Equal(got, payload) {
				t.Fatalf("readback: %v", err)
			}
			info, err := os.Stat(dir)
			want := os.FileMode(0o700)
			if tc.setup == "directory" {
				want = 0o750
			}
			if err != nil || info.Mode().Perm() != want {
				t.Fatalf("directory mode: %v %v", info, err)
			}
			info, err = os.Stat(name)
			if err != nil || info.Mode().Perm() != 0o600 {
				t.Fatalf("file mode: %v %v", info, err)
			}
		})
	}
}

func TestInitialRejectsInvalidLocation(t *testing.T) {
	base := t.TempDir()
	t.Setenv("HOME", base)
	for _, loc := range []string{"", "relative.sandi", "file://remote/tmp/a.sandi", "file:relative", "file:///tmp/../bad", "file:///tmp/%2e%2e/file", "file:///tmp/leaf%2fname", "file:///tmp/%GG", "file:///tmp/%00", "file:///tmp/"} {
		if err := (Desktop{}).WriteInitial(loc, []byte("fixture"), ".sandi"); !apperror.Is(err, apperror.VaultFolderUnavailable) {
			t.Errorf("%s: %v", loc, err)
		}
	}
}

// The home folder itself is never made, and a link in place of the vault is a taken name.
func TestInitialMissingHomeAndOccupiedName(t *testing.T) {
	base := t.TempDir()
	missing := filepath.Join(base, "gone")
	t.Setenv("HOME", missing)
	err := (Desktop{}).WriteInitial(FileURI(filepath.Join(missing, ".sandi", "vault.sandi")), []byte("sealed"), ".sandi")
	if _, statErr := os.Lstat(missing); !apperror.Is(err, apperror.VaultFolderUnavailable) || !os.IsNotExist(statErr) {
		t.Fatalf("missing home: %v, %v", err, statErr)
	}
	t.Setenv("HOME", base)
	target := filepath.Join(base, "vault.sandi")
	if err := os.Symlink(filepath.Join(base, "absent"), target); err != nil {
		t.Fatal(err)
	}
	if err := (Desktop{}).WriteInitial(FileURI(target), []byte("sealed"), ".sandi"); !apperror.Is(err, apperror.VaultExists) {
		t.Fatalf("dangling link at the name: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(base, "absent")); !os.IsNotExist(err) {
		t.Fatalf("the link was followed: %v", err)
	}
}
