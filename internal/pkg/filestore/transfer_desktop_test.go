//go:build !android

package filestore

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"

	"github.com/herryg91/sandi/internal/pkg/apperror"
)

func always() bool { return true }

func TestFilesReadSource(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	write := func(name string, data []byte) string {
		t.Helper()
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, data, 0o600); err != nil {
			t.Fatal(err)
		}
		return FileURI(p)
	}
	data := bytes.Repeat([]byte{0, 1, 2, 255}, 65536)
	name, got, err := Files{}.ReadSource(ctx, write("id key 演", data), len(data))
	if err != nil || name != "id key 演" || !bytes.Equal(got, data) {
		t.Fatalf("%q, %d bytes, %v", name, len(got), err)
	}
	for name, tc := range map[string]struct {
		loc  string
		code apperror.Code
	}{
		"over the limit":   {write("big", append(data, 1)), apperror.EntrySecretTooLarge},
		"empty":            {write("empty", nil), apperror.EntrySecretRequired},
		"missing":          {FileURI(filepath.Join(dir, "missing")), apperror.EntryFileUnreadable},
		"folder":           {FileURI(dir), apperror.EntryFileUnreadable},
		"another computer": {"file://server/share/x", apperror.EntryFileUnreadable},
		"web address":      {"https://example.com/x", apperror.EntryFileUnreadable},
		"no location":      {"", apperror.EntryFileUnreadable},
	} {
		if _, got, err := (Files{}).ReadSource(ctx, tc.loc, len(data)); !apperror.Is(err, tc.code) || got != nil {
			t.Errorf("%s: %d bytes, %v", name, len(got), err)
		}
	}
	stopped, stop := context.WithCancel(ctx)
	stop()
	if _, got, err := (Files{}).ReadSource(stopped, write("x", []byte("x")), 8); !errors.Is(err, context.Canceled) || got != nil {
		t.Errorf("stopped: %q, %v", got, err)
	}
}

