package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
)

// Unlock is the UnlockPanel for the open vault: its name and where it is, and one password field (S1).
func (a *App) Unlock() {
	a.wipe()
	a.lock = nil
	a.Win.SetTitle("Sandi")
	if a.name != "" {
		a.Win.SetTitle("Sandi — " + a.name)
	}
	pw := NewPasswordEntry("Master password")
	a.secrets = append(a.secrets, pw)
	errL := NewText(TextError, "").Wrap()
	unlock := NewButton("Unlock", ButtonKey, nil)
	pw.OnSubmitted = func(string) {
		if pw.Text == "" || unlock.Disabled() {
			return
		}
		master := []byte(pw.Text)
		pw.SetText("")
		unlock.Disable()
		unlock.SetText("Unlocking…")
		errL.SetText("")
		// The key derivation takes a moment; keep the window responsive.
		go func() {
			err := a.cases.Access.Unlock(a.ctx, master)
			clear(master)
			fyne.Do(func() {
				unlock.SetText("Unlock")
				unlock.Enable()
				if err != nil {
					errL.SetText(message(err))
					return
				}
				a.Main()
			})
		}()
	}
	unlock.OnTapped = func() { pw.OnSubmitted(pw.Text) }
	name := NewText(TextStrong, a.name).Truncate()
	where := NewText(TextMeta, shortPath(a.loc)).Wrap() // the whole path: the user must be able to find the file (FR-003a)
	vault := container.New(column{}, name, where)
	head := container.New(row{gap: space3, grow: vault}, NewLockmark(), vault)
	card := cardSurface.around(container.New(column{gap: space4},
		head,
		NewInput(pw, nil, nil),
		errL,
		unlock,
		NewButton("Open a different vault", ButtonText, func() { a.Welcome("") }),
		NewText(TextCaption, "Forgot it? There is no recovery.").Center(),
	))
	a.show(tok.vault, NewPage(container.New(capped{width: 380, middle: true}, container.New(column{gap: space4}, card, a.versionText()))))
	a.Win.Canvas().Focus(pw)
}
