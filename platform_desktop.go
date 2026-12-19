//go:build !android

package main

import (
	"fyne.io/fyne/v2"

	"github.com/herryg91/sandi/internal/pkg/clipboard"
	"github.com/herryg91/sandi/internal/pkg/filestore"
)

// newStore and newClipboard are the two pieces main.go wires differently on Android.
func newStore() filestore.Store { return filestore.Desktop{} }

func newClipboard(fa fyne.App) clipboard.Clipboard { return clipboard.NewDesktop(fa.Clipboard()) }

func cleanupBackupShares() {}
