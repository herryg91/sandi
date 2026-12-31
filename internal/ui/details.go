package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/usecase/safekeeping"
)

// Details is the page of a whole item: with several credentials only their names, with one the credential too.
func (a *App) Details(id vault.ID) {
	a.wipe()
	v, err := a.cases.Safekeeping.Item(a.ctx, id)
	if err != nil {
		a.showPane(NewText(TextError, message(err)).Wrap())
		return
	}
	if len(v.Summary.Credentials) == 1 {
		clear(v.Notes)
		a.CredentialDetails(id, v.Summary.Credentials[0].ID)
		return
	}
	a.selectItem(id, nil)
	view := a.itemInfo(v, nil)
	links := container.New(column{gap: space1})
	for _, c := range v.Summary.Credentials {
		style := styleOf(c.Kind)
		link := NewButton(c.Name, ButtonRow, func() {
			a.fromItem = true
			a.CredentialDetails(id, c.ID)
		})
		link.Icon, link.Sub, link.Tail = style.icon, style.name, iconNext
		link.said = credentialName(v.Summary, c) + ", " + style.name
		links.Add(link)
	}
	links.Add(a.addCredentialButton(v.Summary))
	view.Add(NewField("Credentials", links))
	errText := NewText(TextError, "").Wrap()
	view.Add(errText)
	edit := NewButton("Edit item", ButtonDefault, func() { a.Form(&id) })
	edit.said = "Edit item " + v.Summary.Title
	note := fmt.Sprintf("All %d credentials are removed with it. This cannot be undone.", len(v.Summary.Credentials))
	del := a.deleteButton("Delete item", v.Summary.Title, note, errText,
		func() (vault.SaveOutcome, error) { return a.cases.Safekeeping.DeleteItem(a.ctx, id) }, func(vault.SaveOutcome) { a.Main() })
	a.showPane(view, bottomBar(edit, del))
}

// CredentialDetails is the page of one credential under what belongs to its item, or of an item with only that one.
func (a *App) CredentialDetails(itemID, id vault.ID) {
	fromItem := a.fromItem
	a.wipe()
	v, err := a.cases.Safekeeping.Credential(a.ctx, id)
	if err != nil || v.Summary.ID != itemID {
		clear(v.Notes)
		a.showPane(NewText(TextError, "This credential no longer exists").Wrap())
		return
	}
	if fromItem {
		a.back, a.backLabel = func() { a.Details(itemID) }, v.Summary.Title
	}
	a.selectItem(itemID, &id)
	only := len(v.Summary.Credentials) == 1
	var whole func()
	if !only {
		whole = func() { a.Details(itemID) }
	}
	view := a.itemInfo(v.ItemView, whole)
	view.Add(NewSection(NewIcon(styleOf(v.Credential.Kind).icon, theme.ColorNameForeground), NewText(TextStrong, v.Credential.Name).Truncate()))
	errText := NewText(TextError, "").Wrap()
	a.renderCredential(view, v, errText)
	view.Add(errText)
	var edit, del *Button
	if only {
		view.Add(container.New(inset{top: space3}, container.New(column{gap: space2}, a.addCredentialButton(v.Summary),
			NewText(TextCaption, "Keep a PIN, recovery codes or another login with this item.").Wrap())))
		edit = NewButton("Edit", ButtonDefault, func() { a.Form(&itemID) })
		edit.said = "Edit " + v.Summary.Title
		del = a.deleteButton("Delete", v.Summary.Title, "This cannot be undone.", errText,
			func() (vault.SaveOutcome, error) { return a.cases.Safekeeping.DeleteItem(a.ctx, itemID) }, func(vault.SaveOutcome) { a.Main() })
	} else {
		name := credentialName(v.Summary, v.Credential)
		edit = NewButton("Edit credential", ButtonDefault, func() { a.showCredentialForm(v.Summary, &id) })
		edit.said = "Edit credential " + name
		note := v.Summary.Title + " keeps its other credential. This cannot be undone."
		if n := len(v.Summary.Credentials) - 1; n > 1 {
			note = fmt.Sprintf("%s keeps its other %d credentials. This cannot be undone.", v.Summary.Title, n)
		}
		del = a.deleteButton("Delete credential", name, note, errText,
			func() (vault.SaveOutcome, error) { return a.cases.Safekeeping.DeleteCredential(a.ctx, id) },
			func(vault.SaveOutcome) { a.Main(); a.Details(itemID) })
	}
	a.showPane(view, bottomBar(edit, del))
}

