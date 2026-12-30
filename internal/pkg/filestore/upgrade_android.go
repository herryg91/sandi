//go:build android

package filestore

import (
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/saf"
)

// CheckSafe refuses a vault whose provider cannot rename it: the journal needs that (research R8).
func (Android) CheckSafe(loc string) error {
	docs, err := safFolder{saf.Parent(loc)}.List()
	if err != nil {
		return failed(err, apperror.VaultSaveFailed)
	}
	for _, d := range docs {
		if d.Name == saf.Name(loc) && !d.CanRename {
			return apperror.New(apperror.VaultUnsafeStorage, "")
		}
	}
	return nil
}
