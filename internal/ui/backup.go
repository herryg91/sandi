package ui

import (
	"context"
	"errors"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
)

type backupSurface struct {
	saveLabel  string
	sharing    bool
	openHint   string
	uploadHint string
	pick       func(string, func(vault.Location, error))
}

func (a *App) backupSection(surface backupSurface, draftChanged func() bool) fyne.CanvasObject {
	box := container.New(column{gap: space2})
	if a.cases.Backup == nil {
		box.Hide()
		return box
	}

	ctx, cancel := context.WithCancel(a.ctx)
	a.cancelBackupScreen = cancel
	notice := NewText(TextCaption, "").Wrap()
	save := NewButton(surface.saveLabel, ButtonDefault, nil)
	share := NewButton("Share backup", ButtonKey, nil)
	setBusy := func(busy bool) {
		if busy {
			save.Disable()
			share.Disable()
		} else {
			save.Enable()
			share.Enable()
		}
	}
	save.OnTapped = func() {
		req, err := a.cases.Backup.BeginLocal(ctx, draftChanged())
		if err != nil {
			if !errors.Is(err, context.Canceled) {
				notice.SetText(message(err))
			}
			return
		}
		setBusy(true)
		notice.SetText(req.Name)
		answered := false
		surface.pick(req.Name, func(folder vault.Location, err error) {
			fyne.Do(func() {
				if answered {
					return
				}
				answered = true
				if ctx.Err() == nil {
					a.closeBackupPicker = nil
				}
				if ctx.Err() != nil || folder == "" || err != nil {
					a.cases.Backup.Cancel(req.ID)
					if ctx.Err() == nil {
						setBusy(false)
						notice.SetText("")
						if err != nil {
							notice.SetText(message(err))
						}
					}
					return
				}
				go func() {
					loc, err := a.cases.Backup.SaveLocal(ctx, req.ID, folder)
					fyne.Do(func() {
						if ctx.Err() != nil {
							return
						}
						setBusy(false)
						switch {
						case errors.Is(err, context.Canceled):
							notice.SetText("")
						case apperror.Is(err, apperror.BackupUnconfirmed):
							notice.SetText(message(err) + "\n" + shortPath(folder))
						case !surface.sharing && apperror.Is(err, apperror.BackupFolderUnsupported):
							notice.SetText(message(err) + "\n" + surface.uploadHint)
						case surface.sharing && apperror.Is(err, apperror.BackupSaveFailed):
							notice.SetText("Could not save to Downloads → Sandi. Check free space and try again.")
						case err != nil:
							notice.SetText(message(err))
						default:
							notice.SetText("Backup saved to " + shortPath(loc) + "\n" + surface.uploadHint)
						}
					})
				}()
			})
		})
	}
	share.OnTapped = func() {
		dirty := draftChanged()
		setBusy(true)
		notice.SetText("")
		go func() {
			err := a.cases.Backup.Share(ctx, dirty)
			fyne.Do(func() {
				if ctx.Err() != nil {
					return
				}
				setBusy(false)
				if err == nil {
					notice.SetText("Check the receiving app for upload status.")
				} else if !errors.Is(err, context.Canceled) {
					notice.SetText(message(err))
				}
			})
		}()
	}
	box.Add(NewText(TextDialogTitle, "Backup"))
	if surface.sharing {
		box.Add(share)
	}
	box.Add(save)
	box.Add(notice)
	box.Add(NewText(TextCaption, surface.openHint).Wrap())
	return box
}