func (a *App) addCredentialButton(item vault.ItemSummary) fyne.CanvasObject {
	add := NewButton("Add credential", ButtonRow, func() { a.showCredentialForm(item, nil) })
	add.Icon = theme.ContentAddIcon()
	if len(item.Credentials) >= vault.MaxCredentials {
		add.Disable()
		return container.New(column{gap: space1}, add, NewText(TextCaption, "An item can hold at most 20 credentials").Wrap())
	}
	return add
}

// deleteButton asks first: label is the action, name what goes, and note what else that means.
func (a *App) deleteButton(label, name, note string, errText *Text, run func() (vault.SaveOutcome, error), done func(vault.SaveOutcome)) *Button {
	b := NewButton(label, ButtonDefault, func() {
		cancel := NewButton("Cancel", ButtonDefault, a.closeDialog)
		yes := NewButton(label, ButtonDanger, nil)
		yes.OnTapped = func() {
			cancel.Disable()
			a.save(yes, run, done, func(msg string) {
				a.closeDialog()
				errText.SetText(msg)
			})
		}
		a.open(NewModal(a.Win, NewText(TextDialogTitle, "Delete “"+name+"”?").Wrap(),
			NewText(TextMuted, note).Wrap(), dialogBar(yes, cancel)))
	})
	b.said = label + " " + name
	return b
}

func (a *App) renderCredential(view *fyne.Container, v vault.CredentialView, errText *Text) {
	id, what := v.Credential.ID, credentialName(v.Summary, v.Credential)
	if len(v.Summary.Credentials) == 1 {
		what = styleOf(v.Credential.Kind).secret
	}
	secret := container.NewStack(NewSecretText(nil, false))
	field, open := safekeeping.CopyFieldPassword, a.cases.Safekeeping.RevealPassword
	if v.Credential.Kind == vault.KindText {
		field, open = safekeeping.CopyFieldText, a.cases.Safekeeping.RevealText
	}
	reveal := NewButton("Reveal", ButtonText, nil)
	reveal.said = "Reveal " + what
	reveal.OnTapped = func() {
		if reveal.Text == "Hide" {
			a.clearReadable()
			return
		}
		a.clearReadable()
		plain, err := open(a.ctx, id)
		if err != nil {
			errText.SetText(message(err))
			return
		}
		var shown fyne.CanvasObject
		var wipe func()
		if v.Credential.Kind == vault.KindText {
			lines := NewSecretLines(plain)
			shown, wipe = lines, lines.Wipe
		} else {
			text := NewSecretText(plain, false)
			shown, wipe = text, func() { text.SetText("") }
		}
		clear(plain)
		secret.Objects = []fyne.CanvasObject{shown}
		secret.Refresh()
		reveal.SetText("Hide")
		reveal.said = "Hide " + what
		view.Refresh()
		a.hideReadable = func() {
			wipe()
			secret.Objects = []fyne.CanvasObject{NewSecretText(nil, false)}
			secret.Refresh()
			reveal.SetText("Reveal")
			reveal.said = "Reveal " + what
			view.Refresh()
		}
	}
	copyButton := func(f safekeeping.CopyField, name string) *Button {
		button := NewButton("Copy", ButtonText, func() {
			n, err := a.cases.Safekeeping.Copy(a.ctx, id, f)
			if err != nil {
				errText.SetText(message(err))
				return
			}
			a.toast.Show(n)
		})
		button.said = "Copy " + name
		return button
	}
	copySecret := copyButton(field, what)
	copySecret.Hidden = !v.CanCopy
	switch v.Credential.Kind {
	case vault.KindLogin:
		user := NewWell(NewText(TextMuted, "No username"))
		if v.Username != "" {
			user = NewWell(NewText(TextBody, v.Username).Truncate(), copyButton(safekeeping.CopyFieldUsername, "username"))
		}
		password := NewWell(NewText(TextMuted, "No password"))
		if v.CanReveal {
			password = NewWell(secret, reveal, copySecret)
		}
		view.Add(NewField("Username / ID", user))
		view.Add(NewField("Password", password))
	case vault.KindText:
		view.Add(NewField("Secret text", wellSurface.around(container.New(column{gap: space2}, secret, container.New(row{}, reveal, copySecret)))))
		if !v.CanCopy {
			view.Add(NewText(TextCaption, "Long text, or text with several lines, cannot be copied on this device, because Android does not let Sandi clear it safely.").Wrap())
		}
	case vault.KindFile:
		download := NewButton("Download", ButtonDefault, func() { a.Download(id) })
		download.Icon, download.said = iconDownload, "Download "+what
		view.Add(NewField("File", NewWell(container.New(column{}, NewText(TextPath, v.FileName).Wrap(),
			NewText(TextCaption, fileSize(v.FileSize))), download)))
	}
}
