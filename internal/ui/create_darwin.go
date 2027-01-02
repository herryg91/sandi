//go:build !ios

package ui

import (
	"os"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/storage"

	"github.com/herryg91/sandi/internal/domain/vault"
)

// newVaultParent is the folder suggested for a new vault, which may not exist yet; nil without a home folder.
func newVaultParent() fyne.URI {
	homePath, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(homePath) {
		return nil
	}
	return storage.NewFileURI(filepath.Join(homePath, vault.DefaultHomeChild))
}
