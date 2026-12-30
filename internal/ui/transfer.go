package ui

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/usecase/transfer"
)

// Picker asks for one ordinary file, or for the folder of a new one; a vault is picked elsewhere. It
// answers at most once, on any thread, with an empty location when the user picks nothing. done takes the
// picker off the screen and gives up the access to what was picked.
type Picker interface {
	File(answer func(vault.Location, error)) (done func())
	Folder(answer func(vault.Location, error)) (done func())
}

// pick asks with ask and passes the answer on, unless the screen was left meanwhile. The access to what
// was picked is given up by done, which answer calls when it needs no more of it.
func (a *App) pick(ask func(func(vault.Location, error)) func(), answer func(loc vault.Location, err error, done func())) {
	screen := a.screen
	var done func()
	done = ask(func(loc vault.Location, err error) {
		fyne.Do(func() {
			// The vault may have been away too long: that is settled before the answer means anything.
			if a.mobile {
				if locked, err := a.cases.Access.Foreground(a.ctx); err == nil && locked && a.lock != nil {
					a.locked()
				}
			}
			if a.screen != screen {
				done()
				return
			}
			a.closePicker = nil
			answer(loc, err, done)
		})
	})
	a.closePicker = done
}

// fileSize is n as the app shows a file's size: KB of 1,024 bytes, with the exact count unless it is whole.
func fileSize(n int) string {
	if n > 0 && n%1024 == 0 {
		return fmt.Sprintf("%d KB", n/1024)
	}
	count := fmt.Sprintf("%d bytes", n)
	switch {
	case n == 1:
		count = "1 byte"
	case n >= 1000:
		count = fmt.Sprintf("%d,%03d bytes", n/1000, n%1000)
	}
	// Cut, not rounded: 262,143 bytes must not read as 256 KB.
	cents := n * 100 / 1024
	if cents == 0 {
		return "< 0.01 KB (" + count + ")"
	}
	kb := strings.TrimRight(strings.TrimRight(fmt.Sprintf("%d.%02d", cents/100, cents%100), "0"), ".")
	return kb + " KB (" + count + ")"
}

// Download takes a plaintext copy of a file out of the vault: warning and master password, folder, name,
// and only then the write (spec 003 contracts/ui.md "Confirmations"). Every step can stop it.
func (a *App) Download(id vault.EntryID) {
	master := NewPasswordEntry("")
	a.secrets = append(a.secrets, master)
	bad := NewText(TextError, "").Wrap()
	next := NewButton("Choose folder", ButtonKey, nil)
	next.OnTapped = func() {
		req, err := a.cases.Transfer.BeginDownload(a.ctx, id, []byte(master.Text))
		master.Wipe()
		if err != nil {
			bad.SetText(message(err))
			return
		}
		a.closeDialog()
		a.download = req.ID
		stop := func() {
			a.cases.Transfer.Cancel(req.ID)
			a.download = 0
		}
		a.pick(a.picker.Folder, func(folder vault.Location, err error, done func()) {
			if folder == "" || err != nil {
				stop()
				done()
				if err != nil {
					a.notify("Not downloaded", message(err))
				}
				return
			}
			name := NewEntry("File name")
			name.SetText(req.Name)
			write := NewButton("Download", ButtonKey, nil)
			cancel := NewButton("Cancel", ButtonDefault, func() {
				stop()
				done()
				a.closePicker = nil
				a.closeDialog()
			})
			// Leaving this screen stops the download, too.
			a.closePicker = done
			name.OnChanged = func(s string) {
				if s == "" {
					write.Disable()
					return
				}
				write.Enable()
			}
			name.OnChanged(name.Text)
			write.OnTapped = func() {
				write.Disable()
				cancel.Disable()
				write.SetText("Downloading…")
				// The access is needed until the file is whole, or gone again after a lock.
				a.closePicker = nil
				leaf, session, screen := name.Text, a.session, a.screen
				go func() {
					out, err := a.cases.Transfer.FinishDownload(a.ctx, req.ID, folder, leaf)
					fyne.Do(func() {
						done()
						if a.session == session && a.screen == screen {
							a.download = 0
							a.closeDialog()
						}
						switch {
						case out == transfer.DownloadUncertain:
							a.uncertain = true
							a.remind()
						case a.session != session:
						case err != nil:
							a.notify("Not downloaded", message(err))
						case out == transfer.DownloadCompleted:
							a.notify("File downloaded", "The copy is in the folder you chose. It is not encrypted: delete it when you no longer need it.")
						}
					})
				}()
			}
			hint := "If a sync app watches this folder, it uploads the readable copy too."
			if req.Name == "" {
				hint = "The stored name cannot be used for a new file, so give the copy one. If a sync app watches this folder, it uploads the readable copy too."
			}
			a.open(NewModal(a.Win,
				NewText(TextDialogTitle, "Save the copy").Wrap(),
				NewField("Folder", NewWell(NewText(TextPath, shortPath(folder)).Wrap())),
				NewField("File name", NewInput(name, nil, nil)),
				NewText(TextCaption, hint).Wrap(),
				container.New(inset{top: space1}, container.New(row{gap: space3}, write, cancel)),
			))
		})
	}
	master.OnSubmitted = func(string) { next.OnTapped() }
	cancel := NewButton("Cancel", ButtonDefault, func() {
		master.Wipe()
		a.closeDialog()
	})
	a.open(NewModal(a.Win,
		NewText(TextDialogTitle, "Download file?").Wrap(),
		NewText(TextBody, "Anyone with access to this copy can read it without your vault password.").Wrap(),
		NewField("Master password", NewInput(master, nil, NewShowButton(master))),
		bad,
		container.New(inset{top: space1}, container.New(row{gap: space3}, next, cancel)),
	))
	a.Win.Canvas().Focus(master)
}

// remind warns about a copy that may remain, once, as soon as the app is in front. It names nothing: the vault may be locked.
func (a *App) remind() {
	if !a.uncertain || a.away {
		return
	}
	a.uncertain = false
	a.notify("Check the destination", apperror.Messages[apperror.DownloadUncertain])
}

// uploadMessage says why a file was not accepted, and what is still there; kept is false on a form without a file.
func uploadMessage(err error, kept bool) string {
	switch {
	case errors.Is(err, context.Canceled):
		return ""
	case kept:
		return message(err) + ". Your previous selection is unchanged."
	case apperror.Is(err, apperror.EntrySecretTooLarge):
		return message(err) + ". Choose a smaller file."
	}
	return message(err) + "."
}
