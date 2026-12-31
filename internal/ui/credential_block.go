package ui

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/herryg91/sandi/internal/domain/vault"
)

// credentialBlock is the part of a form for one credential: its type, name and fields. position is its number
// among the blocks, or zero for the only one.
type credentialBlock struct {
	app                        *App
	page                       *Page
	content, fields, mount     *fyne.Container
	name, user, password, text *Entry
	types                      []*Button
	remove, upload, generate   *Button
	head                       *Text
	section                    *fyne.Container
	shows                      map[*Entry]*Button
	position                   int
	startName, startUser       string
	kind                       vault.CredentialKind
	saved                      *vault.ID
	file                       vault.FileDraft
	slot                       uint64
	reading, closed            bool
}

func (b *credentialBlock) changed() bool {
	return b.name.Text != b.startName || b.user.Text != b.startUser || b.password.Text != "" ||
		b.text.Text != "" || b.file.ID != 0 || b.reading
}

func (b *credentialBlock) input() vault.CredentialInput {
	in := vault.CredentialInput{Kind: b.kind, Name: b.name.Text}
	switch b.kind {
	case vault.KindLogin:
		in.Username, in.Password = b.user.Text, []byte(b.password.Text)
		in.PasswordChanged = b.saved == nil || b.password.Text != ""
	case vault.KindText:
		in.Text = []byte(b.text.Text)
	case vault.KindFile:
		in.FileDraft = b.file.ID
	}
	return in
}

func (b *credentialBlock) ready() bool {
	return strings.TrimSpace(b.name.Text) != "" && !b.reading && (b.saved != nil ||
		(b.kind != vault.KindText || b.text.Text != "") && (b.kind != vault.KindFile || b.file.ID != 0))
}

// refreshNames gives the head its number, and every button of the block the credential's name for assistive tools.
func (b *credentialBlock) refreshNames() {
	b.head.SetText("Credential")
	if b.position > 0 {
		b.head.SetText(fmt.Sprintf("Credential %d", b.position))
	}
	b.remove.Hidden = b.position == 0
	b.remove.said = fmt.Sprintf("Remove credential %d, %s", b.position, b.name.Text)
	b.remove.Refresh()
	for field, button := range b.shows {
		button.said = onOff(field.masked, "Show", "Hide") + " what you typed for " + b.name.Text
	}
}

// enable opens the block, or closes it while a save of what it holds runs.
func (b *credentialBlock) enable(on bool) {
	setEnabled(on, b.name, b.user, b.password, b.text)
	for _, button := range append([]*Button{b.upload, b.remove, b.generate}, b.types...) {
		if on {
			button.Enable()
		} else {
			button.Disable()
		}
	}
}

func (b *credentialBlock) Wipe() {
	b.password.Wipe()
	b.text.Wipe()
}

// focus starts a new credential at its type, and a saved one, whose type is fixed, at its name.
func (b *credentialBlock) focus() {
	if len(b.types) > 0 {
		b.app.focusButton(b.types[0])
	} else {
		b.app.Win.Canvas().Focus(b.name)
	}
}

