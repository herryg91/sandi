//go:build !darwin || ios

package ui

import (
	"fyne.io/fyne/v2"

	"github.com/herryg91/sandi/internal/domain/vault"
)

// newVaultParent is the folder suggested for a new vault; nil when the user has to choose one.
func newVaultParent() fyne.URI {
	return startFolder()
}

// changeNewVault asks for the folder and the name of a new vault in the dialog that copies use too.
func (a *App) changeNewVault(parent fyne.URI, name string, use func(fyne.URI, string, vault.Location)) {
	folder, _ := parent.(fyne.ListableURI)
	a.VaultFile("Vault file", "Use this file", folder, name, func(_ *Button, picked fyne.ListableURI, n string, loc vault.Location) {
		use(picked, n, loc)
		a.closeDialog()
	}, func() {})
}
