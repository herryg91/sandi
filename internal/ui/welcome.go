package ui

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
)

// Welcome is the first screen on a device with no vault yet; errText says why the last vault is gone.
func (a *App) Welcome(errText string) {
	a.wipe()
	a.Win.SetTitle("OnePass")
	// The field mark: twelve dots and a blinking key-coloured cursor, the product in one picture.
	cursor := canvas.NewRectangle(tok.key)
	cursor.SetMinSize(fyne.NewSize(2, 18))
	a.blink = fyne.NewAnimation(1100*time.Millisecond, func(f float32) {
		cursor.Hidden = f >= 0.5
		cursor.Refresh()
	})
	a.blink.Curve = fyne.AnimationLinear
	a.blink.RepeatCount = fyne.AnimationRepeatForever
	mark := fieldmarkSurface.around(container.New(row{gap: 6}, NewText(TextMask, maskDots), cursor))
	create := NewButton("Create new vault", ButtonKey, a.Create)
	open := NewButton("Open vault", ButtonDefault, a.OpenPicker)
	col := container.New(column{gap: space3},
		container.NewCenter(NewLockmark()),
		container.NewCenter(NewText(TextDisplay, "OnePass")),
		container.NewCenter(mark),
		container.New(inset{bottom: space2}, NewText(TextMuted, "One password to remember.").Center()),
		create, open,
		container.New(inset{top: space2}, NewText(TextCaption, "Your vault is one encrypted file. Put it anywhere: a local folder, Google Drive, Dropbox, a USB drive.").Wrap().Center()),
		NewText(TextError, errText).Wrap().Center(),
	)
	a.show(tok.vault, NewPage(container.New(capped{width: 300, middle: true}, col)))
	a.blink.Start()
}

// OpenPicker opens a vault from any folder the system file picker reaches, cloud folders included (Story 2).
func (a *App) OpenPicker() {
	d := dialog.NewFileOpen(func(r fyne.URIReadCloser, err error) {
		if err != nil || r == nil {
			return
		}
		loc := location(r.URI())
		_ = r.Close()
		v, err := a.cases.Access.OpenVault(a.ctx, loc)
		if err != nil {
			a.notify("Could not open the vault", message(err))
			return
		}
		a.loc, a.name = v.Location, v.Name
		a.Unlock()
	}, a.Win)
	d.Resize(fyne.NewSize(760, 520))
	d.Show()
}
