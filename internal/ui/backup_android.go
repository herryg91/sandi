//go:build android

package ui

import (
	"fyne.io/fyne/v2/dialog"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/saf"
)

const (
	backupSaveLabel      = "Save to device"
	backupShareAvailable = true
	backupOpenHint       = "To use an earlier version, make a separate copy in a local folder. On Welcome, tap Open vault and select that folder."
	backupUploadHint     = "Find the encrypted copy in Downloads → Sandi. Upload it from the Drive app when you’re ready."
)

func (a *App) pickBackupFolder(name string, done func(vault.Location, error)) {
	d := dialog.NewConfirm("Save to device", name+"\n\nDownloads → Sandi", func(ok bool) {
		if !ok {
			done("", nil)
			return
		}
		folder := saf.Place{Authority: saf.LocalAuthority, Tree: "primary:Download/Sandi"}
		done(vault.Location(folder.String()), nil)
	}, a.Win)
	d.SetConfirmText("Save")
	d.SetDismissText("Cancel")
	a.closeBackupPicker = d.Hide
	d.Show()
}
