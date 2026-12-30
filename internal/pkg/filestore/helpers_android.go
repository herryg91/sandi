//go:build android

package filestore

import (
	"errors"

	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/saf"
)

// safErr maps a refused permission to the error the user can act on; the journal turns any other
// error into a failed save or an unreadable vault.
func safErr(err error) error {
	if errors.Is(err, saf.ErrPermission) {
		return apperror.New(apperror.VaultNoWritePermission, "")
	}
	return err
}

// removeDocument deletes a document in a picked folder and checks that it is gone.
func removeDocument(folder, loc string) error {
	if err := saf.Delete(loc); err != nil {
		return err
	}
	docs, err := saf.List(folder)
	if err != nil {
		return err
	}
	for _, d := range docs {
		if saf.SameDocument(d.Loc, loc) {
			return errLost
		}
	}
	return nil
}
