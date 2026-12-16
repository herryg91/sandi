package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"github.com/herryg91/onepass/internal/domain/vault"
	"github.com/herryg91/onepass/internal/usecase/safekeeping"
)

// Details shows one entry: each field in a well, the password as exactly 12 dots until Reveal,
// and Copy beside the username and the password (Stories 2 and 3).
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
	reveal := NewButton("Reveal", ButtonText, nil)
	reveal.OnTapped = func() {
		if reveal.Text == "Hide" {
			secret.Objects = []fyne.CanvasObject{NewSecretText(nil, false)}
			secret.Refresh()
			reveal.SetText("Reveal")
			return
		}
		pw, err := a.cases.Safekeeping.RevealPassword(a.ctx, id)
		if err != nil {
			errL.SetText(message(err))
			return
		}
		secret.Objects = []fyne.CanvasObject{NewSecretText(pw, false)}
		clear(pw)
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
	copyPw := NewButton("Copy", ButtonText, func() {
		n, err := a.cases.Safekeeping.Copy(a.ctx, id, safekeeping.CopyFieldPassword)
		if err != nil {
			errL.SetText(message(err))
			return
		}
		a.toast.Show(n)
	})
	user := NewText(TextBody, v.Summary.Username).Truncate()
	if v.Summary.Username == "" {
		user = NewText(TextMuted, "No username")
		copyUser.Disable()
	}
	if !v.HasPassword {
		secret.Objects = []fyne.CanvasObject{NewText(TextMuted, "No password")}
		copyPw.Disable()
		reveal.Disable()
	}
	del := NewButton("Delete", ButtonDefault, func() {
		cancel := NewButton("Cancel", ButtonDefault, nil)
		yes := NewButton("Delete entry", ButtonDanger, nil)
		m := NewModal(a.Win,
			NewText(TextDialogTitle, "Delete “"+v.Summary.Title+"”?").Wrap(),
			NewText(TextMuted, "It is removed from the vault file. This cannot be undone.").Wrap(),
			container.New(inset{top: space1}, container.New(row{gap: space3}, yes, cancel)),
		)
		cancel.OnTapped = m.Close
		yes.OnTapped = func() {
			m.Close()
			msg, kept := a.saved(a.cases.Safekeeping.DeleteEntry(a.ctx, id))
			if !kept {
				errL.SetText(msg)
				return
			}
			a.Main()
			if msg != "" {
				a.notify("Not saved", msg)
			}
		}
		a.dialog = m
		m.Open()
	})
	title := NewText(TextHeading, v.Summary.Title).Wrap()
	head := container.New(column{}, title, NewText(TextMeta, v.Summary.URL).Truncate())
	view := container.New(column{gap: space4},
		container.New(row{gap: space3, grow: head}, NewMonogram(v.Summary.Title, true), head),
		NewField("Username", NewWell(user, copyUser)),
		NewField("Password", NewWell(secret, reveal, copyPw)),
	)
	if v.Summary.URL != "" {
		view.Add(NewField("URL", NewWell(NewText(TextMono, v.Summary.URL).Truncate())))
	}
	if notes != "" {
		view.Add(NewField("Notes", NewWell(NewText(TextBody, notes).Wrap())))
	}
	view.Add(errL)
	view.Add(container.New(row{gap: space3}, NewButton("Edit", ButtonDefault, func() { a.Form(&id) }), del))
	a.showPane(view)
}
