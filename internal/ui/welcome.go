package ui

import (
	"context"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/usecase/access"
)

// Welcome is the first screen on a device with no vault yet; errText says why the last vault is gone.
func (a *App) Welcome(errText string) { a.welcome(errText, nil) }

// welcome offers to try the last vault again when retry is set.
func (a *App) welcome(errText string, retry func()) {
	a.wipe()
	a.lock = nil
	a.Win.SetTitle("Sandi")
	// The field mark: twelve dots and a blinking key-coloured cursor, the product in one picture.
	cursor := canvas.NewRectangle(tok.key)
	cursor.SetMinSize(fyne.NewSize(2, 18))
	a.blink = fyne.NewAnimation(1100*time.Millisecond, func(f float32) {
		cursor.Hidden = f >= 0.5
		cursor.Refresh()
	})
	a.blink.Curve = fyne.AnimationLinear
	a.blink.RepeatCount = fyne.AnimationRepeatForever
	dots := NewText(TextMask, maskDots)
	dots.said = silent
	mark := fieldmarkSurface.around(container.New(row{gap: 6}, dots, cursor))
	create := NewButton("Create new vault", ButtonKey, a.Create)
	open := NewButton("Open vault", ButtonDefault, a.OpenPicker)
	col := container.New(column{gap: space3},
		container.NewCenter(NewLockmark()),
		container.NewCenter(NewText(TextDisplay, "Sandi")),
		container.NewCenter(mark),
		container.New(inset{bottom: space2}, NewText(TextMuted, "One password to remember.").Center()),
		create, open,
		container.New(inset{top: space2}, NewText(TextCaption, placeHint).Wrap().Center()),
		NewText(TextError, errText).Wrap().Center(),
	)
	if retry != nil {
		col.Add(NewButton("Try the last vault again", ButtonText, retry))
	}
	col.Add(a.versionText())
	a.show(tok.vault, NewPage(container.New(capped{width: 300, middle: true}, col)))
	a.blink.Start()
}

// OpenPicker asks for a file on desktop and its containing folder on Android.
func (a *App) OpenPicker() { a.pickVault(a.openVault) }

// openVault checks the file at loc and goes on to Unlock. On the phone the file may be in Google Drive, so it is
// read off the UI thread; Cancel, or leaving the screen, drops the result.
func (a *App) openVault(loc vault.Location) {
	opened := func(v access.LockView, err error) {
		if err != nil {
			a.notify("Could not open the vault", message(err))
			return
		}
		a.loc, a.name = v.Location, v.Name
		a.Unlock()
	}
	if !a.mobile {
		opened(a.cases.Access.OpenVault(a.ctx, loc))
		return
	}
	if a.cancelOpen != nil {
		a.cancelOpen()
	}
	ctx, cancel := context.WithCancel(a.ctx)
	a.cancelOpen = cancel
	a.open(NewModal(a.Win,
		NewText(TextDialogTitle, "Opening the vault…").Wrap(),
		NewText(TextMuted, "A vault in Google Drive can take a moment.").Wrap(),
		container.New(row{gap: space3}, NewButton("Cancel", ButtonDefault, func() {
			cancel()
			a.closeDialog()
		})),
	))
	go func() {
		v, err := a.cases.Access.OpenVault(ctx, loc)
		fyne.Do(func() {
			if ctx.Err() != nil {
				return
			}
			cancel()
			a.closeDialog()
			opened(v, err)
		})
	}()
}
