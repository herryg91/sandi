//go:build !android

package filestore

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/herryg91/sandi/internal/pkg/apperror"
)

// Desktop stores files through the os package.
type Desktop struct{}

// FileURI turns a local path into the file:// location the app stores.
func FileURI(path string) string {
	p := filepath.ToSlash(path)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return (&url.URL{Scheme: "file", Path: p}).String()
}

func (Desktop) Read(loc string, limit int) ([]byte, error) {
	p, err := path(loc)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(p)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, apperror.New(apperror.VaultNotFound, "")
	case err != nil:
		return nil, apperror.New(apperror.VaultUnreadable, "")
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, int64(limit)+1))
	if err != nil {
		return nil, apperror.New(apperror.VaultUnreadable, "")
	}
	return data, nil
}

// WriteAtomic follows research R8: temp file, fsync, .bak, rename over the vault, fsync the folder.
func (Desktop) WriteAtomic(loc string, data, backup []byte) error {
	p, err := path(loc)
	if err != nil {
		return err
	}
	dir, name := filepath.Split(p)
	var random [6]byte
	if _, err := rand.Read(random[:]); err != nil {
		return writeErr(err)
	}
	tmp := filepath.Join(dir, "."+name+".tmp-"+hex.EncodeToString(random[:]))
	bakTmp := tmp + ".bak"
	// Best effort: after a successful save both were renamed away and there is nothing to remove.
	defer func() {
		_ = os.Remove(tmp)
		_ = os.Remove(bakTmp)
	}()
	for _, w := range []struct {
		path string
		data []byte
	}{{tmp, data}, {bakTmp, backup}} {
		if w.data == nil {
			continue
		}
		f, err := os.OpenFile(w.path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			return writeErr(err)
		}
		_, werr := f.Write(w.data)
		serr := f.Sync()
		cerr := f.Close()
		if err := errors.Join(werr, serr, cerr); err != nil {
			return writeErr(err)
		}
	}
	if backup != nil {
		if err := os.Rename(bakTmp, p+".bak"); err != nil {
			return writeErr(err)
		}
	}
	if err := os.Rename(tmp, p); err != nil {
		return writeErr(err)
	}
	// Folders cannot be opened for sync on Windows; the rename is already durable there.
	if d, err := os.Open(dir); err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
	return nil
}

// WriteNew reserves the name with O_EXCL, fills it through the atomic path and reads it back.
func (s Desktop) WriteNew(loc string, data []byte) error {
	p, err := path(loc)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return apperror.New(apperror.VaultExists, "")
	}
	if err != nil {
		return writeErr(err)
	}
	_ = f.Close()
	if err := s.WriteAtomic(loc, data, nil); err != nil {
		_ = os.Remove(p)
		return err
	}
	if got, err := s.Read(loc, len(data)); err != nil || !bytes.Equal(got, data) {
		_ = os.Remove(p)
		return apperror.New(apperror.VaultSaveFailed, "")
	}
	return nil
}

func (Desktop) Exists(loc string) (bool, error) {
	p, err := path(loc)
	if err != nil {
		return false, err
	}
	_, err = os.Stat(p)
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, fs.ErrNotExist):
		return false, nil
	}
	return false, apperror.New(apperror.VaultUnreadable, "")
}

func (Desktop) Sibling(loc, name string) string {
	p, err := path(loc)
	if err != nil {
		return ""
	}
	return FileURI(filepath.Join(filepath.Dir(p), name))
}

func (Desktop) Name(loc string) string {
	p, err := path(loc)
	if err != nil {
		return ""
	}
	return filepath.Base(p)
}
