//go:build android

package main

import (
	"fyne.io/fyne/v2"

	"github.com/herryg91/sandi/internal/pkg/clipboard"
	"github.com/herryg91/sandi/internal/pkg/cryptobox"
	"github.com/herryg91/sandi/internal/pkg/filestore"
)

// newStore saves through the Storage Access Framework journal (research R8). A .tmp counts as a
// whole vault for recovery when its header reads; the AEAD check on unlock covers the rest.
func newStore() filestore.Store {
	return filestore.Android{Whole: func(b []byte) bool {
		_, err := cryptobox.ReadHeader(b)
		return err == nil
	}}
}

func newFiles() filestore.Transfer { return filestore.AndroidFiles{} }

func newClipboard(fyne.App) clipboard.Clipboard { return clipboard.NewAndroid() }

func cleanupBackupShares() { filestore.CleanupShares() }