func (a *App) newCredentialBlock(v *vault.CredentialView, generator *formGenerator, validate func()) *credentialBlock {
	b := &credentialBlock{app: a, kind: vault.KindLogin, name: NewEntry("Credential name"), user: NewEntry(""),
		head: NewText(TextStrong, "Credential"), remove: NewButton("Remove", ButtonText, nil),
		password: NewPasswordEntry(""), text: NewSecretEditor(""), mount: container.NewStack(),
		content: container.New(column{gap: space3}), fields: container.New(column{gap: space4}),
	}
	leaf, size := NewText(TextPath, "").Wrap(), NewText(TextCaption, "File · 1 byte to 256 KB")
	fileErr := NewText(TextError, "").Wrap()
	b.upload = NewButton("Upload file", ButtonDefault, nil)
	b.upload.Icon = iconUpload
	if v != nil {
		b.kind, b.saved, b.startUser = v.Credential.Kind, &v.Credential.ID, v.Username
		b.user.SetText(v.Username)
		if v.Credential.HasSecret {
			b.password.SetPlaceHolder("Leave empty to keep the current password")
			b.text.SetPlaceHolder("Leave empty to keep the current text")
		}
		if b.kind == vault.KindFile {
			leaf.SetText(v.FileName)
			size.SetText(fileSize(v.FileSize))
			b.upload.SetText("Upload new file")
		}
	}
	b.startName = vault.DefaultCredentialName(b.kind)
	if v != nil {
		b.startName = v.Credential.Name
	}
	b.name.SetText(b.startName)
	changed := func(string) { a.cases.Access.KeepAlive(); b.refreshNames(); validate() }
	for _, field := range []*Entry{b.name, b.user, b.password, b.text} {
		field.OnChanged = changed
		field.onBack = a.goBack
	}
	used := NewText(TextKeyCaption, "")
	b.generate = NewIconButton(iconWand, "Generate", func() { generator.show(b, used) })
	showPassword, showText := a.credentialShowButton(b, b.password), a.credentialShowButton(b, b.text)
	b.shows = map[*Entry]*Button{b.password: showPassword, b.text: showText}
	login := []fyne.CanvasObject{
		NewField("Username / ID", NewInput(b.user, nil, nil)),
		NewField("Password", NewInput(b.password, nil, container.New(row{}, showPassword, b.generate)), used),
		b.mount,
	}
	secretText := []fyne.CanvasObject{
		NewField("Secret text", NewInput(b.text, nil, showText), NewText(TextCaption, "Enter adds a line · 64 KB maximum").Wrap()),
	}
	secretFile := []fyne.CanvasObject{
		NewField("Secret file", NewWell(container.New(column{}, leaf, size), b.upload), fileErr,
			NewText(TextCaption, "Save stores a copy in this vault. The original stays on your device."+uploadHint).Wrap()),
	}
	setType := func() {
		switch b.kind {
		case vault.KindText:
			b.fields.Objects = secretText
		case vault.KindFile:
			b.fields.Objects = secretFile
		default:
			b.fields.Objects = login
		}
		for i, button := range b.types {
			button.Selected = kindStyles[i].kind == b.kind
			button.Refresh()
		}
		b.fields.Refresh()
		validate()
	}
	b.section = NewSection(nil, b.head, b.remove)
	b.content.Add(b.section)
	if b.saved != nil {
		k := styleOf(b.kind)
		b.content.Add(NewField("Type", container.New(row{gap: space2}, NewIcon(k.icon, theme.ColorNameForeground), NewText(TextBody, k.name))))
	} else {
		types := container.NewGridWithColumns(len(kindStyles))
		for _, k := range kindStyles {
			button := NewButton(k.name, ButtonType, func() {
				if b.kind == k.kind {
					return
				}
				change := func() {
					a.clearReadable()
					if b.slot != 0 {
						a.cases.Transfer.CloseSlot(a.fileForm, b.slot)
					}
					b.slot, b.file, b.reading = 0, vault.FileDraft{}, false
					leaf.SetText("")
					size.SetText("File · 1 byte to 256 KB")
					fileErr.SetText("")
					b.upload.SetText("Upload file")
					b.upload.Enable()
					b.user.SetText("")
					b.Wipe()
					used.SetText("")
					if b.name.Text == vault.DefaultCredentialName(b.kind) {
						b.name.SetText(vault.DefaultCredentialName(k.kind))
						b.startName = b.name.Text
					}
					b.kind = k.kind
					setType()
				}
				if b.user.Text == "" && b.password.Text == "" && b.text.Text == "" && b.file.ID == 0 && !b.reading {
					change()
					return
				}
				a.confirmEdit("Change the type?", "What you entered for "+styleOf(b.kind).name+" is discarded.",
					"Discard and change", change)
			})
			button.Icon = k.icon
			b.types = append(b.types, button)
			types.Add(button)
		}
		b.content.Add(NewField("Type", types))
	}
	b.content.Add(NewField("Credential name", NewInput(b.name, nil, nil)))
	b.content.Add(b.fields)
	b.upload.OnTapped = func() {
		req, err := a.cases.Transfer.BeginUpload(a.ctx, a.fileForm, b.slot, b.saved)
		if err != nil {
			fileErr.SetText(uploadMessage(err, b.saved != nil || b.file.ID != 0))
			return
		}
		a.fileForm, b.slot = req.Editor, req.Slot
		b.upload.Disable()
		fileErr.SetText("")
		a.pick(a.picker.File, func(source vault.Location, err error, done func()) {
			if source == "" || err != nil || b.closed || b.slot != req.Slot {
				a.cases.Transfer.Cancel(req.ID)
				done()
				b.upload.Enable()
				if err != nil {
					fileErr.SetText(uploadMessage(err, b.saved != nil || b.file.ID != 0))
				}
				return
			}
			b.reading = true
			validate()
			screen := a.screen
			go func() {
				got, err := a.cases.Transfer.FinishUpload(a.ctx, req.ID, source)
				fyne.Do(func() {
					done()
					if a.screen != screen || b.closed || b.slot != req.Slot {
						return
					}
					b.reading = false
					b.upload.Enable()
					if err == nil {
						b.file = got
						leaf.SetText(got.Name)
						size.SetText(fileSize(got.Size))
						b.upload.SetText("Upload new file")
					} else if !errors.Is(err, context.Canceled) {
						fileErr.SetText(uploadMessage(err, b.saved != nil || b.file.ID != 0))
					}
					validate()
				})
			}()
		})
	}
	setType()
	b.refreshNames()
	return b
}

