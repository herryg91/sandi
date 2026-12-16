//go:build !android

package filestore_test

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/herryg91/onepass/internal/pkg/apperror"
	"github.com/herryg91/onepass/internal/pkg/filestore"
)

func TestDesktop_WriteNewThenAtomic(t *testing.T) {
	dir := t.TempDir()
	s := filestore.Desktop{}
	loc := filestore.FileURI(filepath.Join(dir, "pwd.onepass"))

	if err := s.WriteNew(loc, []byte("v1")); err != nil {
		t.Fatal(err)
	}
	if err := s.WriteNew(loc, []byte("again")); !apperror.Is(err, apperror.VaultExists) {
		t.Errorf("WriteNew over an existing file: %v", err)
	}
	if err := s.WriteAtomic(loc, []byte("v2"), []byte("v1")); err != nil {
		t.Fatal(err)
	}
	got, err := s.Read(loc)
	if err != nil || !bytes.Equal(got, []byte("v2")) {
		t.Errorf("Read: %q %v", got, err)
	}
	bak, err := os.ReadFile(filepath.Join(dir, "pwd.onepass.bak"))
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
	if n := s.Name(loc); n != "pwd.onepass" {
		t.Errorf("Name: %q", n)
	}
	if sib := s.Sibling(loc, "other.onepass"); sib != filestore.FileURI(filepath.Join(dir, "other.onepass")) {
		t.Errorf("Sibling: %q", sib)
	}
}

func TestDesktop_Errors(t *testing.T) {
	dir := t.TempDir()
	s := filestore.Desktop{}
	missing := filestore.FileURI(filepath.Join(dir, "missing.onepass"))
	if _, err := s.Read(missing); !apperror.Is(err, apperror.VaultNotFound) {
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
	loc := filestore.FileURI(filepath.Join(ro, "pwd.onepass"))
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
	if got, _ := s.Read(loc); !bytes.Equal(got, []byte("v1")) {
		t.Errorf("the vault changed after a failed save: %q", got)
	}
}
