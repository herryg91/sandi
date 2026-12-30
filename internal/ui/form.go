package ui

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/herryg91/sandi/internal/domain/vault"
)

// Form adds an entry (id nil) or edits one: title, type, the fields of that type, and notes
// (spec 003 contracts/ui.md). A saved entry keeps its type. When editing, the secret field starts
// empty: leaving it empty keeps the stored secret without revealing it. Secret fields and the
// generated password are cleared on save, cancel or lock (S3, S4, S5).
func (a *App) Form(id *vault.EntryID) {
	a.wipe()
	kind := vault.KindLogin
	title := NewEntry("Give this entry a name")
	user := NewEntry("")
	pw := NewPasswordEntry("")
	url := NewEntry("Optional")
	text := NewSecretEditor("")
	notes := NewEntry("")
	notes.MultiLine = true
	notes.Wrapping = fyne.TextWrapWord
	notes.SetMinRowsVisible(3)
	a.secrets = append(a.secrets, pw, text, notes)
	// A file is chosen, read and sealed before Save: file is the last one accepted, and stored the saved one.
	var file vault.FileDraft
	stored, reading, saving := false, false, false
	leaf := NewText(TextPath, "").Wrap()
	size := NewText(TextCaption, "File · 1 byte to 256 KB")
	fileErr := NewText(TextError, "").Wrap()
	upload := NewButton("Upload file", ButtonDefault, nil)
	upload.Icon = iconUpload
	heading := "Add entry"
	if id != nil {
		heading = "Edit entry"
		v, err := a.cases.Safekeeping.Entry(a.ctx, *id)
		if err != nil {
			a.showPane(NewText(TextError, message(err)).Wrap())
			return
		}
		kind = v.Summary.Kind
		title.SetText(v.Summary.Title)
		url.SetText(v.Summary.URL)
		user.SetText(v.Summary.Username)
		notes.SetText(string(v.Notes))
		clear(v.Notes)
		if v.Summary.HasSecret {
			pw.SetPlaceHolder("Leave empty to keep the current password")
			text.SetPlaceHolder("Leave empty to keep the current text")
		}
		if kind == vault.KindFile {
			stored = true
			leaf.SetText(v.FileName)
			size.SetText(fileSize(v.FileSize))
			upload.SetText("Upload new file")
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
		if a.generated != nil && !saving {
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
	generate := NewIconButton(iconWand, "Generate", nil)
	gen := genSurface.around(container.New(column{gap: space3},
		NewText(TextLabel, "Generated password"),
		out, genErr,
		container.New(row{gap: space3, grow: length}, lengthL, length),
		container.New(row{gap: space2}, upper, lower, digits, symbols),
		container.New(row{gap: space2}, use, again, copyB),
	))
	gen.Hide() // until Generate: no password is made before it is asked for

	save := NewButton("Save", ButtonKey, nil)
	// Save waits for what the type requires; the domain checks everything else.
	validate := func() {
		if strings.TrimSpace(title.Text) == "" || reading || saving || id == nil &&
			(kind == vault.KindText && text.Text == "" || kind == vault.KindFile && file.ID == 0) {
			save.Disable()
			return
		}
		save.Enable()
	}
	inputs := []*Entry{title, url, user, pw, text, notes}
	for _, e := range inputs {
		e.OnChanged = func(string) {
			a.dirty = true
			a.cases.Access.KeepAlive()
			validate()
		}
	}
	upload.OnTapped = func() {
		req, err := a.cases.Transfer.BeginUpload(a.ctx, a.fileForm, id)
		if err != nil {
			fileErr.SetText(uploadMessage(err, stored || file.ID != 0))
			return
		}
		a.fileForm = req.Editor
		upload.Disable()
		fileErr.SetText("")
		a.pick(a.picker.File, func(source vault.Location, err error, done func()) {
			if source == "" || err != nil {
				a.cases.Transfer.Cancel(req.ID)
				done()
				upload.Enable()
				if err != nil {
					fileErr.SetText(uploadMessage(err, stored || file.ID != 0))
				}
				return
			}
			reading = true
			validate()
			screen := a.screen
			go func() {
				got, err := a.cases.Transfer.FinishUpload(a.ctx, req.ID, source)
				fyne.Do(func() {
					done()
					if a.screen != screen {
						return
					}
					reading = false
					upload.Enable()
					if err != nil {
						fileErr.SetText(uploadMessage(err, stored || file.ID != 0))
					} else if kind == vault.KindFile {
						file = got
						leaf.SetText(got.Name)
						size.SetText(fileSize(got.Size))
						upload.SetText("Upload new file")
						a.dirty = true
						a.cases.Access.KeepAlive()
					}
					validate()
				})
			}()
		})
	}
	save.OnTapped = func() {
		errL.SetText("")
		in := vault.EntryInput{Kind: kind, Title: title.Text, Notes: []byte(notes.Text)}
		switch kind {
		case vault.KindLogin:
			in.URL, in.Username = url.Text, user.Text
			in.Password, in.PasswordChanged = []byte(pw.Text), id == nil || pw.Text != ""
		case vault.KindText:
			in.Text = []byte(text.Text)
		case vault.KindFile:
			in.FileDraft = file.ID
		}
		// The save has its own copy of the fields: a change made now would be lost.
		saving = true
		setEnabled(false, inputs...)
		upload.Disable()
		a.save(save, func() (vault.SaveOutcome, error) {
			defer func() {
				clear(in.Password)
				clear(in.Text)
				clear(in.Notes)
			}()
			if id == nil {
				return a.cases.Safekeeping.AddEntry(a.ctx, in)
			}
			return a.cases.Safekeeping.UpdateEntry(a.ctx, *id, in)
		}, func(out vault.SaveOutcome) {
			a.Main()
			a.Details(out.Entry.ID)
		}, func(msg string) {
			saving = false
			setEnabled(true, inputs...)
			upload.Enable()
			errL.SetText(msg)
		})
	}
	cancel := NewButton("Cancel", ButtonDefault, func() {
		a.dirty = false
		if id != nil {
			a.Details(*id)
			return
		}
		a.Main()
	})

	fields := container.New(column{gap: space4})
	login := []fyne.CanvasObject{
		NewField("Website / Application", NewInput(url, nil, nil)),
		NewField("Username / ID", NewInput(user, nil, nil)),
		NewField("Password", NewInput(pw, nil, container.New(row{}, NewShowButton(pw), generate)), used),
		gen,
	}
	secretText := []fyne.CanvasObject{
		NewField("Secret text", NewInput(text, nil, NewShowButton(text)), NewText(TextCaption, "Enter adds a line · 64 KB maximum").Wrap()),
	}
	secretFile := []fyne.CanvasObject{
		NewField("Secret file", NewWell(container.New(column{}, leaf, size), upload), fileErr,
			NewText(TextCaption, "Save stores a copy in this vault. The original stays on your device."+uploadHint).Wrap()),
	}
	types := container.NewGridWithColumns(len(kindStyles))
	var typeButtons []*Button
	show := func(k vault.EntryKind) {
		kind = k
		switch k {
		case vault.KindText:
			fields.Objects = secretText
		case vault.KindFile:
			fields.Objects = secretFile
		default:
			fields.Objects = login
		}
		for i, b := range typeButtons {
			b.Selected = kindStyles[i].kind == k
			b.Refresh()
		}
		validate()
	}
	form := container.New(column{gap: space4},
		NewText(TextHeading, heading),
		NewField("Title (required)", NewInput(title, nil, nil)),
	)
	if id != nil {
		style := styleOf(kind)
		form.Add(NewField("Type", container.New(row{gap: space2}, NewIcon(style.icon, theme.ColorNameForeground), NewText(TextBody, style.name))))
	} else {
		for _, k := range kindStyles {
			b := NewButton(k.name, ButtonType, func() {
				change := func() {
					url.SetText("")
					user.SetText("")
					pw.Wipe()
					text.Wipe()
					used.SetText("")
					clear(a.generated)
					a.generated = nil
					gen.Hide()
					if a.fileForm != 0 {
						a.cases.Transfer.CloseEditor(a.fileForm)
						a.fileForm = 0
					}
					file, reading = vault.FileDraft{}, false
					leaf.SetText("")
					size.SetText("File · 1 byte to 256 KB")
					fileErr.SetText("")
					upload.SetText("Upload file")
					upload.Enable()
					show(k.kind)
					form.Refresh()
				}
				switch {
				case saving || k.kind == kind:
				case url.Text+user.Text == "" && pw.Text == "" && text.Text == "" && file.ID == 0 && !reading:
					change()
				default:
					keep := NewButton("Keep editing", ButtonDefault, a.closeDialog)
					discard := NewButton("Discard and change", ButtonDanger, func() {
						a.closeDialog()
						change()
					})
					a.open(NewModal(a.Win,
						NewText(TextDialogTitle, "Change the type?").Wrap(),
						NewText(TextMuted, "What you entered for "+styleOf(kind).name+" is discarded. The title and the notes stay.").Wrap(),
						container.New(inset{top: space1}, container.New(row{gap: space3}, discard, keep)),
					))
				}
			})
			b.Icon = k.icon
			typeButtons = append(typeButtons, b)
			types.Add(b)
		}
		form.Add(NewField("Type", types))
	}
	form.Add(fields)
	form.Add(NewField("Notes", NewInput(notes, nil, nil)))
	form.Add(errL)
	form.Add(container.New(row{gap: space3}, save, cancel))
	show(kind)
	// Generate opens the generator under the password with a new password; once open, it makes
	// another, as New does.
	generate.OnTapped = func() {
		gen.Show()
		again.OnTapped()
		form.Refresh()
	}
	page := a.showPane(form)
	page.Follow(text)
	page.Follow(notes)
	a.Win.Canvas().Focus(title)
}
