//go:build !android

package filestore_test

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"

	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/filestore"
)

func TestDesktop_WriteNewThenAtomic(t *testing.T) {
	dir := t.TempDir()
	s := filestore.Desktop{}
	loc := filestore.FileURI(filepath.Join(dir, "pwd.sandi"))

	if err := s.WriteNew(loc, []byte("v1")); err != nil {
		t.Fatal(err)
	}
	if err := s.WriteNew(loc, []byte("again")); !apperror.Is(err, apperror.VaultExists) {
		t.Errorf("WriteNew over an existing file: %v", err)
	}
	if err := s.WriteAtomic(loc, []byte("v2"), []byte("v1")); err != nil {
		t.Fatal(err)
	}
	got, err := s.Read(loc, 1<<10)
	if err != nil || !bytes.Equal(got, []byte("v2")) {
		t.Errorf("Read: %q %v", got, err)
	}
	bak, err := os.ReadFile(filepath.Join(dir, "pwd.sandi.bak"))
	if err != nil || !bytes.Equal(bak, []byte("v1")) {
		t.Errorf(".bak: %q %v", bak, err)
	}
	names, _ := filepath.Glob(filepath.Join(dir, "*"))
	hidden, _ := filepath.Glob(filepath.Join(dir, ".*"))
	if len(names) != 2 || len(hidden) != 0 {
		t.Errorf("folder holds %v %v, want only the vault and its .bak", names, hidden)
	}
	if ok, err := s.Exists(loc); !ok || err != nil {
		t.Errorf("Exists: %v %v", ok, err)
	}
	if n := s.Name(loc); n != "pwd.sandi" {
		t.Errorf("Name: %q", n)
	}
	if sib := s.Sibling(loc, "other.sandi"); sib != filestore.FileURI(filepath.Join(dir, "other.sandi")) {
		t.Errorf("Sibling: %q", sib)
	}
}

func TestDesktop_Errors(t *testing.T) {
	dir := t.TempDir()
	s := filestore.Desktop{}
	missing := filestore.FileURI(filepath.Join(dir, "missing.sandi"))
	if _, err := s.Read(missing, 1<<10); !apperror.Is(err, apperror.VaultNotFound) {
		t.Errorf("missing file: %v", err)
	}
	if ok, err := s.Exists(missing); ok || err != nil {
		t.Errorf("Exists(missing): %v %v", ok, err)
	}
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip("read-only folders are not enforced here")
	}
	ro := filepath.Join(dir, "ro")
	if err := os.Mkdir(ro, 0o755); err != nil {
		t.Fatal(err)
	}
	loc := filestore.FileURI(filepath.Join(ro, "pwd.sandi"))
	if err := s.WriteNew(loc, []byte("v1")); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(ro, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(ro, 0o755) })
	if err := s.WriteAtomic(loc, []byte("v2"), []byte("v1")); !apperror.Is(err, apperror.VaultNoWritePermission) {
		t.Errorf("read-only folder: %v", err)
	}
	if got, _ := s.Read(loc, 1<<10); !bytes.Equal(got, []byte("v1")) {
		t.Errorf("the vault changed after a failed save: %q", got)
	}
}

// An oversized file is read one byte past the limit, so the caller refuses it without loading it whole.
func TestDesktop_ReadIsBounded(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "big.sandi")
	if err := os.WriteFile(path, make([]byte, 5000), 0o600); err != nil {
		t.Fatal(err)
	}
	for limit, want := range map[int]int{4999: 5000, 5000: 5000, 100: 101} {
		if got, err := (filestore.Desktop{}).Read(filestore.FileURI(path), limit); err != nil || len(got) != want {
			t.Errorf("limit %d: %d bytes, %v, want %d", limit, len(got), err, want)
		}
	}
}

// Of many creators of one name exactly one wins, and the file holds that one's bytes.
func TestDesktop_CompetingCreators(t *testing.T) {
	loc := filestore.FileURI(filepath.Join(t.TempDir(), "pwd.sandi"))
	errs := make([]error, 8)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() { errs[i] = filestore.Desktop{}.WriteNew(loc, bytes.Repeat([]byte{byte('a' + i)}, 4096)) })
	}
	wg.Wait()
	winner := -1
	for i, err := range errs {
		switch {
		case err == nil && winner < 0:
			winner = i
		case !apperror.Is(err, apperror.VaultExists):
			t.Errorf("creator %d: %v", i, err)
		}
	}
	got, err := filestore.Desktop{}.Read(loc, 1<<20)
	if winner < 0 || err != nil || !bytes.Equal(got, bytes.Repeat([]byte{byte('a' + winner)}, 4096)) {
		t.Errorf("winner %d, %d bytes, %v", winner, len(got), err)
	}
}

// A link that already has the name counts as taken: neither it nor its target changes.
func TestDesktop_WriteNewDoesNotFollowLinks(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	if err := os.WriteFile(target, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, to := range map[string]string{"live.sandi": target, "dangling.sandi": filepath.Join(dir, "none")} {
		link := filepath.Join(dir, name)
		if err := os.Symlink(to, link); err != nil {
			t.Skip("links are not available here")
		}
		if err := (filestore.Desktop{}).WriteNew(filestore.FileURI(link), []byte("new")); !apperror.Is(err, apperror.VaultExists) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if got, _ := os.ReadFile(target); string(got) != "keep" {
		t.Errorf("the target changed to %q", got)
	}
}
