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

// placeHint is the welcome screen's line about where the vault lives.
const placeHint = "Choose a folder on this phone, an SD card or Google Drive. Drive handles syncing."

// startFolder: on Android the user always picks the folder; there is no default.
func startFolder() fyne.ListableURI { return nil }

// pickerStart: the system picker remembers its own place on Android.
func (a *App) pickerStart() fyne.ListableURI { return nil }

// takeFolder keeps access to the selected folder across restarts.
func takeFolder(u fyne.ListableURI, err error) error {
	if err != nil || u == nil {
		return apperror.New(apperror.VaultFolderUnavailable, "Choose a writable folder on this device or in Google Drive. If Drive can’t share a folder, use local storage and Share backup.")
	}
	err = saf.Grant(u.String())
	switch {
	case err == nil:
		return nil
	case errors.Is(err, saf.ErrNotLocal):
		return apperror.New(apperror.VaultFolderNotLocal, "")
	case errors.Is(err, saf.ErrPermission):
		return apperror.New(apperror.VaultNoWritePermission, "")
	}
	return apperror.New(apperror.VaultFolderUnavailable, "")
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
	// Drive can take time to list a folder. Release Android's activity callback
	// immediately and discard the result if the user has left the screen.
	screen := a.screen
	dialog.ShowFolderOpen(func(u fyne.ListableURI, err error) {
		if err == nil && u == nil {
			return
		}
		go func() {
			var found []vault.Location
			var unclear string // a name that more than one file has, which Drive allows
			err := takeFolder(u, err)
			if err == nil {
				var docs []saf.Doc
				if docs, err = saf.List(u.String()); err != nil {
					err = apperror.New(apperror.VaultUnreadable, "")
				}
				count := make(map[string]int)
				for _, d := range docs {
					if !d.Directory && strings.HasSuffix(strings.ToLower(d.Name), vaultSuffix) {
						count[d.Name]++
					}
				}
				for _, d := range docs {
					switch n := count[d.Name]; {
					case d.Directory || n == 0:
					case n > 1:
						unclear = d.Name
					default:
						if loc, err := saf.Child(u.String(), d.Name); err == nil {
							found = append(found, vault.Location(loc))
						}
					}
				}
			}
			fyne.Do(func() {
				if a.screen != screen {
					return
				}
				if err != nil {
					a.notify("Could not open the vault", message(err))
					return
				}
				note := "More than one file is called " + unclear + ". Give each a unique name in Google Drive before opening it."
				switch {
				case len(found) == 0 && unclear != "":
					a.notify("Could not open the vault", note)
					return
				case len(found) == 0:
					a.notify("No vault in this folder", "Choose the folder that holds your .sandi file.")
					return
				case len(found) == 1 && unclear == "":
					open(found[0])
					return
				}
				items := []fyne.CanvasObject{NewText(TextDialogTitle, "Choose a vault")}
				if unclear != "" {
					items = append(items, NewText(TextMuted, note).Wrap())
				}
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
		}()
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
