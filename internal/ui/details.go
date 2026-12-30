package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/usecase/safekeeping"
)

// Details shows one entry: its type, each field in a well, and its secret as exactly 12 dots until
// Reveal. Only the actions its type allows are there (Stories 2 and 3, spec 003 FR-008).
func (a *App) Details(id vault.EntryID) {
	a.wipe()
	v, err := a.cases.Safekeeping.Entry(a.ctx, id)
	if err != nil {
		a.showPane(NewText(TextError, message(err)).Wrap())
		return
	}
	a.shown = &id
	for i, e := range a.entries {
		if e.ID == id && a.list != nil {
			a.list.Select(i)
			a.list.Refresh()
		}
	}
	// S5: the notes become a string for the label; the opened bytes are zeroed here.
	notes := string(v.Notes)
	clear(v.Notes)
	errL := NewText(TextError, "").Wrap()
	secret := container.NewStack(NewSecretText(nil, false))
	field, open := safekeeping.CopyFieldPassword, a.cases.Safekeeping.RevealPassword
	if v.Summary.Kind == vault.KindText {
		field, open = safekeeping.CopyFieldText, a.cases.Safekeeping.RevealText
	}
	var lines *SecretLines
	view := container.New(column{gap: space4})
	reveal := NewButton("Reveal", ButtonText, nil)
	reveal.OnTapped = func() {
		// A revealed text is taller than its dots.
		defer view.Refresh()
		if lines != nil {
			lines.Wipe()
			lines = nil
		}
		if reveal.Text == "Hide" {
			secret.Objects = []fyne.CanvasObject{NewSecretText(nil, false)}
			secret.Refresh()
			reveal.SetText("Reveal")
			return
		}
		plain, err := open(a.ctx, id)
		if err != nil {
			errL.SetText(message(err))
			return
		}
		var shown fyne.CanvasObject
		if v.Summary.Kind == vault.KindText {
			lines = NewSecretLines(plain)
			a.secrets = append(a.secrets, lines)
			shown = lines
		} else {
			shown = NewSecretText(plain, false)
		}
		clear(plain)
		secret.Objects = []fyne.CanvasObject{shown}
		secret.Refresh()
		reveal.SetText("Hide")
	}
	copyUser := NewButton("Copy", ButtonText, func() {
		n, err := a.cases.Safekeeping.Copy(a.ctx, id, safekeeping.CopyFieldUsername)
		if err != nil {
			errL.SetText(message(err))
			return
		}
		a.toast.Show(n)
	})
	copySecret := NewButton("Copy", ButtonText, func() {
		n, err := a.cases.Safekeeping.Copy(a.ctx, id, field)
		if err != nil {
			errL.SetText(message(err))
			return
		}
		a.toast.Show(n)
	})
	if !v.CanReveal {
		reveal.Disable()
	}
	if !v.CanCopy {
		copySecret.Disable()
	}
	del := NewButton("Delete", ButtonDefault, func() {
		cancel := NewButton("Cancel", ButtonDefault, a.closeDialog)
		yes := NewButton("Delete entry", ButtonDanger, nil)
		yes.OnTapped = func() {
			cancel.Disable()
			a.save(yes, func() (vault.SaveOutcome, error) {
				return a.cases.Safekeeping.DeleteEntry(a.ctx, id)
			}, func(vault.SaveOutcome) { a.Main() }, func(msg string) {
				a.closeDialog()
				errL.SetText(msg)
			})
		}
		a.open(NewModal(a.Win,
			NewText(TextDialogTitle, "Delete “"+v.Summary.Title+"”?").Wrap(),
			NewText(TextMuted, "It is removed from the vault file. This cannot be undone.").Wrap(),
			container.New(inset{top: space1}, container.New(row{gap: space3}, yes, cancel)),
		))
	})
	title := NewText(TextHeading, v.Summary.Title).Wrap()
	head := container.New(column{}, title, NewText(TextLabel, styleOf(v.Summary.Kind).name))
	view.Add(container.New(row{gap: space3, grow: head}, NewKindTile(v.Summary.Kind, true), head))
	switch v.Summary.Kind {
	case vault.KindLogin:
		user := NewText(TextBody, v.Summary.Username).Truncate()
		if v.Summary.Username == "" {
			user = NewText(TextMuted, "No username")
			copyUser.Disable()
		}
		if !v.CanReveal {
			secret.Objects = []fyne.CanvasObject{NewText(TextMuted, "No password")}
		}
		view.Add(NewField("Username / ID", NewWell(user, copyUser)))
		view.Add(NewField("Password", NewWell(secret, reveal, copySecret)))
		if v.Summary.URL != "" {
			view.Add(NewField("Website / Application", NewWell(NewText(TextMono, v.Summary.URL).Truncate())))
		}
	case vault.KindText:
		actions := container.New(row{}, reveal)
		if v.CanCopy {
			actions.Add(copySecret)
		}
		view.Add(NewField("Secret text", wellSurface.around(container.New(column{gap: space2}, secret, actions))))
		if !v.CanCopy {
			view.Add(NewText(TextCaption, "Copy is off on this device: Android does not let Sandi clear a copied text safely.").Wrap())
		}
	case vault.KindFile:
		download := NewButton("Download", ButtonDefault, func() { a.Download(id) })
		download.Icon = iconDownload
		view.Add(NewField("File", NewWell(container.New(column{},
			NewText(TextPath, v.FileName).Wrap(), NewText(TextCaption, fileSize(v.FileSize))), download)))
	}
	if notes != "" {
		text := NewText(TextBody, notes).Wrap()
		text.said = "Shown on screen"
		view.Add(NewField("Notes", NewWell(text)))
	}
	view.Add(errL)
	view.Add(container.New(row{gap: space3}, NewButton("Edit", ButtonDefault, func() { a.Form(&id) }), del))
	a.showPane(view)
}
