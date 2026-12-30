//go:build android

package ui

import (
	"errors"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/androidx"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/saf"
)

// placeHint is the welcome screen's line about where the vault lives (FR-002a).
const placeHint = "Your vault is one encrypted file on this phone. To use it on another device, copy the file there yourself."

// startFolder: on Android the user always picks the folder; there is no default.
func startFolder() fyne.ListableURI { return nil }

// pickerStart: the system picker remembers its own place on Android.
func (a *App) pickerStart() fyne.ListableURI { return nil }

// takeFolder keeps read and write access to the folder the user picked, across restarts, and
// refuses a folder that is not on the device (FR-002a). Fyne's picker returns an error for some
// providers' folders (Dropbox), so an error from the picker is refused the same way.
func takeFolder(u fyne.ListableURI, err error) error {
	if err == nil && u != nil {
		err = saf.Grant(u.String())
	}
	switch {
	case err == nil:
		return nil
	case errors.Is(err, saf.ErrPermission):
		return apperror.New(apperror.VaultNoWritePermission, "")
	}
	return apperror.New(apperror.VaultFolderNotLocal, "")
}

// childLocation is the location of the file name in folder.
func childLocation(folder fyne.ListableURI, name string) (vault.Location, error) {
	loc, err := saf.Child(folder.String(), name)
	if errors.Is(err, saf.ErrNotLocal) {
		return "", apperror.New(apperror.VaultFolderNotLocal, "")
	}
	return vault.Location(loc), err
}

// pickVault asks for the folder that holds the vault, not the file: saving needs the folder, for
// the .tmp and the .bak next to the vault (research R8). One .sandi file there opens at once;
// several are offered as a list.
func (a *App) pickVault(open func(vault.Location)) {
	// The picker answers off the UI thread: the folder is read there, the screen is changed in fyne.Do.
	dialog.ShowFolderOpen(func(u fyne.ListableURI, err error) {
		if err == nil && u == nil {
			return
		}
		var found []vault.Location
		err = takeFolder(u, err)
		if err == nil {
			var docs []saf.Doc
			if docs, err = saf.List(u.String()); err != nil {
				err = apperror.New(apperror.VaultUnreadable, "")
			}
			for _, d := range docs {
				if strings.HasSuffix(strings.ToLower(d.Name), ".sandi") {
					if loc, err := saf.Child(u.String(), d.Name); err == nil {
						found = append(found, vault.Location(loc))
					}
				}
			}
		}
		fyne.Do(func() {
			if err != nil {
				a.notify("Could not open the vault", message(err))
				return
			}
			switch len(found) {
			case 0:
				a.notify("No vault in this folder", "Choose the folder that holds your .sandi file.")
				return
			case 1:
				open(found[0])
				return
			}
			items := []fyne.CanvasObject{NewText(TextDialogTitle, "Choose a vault")}
			var m *Modal
			for _, loc := range found {
				items = append(items, NewButton(saf.Name(string(loc)), ButtonDefault, func() {
					m.Close()
					open(loc)
				}))
			}
			items = append(items, container.New(inset{top: space1}, NewButton("Cancel", ButtonText, func() { m.Close() })))
			m = NewModal(a.Win, items...)
			a.dialog = m
			m.Open()
		})
	}, a.Win)
}

// secureWindow blocks screenshots, screen recording and the recent-apps preview (FR-027).
func secureWindow() { _ = androidx.SecureWindow() }

// keyboardFor sets the keyboard up for e and takes its edits exactly as typed (spec 003 research R4).
func keyboardFor(e *Entry) {
	mode := androidx.InputPlain
	switch {
	case e.guarded && e.MultiLine:
		mode = androidx.InputSecretLines
	case e.guarded:
		mode = androidx.InputSecret
	}
	_ = androidx.SetInput(mode, func(deletes int, text []byte) {
		fyne.Do(func() {
			// Fyne does not tell a field on a screen that was left that it lost the focus, so ask the window.
			if c := fyne.CurrentApp().Driver().CanvasForObject(e); c != nil && c.Focused() == e {
				e.Edit(deletes, text)
			}
			clear(text)
		})
	})
}

// forgetKeyboard empties the hidden Android field that the keyboard typed into.
func forgetKeyboard() { _ = androidx.SetInput(androidx.InputWipe, nil) }

// exactClipboard reads the clipboard without Fyne, which breaks every character above U+FFFF.
func exactClipboard(fyne.Clipboard) fyne.Clipboard { return androidClipboard{} }

type androidClipboard struct{}

func (androidClipboard) Content() string { return androidx.ClipboardText() }

func (androidClipboard) SetContent(string) {}
