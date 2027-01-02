//go:build !ios

package ui

import (
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
)

// vaultSuffix ends the name of every new Mac vault.
const vaultSuffix = ".sandi"

// vaultStem is the part of a typed or pasted file name before the suffix, and whether a vault may have it.
func vaultStem(text string) (string, bool) {
	stem := strings.TrimSpace(text)
	for len(stem) >= len(vaultSuffix) && strings.EqualFold(stem[len(stem)-len(vaultSuffix):], vaultSuffix) {
		stem = strings.TrimSpace(stem[:len(stem)-len(vaultSuffix)])
	}
	return stem, stem != "" && stem != "." && stem != ".." && !strings.ContainsAny(stem, "/\x00")
}

// changeNewVault edits a draft of the folder and the name of a new vault; use gets both once they are confirmed.
func (a *App) changeNewVault(parent fyne.URI, name string, use func(fyne.URI, string, vault.Location)) {
	suggested := newVaultParent()
	at, bad := NewText(TextPath, "No folder chosen").Wrap(), NewText(TextError, "").Wrap()
	file := NewEntry("Passwords")
	file.SetText(strings.TrimSuffix(name, vaultSuffix))
	ok := NewButton("Use this file", ButtonKey, nil)
	reset := NewButton("Use default folder", ButtonText, nil)
	var m *Modal
	file.OnChanged = func(string) {
		stem, valid := vaultStem(file.Text)
		bad.SetText("")
		if stem != "" && !valid {
			bad.SetText("This name can’t be used. Choose another name.")
		}
		ok.Disable()
		if valid && parent != nil {
			ok.Enable()
		}
		reset.Hide()
		if parent != nil {
			at.SetText(shortPath(location(parent)))
			if suggested != nil && filepath.Clean(parent.Path()) != suggested.Path() {
				reset.Show()
			}
		}
	}
	file.OnChanged(file.Text)
	file.onPaste = func() {
		if stem, _ := vaultStem(file.Text); stem != file.Text {
			file.SetText(stem)
			file.CursorColumn = len([]rune(stem))
			file.Refresh()
		}
	}
	choose := NewButton("Choose folder", ButtonText, func() {
		d := dialog.NewFolderOpen(func(u fyne.ListableURI, err error) {
			if a.dialog != m || err == nil && u == nil {
				return
			}
			if err != nil {
				bad.SetText(apperror.Messages[apperror.VaultFolderUnavailable])
				return
			}
			parent, a.lastFolder = u, u
			file.OnChanged(file.Text)
		}, a.Win)
		if start := a.pickerStart(); start != nil {
			d.SetLocation(start)
		}
		d.Resize(fyne.NewSize(760, 520))
		a.closePicker = d.Hide
		d.Show()
	})
	reset.OnTapped = func() {
		parent = suggested
		file.OnChanged(file.Text)
	}
	ok.OnTapped = func() {
		stem, valid := vaultStem(file.Text)
		if !valid || parent == nil {
			return
		}
		leaf := stem + vaultSuffix
		u, err := storage.Child(parent, leaf)
		if err != nil {
			bad.SetText(apperror.Messages[apperror.VaultFolderUnavailable])
			return
		}
		a.closeDialog()
		use(parent, leaf, location(u))
	}
	file.OnSubmitted = func(string) { ok.Tapped(nil) }
	input := NewInput(file, nil, nil)
	input.label = "File name"
	m = NewModal(a.Win,
		NewText(TextDialogTitle, "Vault file"),
		NewField("Folder", NewWell(at, choose), container.New(row{}, reset)),
		NewField("File name", container.New(row{gap: space2, grow: input}, input, NewText(TextMuted, vaultSuffix))),
		bad,
		dialogBar(ok, NewButton("Cancel", ButtonDefault, a.closeDialog)),
	)
	a.open(m)
	a.Win.Canvas().Focus(file)
	file.TypedShortcut(&fyne.ShortcutSelectAll{})
}
