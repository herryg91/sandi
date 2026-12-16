//go:build !android

package filestore

import (
	"errors"
	"io/fs"
	"net/url"
	"path/filepath"

	"github.com/herryg91/onepass/internal/pkg/apperror"
)

// path turns a file:// location back into a local path; it is the one helper the methods share.
func path(loc string) (string, error) {
	u, err := url.Parse(loc)
	if err != nil || u.Scheme != "file" {
		return "", apperror.New(apperror.VaultNotFound, "")
	}
	p := u.Path
	// A Windows path arrives as /C:/dir/file.
	if len(p) > 2 && p[0] == '/' && p[2] == ':' {
		p = p[1:]
	}
	return filepath.FromSlash(p), nil
}

// writeErr maps a failed write to the code the user sees.
func writeErr(err error) error {
	if errors.Is(err, fs.ErrPermission) {
		return apperror.New(apperror.VaultNoWritePermission, "")
	}
	return apperror.New(apperror.VaultSaveFailed, "")
}
