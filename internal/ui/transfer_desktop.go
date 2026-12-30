//go:build !android

package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
)

// uploadHint: any local file can be picked on desktop.
const uploadHint = ""

// filePicker is Fyne's own dialog. It opens in the home folder and remembers nothing: where secret files
// come from and go to is not mixed up with where vaults are.
type filePicker struct{ app *App }

func (a *App) systemPicker() Picker { return filePicker{a} }

func (p filePicker) File(answer func(vault.Location, error)) func() {
	d := dialog.NewFileOpen(func(r fyne.URIReadCloser, err error) {
		switch {
		case err != nil:
			answer("", apperror.New(apperror.EntryFileUnreadable, ""))
		case r == nil:
			answer("", nil)
		default:
			// Fyne opened the file already; the file store opens it again and checks it.
			u := r.URI()
			_ = r.Close()
			answer(location(u), nil)
		}
	}, p.app.Win)
	return p.show(d, "Upload")
}

func (p filePicker) Folder(answer func(vault.Location, error)) func() {
	d := dialog.NewFolderOpen(func(u fyne.ListableURI, err error) {
		switch {
		case err != nil:
			answer("", apperror.New(apperror.DownloadTargetInvalid, ""))
		case u == nil:
			answer("", nil)
		default:
			answer(location(u), nil)
		}
	}, p.app.Win)
	return p.show(d, "Choose")
}

func (p filePicker) show(d *dialog.FileDialog, confirm string) func() {
	d.SetConfirmText(confirm)
	if folder := startFolder(); folder != nil {
		d.SetLocation(folder)
	}
	d.Resize(fyne.NewSize(760, 520))
	d.Show()
	return d.Hide
}