func TestFilesCreateOutput(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	vault := FileURI(filepath.Join(dir, "Pwd.sandi"))
	out, err := Files{}.CreateOutput(ctx, FileURI(dir), "id_rsa", vault)
	if err != nil {
		t.Fatal(err)
	}
	if err := Put(out, []byte("key"), always); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "id_rsa")
	got, err := os.ReadFile(p)
	if err != nil || string(got) != "key" {
		t.Fatalf("%q, %v", got, err)
	}
	if info, _ := os.Stat(p); runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("mode %v", info.Mode())
	}
	// Whatever is there already stays as it is: a file, a folder, a link, also a broken one.
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.Mkdir(filepath.Join(dir, "folder"), 0o700); err != nil {
		t.Fatal(err)
	}
	taken := []string{"id_rsa", "folder"}
	if err := os.Symlink(outside, filepath.Join(dir, "link")); err == nil {
		taken = append(taken, "link")
	}
	for _, name := range taken {
		if _, err := (Files{}).CreateOutput(ctx, FileURI(dir), name, vault); !apperror.Is(err, apperror.DownloadExists) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := os.Lstat(outside); err == nil {
		t.Error("a file was made through the link")
	}
	if got, _ := os.ReadFile(p); string(got) != "key" {
		t.Error("the file that was there changed")
	}
	for name, tc := range map[string]struct{ folder, name string }{
		"path":             {FileURI(dir), "../x"},
		"device":           {FileURI(dir), "NUL"},
		"vault":            {FileURI(dir), "Pwd.sandi"},
		"vault case":       {FileURI(dir), "PWD.SANDI"},
		"vault backup":     {FileURI(dir), "pwd.sandi.bak"},
		"missing folder":   {FileURI(filepath.Join(dir, "missing")), "x"},
		"file as folder":   {FileURI(p), "x"},
		"another computer": {"file://server/share", "x"},
		"no folder":        {"", "x"},
	} {
		if _, err := (Files{}).CreateOutput(ctx, tc.folder, tc.name, vault); !apperror.Is(err, apperror.DownloadTargetInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
	stopped, stop := context.WithCancel(ctx)
	stop()
	if _, err := (Files{}).CreateOutput(stopped, FileURI(dir), "late", vault); !errors.Is(err, context.Canceled) {
		t.Errorf("stopped: %v", err)
	}
	if names, _ := os.ReadDir(dir); len(names) != len(taken) {
		t.Errorf("the refusals left files: %v", names)
	}
}

// A name that only the file system reads as one of the vault's: é in one character, and as e with an accent.
func TestFilesCreateOutput_VaultNameSpelledOtherwise(t *testing.T) {
	dir := t.TempDir()
	vault := FileURI(filepath.Join(dir, "caf\u00e9.sandi"))
	out, err := Files{}.CreateOutput(context.Background(), FileURI(dir), "cafe\u0301.sandi.bak", vault)
	if err == nil {
		// This file system keeps the two apart.
		if _, serr := os.Lstat(filepath.Join(dir, "caf\u00e9.sandi.bak")); serr == nil {
			t.Error("the vault's backup name was used")
		}
		_ = out.Discard()
	} else if !apperror.Is(err, apperror.DownloadTargetInvalid) {
		t.Error(err)
	}
	if names, _ := os.ReadDir(dir); len(names) != 0 {
		t.Errorf("left %v", names)
	}
}

func TestFilesDiscard_RemovesOnlyItsOwnFile(t *testing.T) {
	ctx := context.Background()
	for name, tc := range map[string]struct {
		meanwhile func(p string) error
		uncertain bool
		left      string
	}{
		"untouched": {func(string) error { return nil }, false, ""},
		"replaced": {func(p string) error {
			if err := os.WriteFile(p+".new", []byte("other"), 0o600); err != nil {
				return err
			}
			return os.Rename(p+".new", p)
		}, true, "other"},
		"moved away": {func(p string) error { return os.Rename(p, p+".moved") }, true, ""},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			p := filepath.Join(dir, "key")
			out, err := Files{}.CreateOutput(ctx, FileURI(dir), "key", "")
			if err != nil {
				t.Fatal(err)
			}
			asked := 0
			err = Put(out, bytes.Repeat([]byte("x"), 3*chunk), func() bool {
				if asked++; asked == 3 {
					if err := tc.meanwhile(p); err != nil {
						// Windows does not replace an open file, so it is still the one to remove.
						if runtime.GOOS != "windows" {
							t.Error(err)
						}
						tc.uncertain, tc.left = false, ""
					}
				}
				return asked < 3
			})
			if tc.uncertain != apperror.Is(err, apperror.DownloadUncertain) || !tc.uncertain && !errors.Is(err, context.Canceled) {
				t.Errorf("got %v", err)
			}
			if got, _ := os.ReadFile(p); string(got) != tc.left {
				t.Errorf("%d bytes left, want %q", len(got), tc.left)
			}
		})
	}
}

// Of many that make the same name at once, one gets it and its content stays whole.
func TestFilesCreateOutput_Race(t *testing.T) {
	dir := t.TempDir()
	var wg sync.WaitGroup
	won := make(chan byte, 16)
	for i := range byte(16) {
		wg.Go(func() {
			out, err := Files{}.CreateOutput(context.Background(), FileURI(dir), "key", "")
			if apperror.Is(err, apperror.DownloadExists) {
				return
			}
			if err != nil {
				t.Error(err)
				return
			}
			if err := Put(out, bytes.Repeat([]byte{i}, 100000), always); err != nil {
				t.Error(err)
			}
			won <- i
		})
	}
	wg.Wait()
	if len(won) != 1 {
		t.Fatalf("%d of 16 made the file", len(won))
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "key")); !bytes.Equal(got, bytes.Repeat([]byte{<-won}, 100000)) {
		t.Error("the file is mixed")
	}
}