// credentialShowButton shows and hides what is typed in field, as the one secret that can be read.
func (a *App) credentialShowButton(b *credentialBlock, field *Entry) *Button {
	button := NewIconButton(iconEye, "Show", nil)
	button.OnTapped = func() {
		if !field.masked {
			a.clearReadable()
			return
		}
		a.clearReadable()
		field.masked = false
		field.remask(len(field.Text))
		button.SetIcon(iconHide, "Hide")
		b.refreshNames()
		a.hideReadable = func() {
			field.masked = true
			field.remask(len(field.Text))
			button.SetIcon(iconEye, "Show")
			b.refreshNames()
		}
		if c := fyne.CurrentApp().Driver().CanvasForObject(field); c != nil && field.Visible() {
			c.Focus(field)
		}
	}
	return button
}

// formGenerator is the one generator of a form; show moves it under the password of a block, whose status line
// it uses, and makes a password.
type formGenerator struct {
	show func(b *credentialBlock, status *Text)
}

func (a *App) newFormGenerator() *formGenerator {
	opt := vault.DefaultSettings.Generator
	if s, err := a.cases.Setting.Settings(a.ctx); err == nil {
		opt = s.Generator
	}
	preview := container.NewStack()
	errText := NewText(TextError, "").Wrap()
	length := widget.NewSlider(vault.MinGenLength, vault.MaxGenLength)
	length.Step = 1
	length.SetValue(float64(opt.Length))
	lengthLabel := NewText(TextLabel, "Length ", Span{Text: fmt.Sprint(opt.Length), Style: TextName, Color: theme.ColorNameForeground})
	upper, lower := NewChip("A–Z", opt.Upper, nil), NewChip("a–z", opt.Lower, nil)
	digits, symbols := NewChip("0–9", opt.Digits, nil), NewChip("!@#", opt.Symbols, nil)
	var current *credentialBlock
	var used *Text
	use := NewButton("Use password", ButtonDefault, func() {
		if current != nil && len(a.generated) != 0 {
			current.password.SetText(string(a.generated))
			used.SetText("Generated password set. Save to keep it.")
		}
	})
	copyButton := NewButton("Copy", ButtonText, func() {
		if len(a.generated) == 0 {
			return
		}
		n, err := a.cases.Safekeeping.CopyGenerated(a.ctx, a.generated)
		if err != nil {
			errText.SetText(message(err))
		} else {
			a.toast.Show(n)
		}
	})
	again := NewButton("New", ButtonDefault, func() {
		if current.password.Disabled() {
			return // the form is being saved, with the password it had
		}
		a.clearReadable()
		p, err := a.cases.Safekeeping.GeneratePassword(a.ctx, vault.GeneratorSettings{
			Length: int(length.Value), Upper: upper.On, Lower: lower.On, Digits: digits.On, Symbols: symbols.On,
		})
		if err != nil {
			errText.SetText(message(err))
			return
		}
		errText.SetText("")
		a.generated = p
		label := NewSecretText(p, true)
		preview.Objects = []fyne.CanvasObject{label}
		preview.Refresh()
		use.Enable()
		copyButton.Enable()
		a.hideReadable = func() {
			clear(a.generated)
			a.generated = nil
			label.SetText("")
			use.Disable()
			copyButton.Disable()
		}
	})
	length.OnChanged = func(v float64) {
		lengthLabel.SetSpans(Span{Text: "Length ", Style: TextLabel},
			Span{Text: fmt.Sprint(int(v)), Style: TextName, Color: theme.ColorNameForeground})
	}
	length.OnChangeEnded = func(float64) { again.OnTapped() }
	for _, chip := range []*Chip{upper, lower, digits, symbols} {
		chip.OnChanged = func(bool) { again.OnTapped() }
	}
	content := genSurface.around(container.New(column{gap: space3},
		NewText(TextLabel, "Generated password"), preview, errText,
		container.New(row{gap: space3, grow: length}, lengthLabel, length),
		container.New(row{gap: space2}, upper, lower, digits, symbols),
		container.New(row{gap: space2}, use, again, copyButton),
	))
	return &formGenerator{show: func(b *credentialBlock, status *Text) {
		if current != nil {
			current.mount.Objects = nil
			current.mount.Refresh()
		}
		current, used = b, status
		b.mount.Objects = []fyne.CanvasObject{content}
		again.OnTapped()
		b.page.scroll.Refresh()
	}}
}
