//go:build android

package ui

import (
	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/androidx"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/saf"
)

// uploadHint: shortcuts such as Recent and Downloads are other providers, which Sandi does not read from.
const uploadHint = " Choose it from internal storage or an SD card."

type filePicker struct{}

func (a *App) systemPicker() Picker { return filePicker{} }

func (filePicker) File(answer func(vault.Location, error)) func() {
	done, err := androidx.PickDocument(false, func(loc string) {
		if _, ok := saf.ParseDocument(loc); loc != "" && !ok {
			answer("", apperror.New(apperror.EntryFileUnreadable, "Choose a file from internal storage or an SD card"))
			return
		}
		answer(vault.Location(loc), nil)
	})
	if err != nil {
		answer("", apperror.New(apperror.EntryFileUnreadable, ""))
	}
	return done
}

func (filePicker) Folder(answer func(vault.Location, error)) func() {
	done, err := androidx.PickDocument(true, func(loc string) {
		if loc != "" && !saf.PickedFolder(loc) {
			answer("", apperror.New(apperror.DownloadTargetInvalid, "Choose a folder on internal storage or an SD card"))
			return
		}
		answer(vault.Location(loc), nil)
	})
	if err != nil {
		answer("", apperror.New(apperror.DownloadTargetInvalid, ""))
	}
	return done
}
