//go:build !android && (!darwin || ios)

package ui

import "github.com/herryg91/sandi/internal/domain/vault"

// pickVault asks for a vault file in Fyne's own picker.
func (a *App) pickVault(open func(vault.Location)) { a.browseVault(a.pickerStart(), open) }
