//go:build !android

package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
)

const (
	backupSaveLabel      = "Save backup as…"
	backupShareAvailable = false
	backupOpenHint       = "To use an earlier version, make a separate working copy and open it from Welcome → Open vault."
	backupUploadHint     = "To use Google Drive, check your sync app or upload the file at drive.google.com with New → File upload."
)

func (a *App) pickBackupFolder(name string, done func(vault.Location, error)) {
	d := dialog.NewFolderOpen(func(u fyne.ListableURI, err error) {
		switch {
		case err != nil:
			done("", apperror.New(apperror.BackupSaveFailed, ""))
		case u == nil:
			done("", nil)
		default:
			a.lastFolder = u
			done(location(u), nil)
		}
	}, a.Win)
	d.SetTitleText("Save " + name)
	d.SetConfirmText("Save")
	if folder := a.pickerStart(); folder != nil {
		d.SetLocation(folder)
	}
	d.Resize(fyne.NewSize(760, 520))
	a.closeBackupPicker = d.Hide
	d.Show()
}
