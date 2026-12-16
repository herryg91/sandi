package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/herryg91/onepass/internal/domain/vault"
)

// Form adds an entry (id nil) or edits one, with the generator beside the password (Story 4).
// The password field starts empty when editing: leaving it empty keeps the stored password without
// revealing it. Show/Hide reveals only what is typed in the field. Secret fields and the
// generated password are cleared on save, cancel or lock (S3, S4, S5).
func (a *App) Form(id *vault.EntryID) {
	a.wipe()
	a.dirty = false
	title := NewEntry("e.g. GitHub")
	user := NewEntry("")
	pw := NewPasswordEntry("")
	url := NewEntry("")
	notes := NewEntry("")
	notes.MultiLine = true
	notes.Wrapping = fyne.TextWrapWord
	notes.SetMinRowsVisible(3)
	a.secrets = append(a.secrets, pw, notes)
	heading := "New entry"
	if id != nil {
		heading = "Edit entry"
		v, err := a.cases.Safekeeping.Entry(a.ctx, *id)
		if err != nil {
			a.showPane(NewText(TextError, message(err)).Wrap())
			return
		}
		title.SetText(v.Summary.Title)
		url.SetText(v.Summary.URL)
		user.SetText(v.Summary.Username)
		notes.SetText(string(v.Notes))
		clear(v.Notes)
		if v.HasPassword {
			pw.SetPlaceHolder("Leave empty to keep the current password")
		}
	}
	errL := NewText(TextError, "").Wrap()
	used := NewText(TextKeyCaption, "")

	// The generator (FR-017 to FR-019): it starts from the vault's defaults, and every change of
	// length or character type makes a new password.
	opt := vault.DefaultSettings.Generator
	if s, err := a.cases.Setting.Settings(a.ctx); err == nil {
		opt = s.Generator
	}
	out := container.NewStack(NewSecretText(nil, true))
	genErr := NewText(TextError, "").Wrap()
	lengthL := NewText(TextLabel, "Length ", Span{Text: fmt.Sprint(opt.Length), Style: TextName, Color: theme.ColorNameForeground})
	length := widget.NewSlider(vault.MinGenLength, vault.MaxGenLength)
	length.Step = 1
	length.SetValue(float64(opt.Length))
	upper := NewChip("A–Z", opt.Upper, nil)
	lower := NewChip("a–z", opt.Lower, nil)
	digits := NewChip("0–9", opt.Digits, nil)
	symbols := NewChip("!@#", opt.Symbols, nil)
	use := NewButton("Use password", ButtonDefault, func() {
		if a.generated != nil {
			pw.SetText(string(a.generated))
			used.SetText("Generated password set. Save to keep it.")
		}
	})
	copyB := NewButton("Copy", ButtonText, func() {
		if a.generated == nil {
			return
		}
		n, err := a.cases.Safekeeping.CopyGenerated(a.ctx, a.generated)
		if err != nil {
			genErr.SetText(message(err))
			return
		}
		a.toast.Show(n)
	})
	again := NewButton("New", ButtonDefault, nil)
	again.OnTapped = func() {
		clear(a.generated)
		a.generated = nil
		p, err := a.cases.Safekeeping.GeneratePassword(a.ctx, vault.GeneratorSettings{
			Length: int(length.Value), Upper: upper.On, Lower: lower.On, Digits: digits.On, Symbols: symbols.On,
		})
		if err != nil {
			genErr.SetText(message(err))
			out.Hide()
			use.Disable()
			again.Disable()
			copyB.Disable()
			return
		}
		genErr.SetText("")
		a.generated = p
		out.Objects = []fyne.CanvasObject{NewSecretText(p, true)}
		out.Show()
		out.Refresh()
		use.Enable()
		again.Enable()
		copyB.Enable()
	}
	length.OnChanged = func(v float64) {
		lengthL.SetSpans(Span{Text: "Length ", Style: TextLabel}, Span{Text: fmt.Sprint(int(v)), Style: TextName, Color: theme.ColorNameForeground})
	}
	length.OnChangeEnded = func(float64) { again.OnTapped() }
	for _, c := range []*Chip{upper, lower, digits, symbols} {
		c.OnChanged = func(bool) { again.OnTapped() }
	}
	generate := NewButton("Generate", ButtonText, nil)
	// Show puts the typed password in plain text until Hide. The form is rebuilt on save, cancel,
	// leaving and lock, so the field always comes back as dots.
	show := NewButton("Show", ButtonText, nil)
	show.OnTapped = func() {
		pw.Password = !pw.Password
		pw.Refresh()
		show.SetText("Show")
		if !pw.Password {
			show.SetText("Hide")
		}
		a.Win.Canvas().Focus(pw)
	}
	gen := genSurface.around(container.New(column{gap: space3},
		NewText(TextLabel, "Generated password"),
		out, genErr,
		container.New(row{gap: space3, grow: length}, lengthL, length),
		container.New(row{gap: space2}, upper, lower, digits, symbols),
		container.New(row{gap: space2}, use, again, copyB),
	))
	gen.Hide() // until Generate: no password is made before it is asked for

	for _, e := range []*Entry{title, url, user, pw, notes} {
		e.OnChanged = func(string) {
			a.dirty = true
			a.cases.Access.KeepAlive()
		}
	}
	save := NewButton("Save", ButtonKey, func() {
		in := vault.EntryInput{
			Title: title.Text, URL: url.Text, Username: user.Text,
			Password: []byte(pw.Text), PasswordChanged: id == nil || pw.Text != "",
			Notes: []byte(notes.Text),
		}
		var err error
		var saved vault.EntryID
		if id == nil {
			var s vault.EntrySummary
			s, err = a.cases.Safekeeping.AddEntry(a.ctx, in)
			saved = s.ID
		} else {
			err = a.cases.Safekeeping.UpdateEntry(a.ctx, *id, in)
			saved = *id
		}
		clear(in.Password)
		clear(in.Notes)
		msg, kept := a.saved(err)
		if !kept {
			errL.SetText(msg)
			return
		}
		a.dirty = false
		a.Main()
		a.Details(saved)
		if msg != "" {
			a.notify("Not saved", msg)
		}
	})
	cancel := NewButton("Cancel", ButtonDefault, func() {
		a.dirty = false
		if id != nil {
			a.Details(*id)
			return
		}
		a.Main()
	})
	form := container.New(column{gap: space4},
		NewText(TextHeading, heading),
		NewField("Title (required)", NewInput(title, nil, nil)),
		NewField("URL", NewInput(url, nil, nil)),
		NewField("Username", NewInput(user, nil, nil)),
		NewField("Password", NewInput(pw, nil, container.New(row{}, show, generate)), used),
		gen,
		NewField("Notes", NewInput(notes, nil, nil)),
		errL,
		container.New(row{gap: space3}, save, cancel),
	)
	// Generate opens the generator under the password with a new password; once open, it makes
	// another, as New does.
	generate.OnTapped = func() {
		gen.Show()
		again.OnTapped()
		form.Refresh()
	}
	a.showPane(form)
	a.Win.Canvas().Focus(title)
}
