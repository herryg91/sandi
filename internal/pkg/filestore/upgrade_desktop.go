//go:build !android

package filestore

import (
	"os"

	"github.com/herryg91/sandi/internal/pkg/apperror"
)

// CheckSafe refuses anything but a regular file or a free name: only those are replaced by one rename.
func (Desktop) CheckSafe(loc string) error {
	p, err := path(loc)
	if err != nil {
		return err
	}
	if info, err := os.Stat(p); err == nil && !info.Mode().IsRegular() {
		return apperror.New(apperror.VaultUnsafeStorage, "")
	}
	return nil
}
