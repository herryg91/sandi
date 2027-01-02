//go:build !ios

package filestore

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/unix"

	"github.com/herryg91/sandi/internal/pkg/apperror"
)

func TestInitialPublicationFailures(t *testing.T) {
	failure := errors.New("test-only failure")
	for _, tc := range []struct {
		name string
		code apperror.Code
		edit func(initialOperations, string) initialOperations
	}{
		{"short write", apperror.VaultCreateFailed, func(ops initialOperations, _ string) initialOperations {
			ops.write = func(f *os.File, b []byte) (int, error) { return f.Write(b[:1]) }
			return ops
		}},
		{"stage sync", apperror.VaultCreateFailed, func(ops initialOperations, _ string) initialOperations {
			ops.sync = func(*os.File) error { return failure }
			return ops
		}},
		{"stage close", apperror.VaultCreateFailed, func(ops initialOperations, _ string) initialOperations {
			ops.close = func(f *os.File) error { return errors.Join(f.Close(), failure) }
			return ops
		}},
		{"unsupported", apperror.VaultCreateUnsupported, func(ops initialOperations, _ string) initialOperations {
			ops.move = func(*os.File, string, string) error { return errNoExclusiveMove }
			return ops
		}},
		{"late file", apperror.VaultExists, func(ops initialOperations, dir string) initialOperations {
			ops.move = func(d *os.File, from, to string) error {
				if err := os.WriteFile(filepath.Join(dir, to), []byte("winner"), 0o600); err != nil {
					return err
				}
				return publishBackup(d, from, to)
			}
			return ops
		}},
		{"late link", apperror.VaultExists, func(ops initialOperations, dir string) initialOperations {
			ops.move = func(d *os.File, from, to string) error {
				if err := os.Symlink("sibling", filepath.Join(dir, to)); err != nil {
					return err
				}
				return publishBackup(d, from, to)
			}
			return ops
		}},
		{"parent changed", apperror.VaultFolderUnavailable, func(ops initialOperations, dir string) initialOperations {
			ops.close = func(f *os.File) error {
				if err := f.Close(); err != nil {
					return err
				}
				if err := os.Rename(dir, dir+"-old"); err != nil {
					return err
				}
				return os.Mkdir(dir, 0o700)
			}
			return ops
		}},
		{"stage changed", apperror.VaultFolderUnavailable, func(ops initialOperations, _ string) initialOperations {
			ops.close = func(f *os.File) error {
				if err := f.Close(); err != nil {
					return err
				}
				if err := os.Rename(f.Name(), f.Name()+"-original"); err != nil {
					return err
				}
				return os.WriteFile(f.Name(), []byte("unowned"), 0o600)
			}
			return ops
		}},
		{"folder sync", apperror.VaultCreateUnconfirmed, func(ops initialOperations, _ string) initialOperations {
			ops.sync = func(f *os.File) error {
				if info, err := f.Stat(); err != nil || info.IsDir() {
					return errors.Join(err, failure)
				}
				return f.Sync()
			}
			return ops
		}},
		{"replaced after the move", apperror.VaultCreateUnconfirmed, func(ops initialOperations, dir string) initialOperations {
			ops.move = func(d *os.File, from, to string) error {
				if err := publishBackup(d, from, to); err != nil {
					return err
				}
				if err := os.Remove(filepath.Join(dir, to)); err != nil {
					return err
				}
				return os.WriteFile(filepath.Join(dir, to), []byte("winner"), 0o600)
			}
			return ops
		}},
		{"replaced while read", apperror.VaultCreateUnconfirmed, func(ops initialOperations, dir string) initialOperations {
			ops.read = func(f *os.File, _ int64) ([]byte, error) {
				name := filepath.Join(dir, "vault.sandi")
				return []byte("sealed"), errors.Join(os.Remove(name), os.WriteFile(name, []byte("winner"), 0o600))
			}
			return ops
		}},
		{"parent changed while read", apperror.VaultCreateUnconfirmed, func(ops initialOperations, dir string) initialOperations {
			ops.read = func(*os.File, int64) ([]byte, error) {
				return []byte("sealed"), errors.Join(os.Rename(dir, dir+"-old"), os.Mkdir(dir, 0o700))
			}
			return ops
		}},
		{"other bytes", apperror.VaultCreateUnconfirmed, func(ops initialOperations, _ string) initialOperations {
			ops.read = func(*os.File, int64) ([]byte, error) { return []byte("sealed+"), nil }
			return ops
		}},
		{"no permission to write", apperror.VaultNoWritePermission, func(ops initialOperations, _ string) initialOperations {
			ops.write = func(*os.File, []byte) (int, error) { return 0, unix.EROFS }
			return ops
		}},
		{"readback", apperror.VaultCreateUnconfirmed, func(ops initialOperations, _ string) initialOperations {
			ops.read = func(*os.File, int64) ([]byte, error) { return nil, failure }
			return ops
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "folder")
			if err := os.Mkdir(dir, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "sibling"), []byte("keep"), 0o600); err != nil {
				t.Fatal(err)
			}
			target := filepath.Join(dir, "vault.sandi")
			err := writeInitial(FileURI(target), []byte("sealed"), ".sandi", tc.edit(realInitialOperations(), dir))
			if !apperror.Is(err, tc.code) {
				t.Fatalf("want %s, got %v", tc.code, err)
			}
			expected := map[string]string{
				"late file": "winner", "late link": "keep", "readback": "sealed",
				"folder sync": "sealed", "replaced after the move": "winner", "replaced while read": "winner", "other bytes": "sealed",
			}[tc.name]
			got, err := os.ReadFile(target)
			if expected == "" && !os.IsNotExist(err) || expected != "" && (err != nil || string(got) != expected) {
				t.Fatalf("final: %q %v", got, err)
			}
			if strings.HasPrefix(tc.name, "parent changed") {
				dir += "-old"
			}
			got, err = os.ReadFile(filepath.Join(dir, "sibling"))
			if err != nil || string(got) != "keep" {
				t.Fatalf("sibling: %q %v", got, err)
			}
			stages, _ := filepath.Glob(filepath.Join(dir, ".sandi-create-*"))
			if tc.name == "stage changed" {
				if len(stages) != 2 {
					t.Fatalf("unowned staging entries changed: %v", stages)
				}
			} else if len(stages) != 0 {
				t.Fatalf("staging entries remain: %v", stages)
			}
		})
	}
}

func TestInitialCompetingCreators(t *testing.T) {
	base := t.TempDir()
	t.Setenv("HOME", base)
	loc := FileURI(filepath.Join(base, ".sandi", "vault.sandi"))
	type result struct {
		data byte
		err  error
	}
	results := make(chan result, 12)
	for i := range 12 {
		go func() { results <- result{byte(i), (Desktop{}).WriteInitial(loc, []byte{byte(i)}, ".sandi")} }()
	}
	wins := 0
	for range 12 {
		r := <-results
		if r.err == nil {
			wins++
			data, err := (Desktop{}).Read(loc, 1)
			if err != nil || len(data) != 1 || data[0] != r.data {
				t.Fatalf("winner changed: %v %v", data, err)
			}
		} else if !apperror.Is(r.err, apperror.VaultExists) {
			t.Fatal(r.err)
		}
	}
	if wins != 1 {
		t.Fatalf("%d winners", wins)
	}
}
