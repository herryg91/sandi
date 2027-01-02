package ui

import (
	"context"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/usecase/access"
)

// Create asks where the new vault goes and for the master password twice (Story 1). Change picks
// a folder and a file name, not a file, so a picker can never truncate an existing vault; an
// existing name is refused.
func (a *App) Create() {
	a.wipe()
	a.lock = nil
	a.Win.SetTitle("Sandi")
	parent := newVaultParent()
	name := "Passwords.sandi"
	var target vault.Location
	// The whole path, wrapped: on Android it is the only place that says where the file goes (FR-003a).
	where := NewText(TextPath, "Choose a folder").Wrap()
	if parent != nil {
		if uri, err := storage.Child(parent, name); err == nil {
			target = location(uri)
			where.SetText(shortPath(target))
		}
	}
	change := NewButton("Change", ButtonText, nil)
	master := NewPasswordEntry("")
	confirm := NewPasswordEntry("")
	a.secrets = append(a.secrets, master, confirm)
	meter := NewStrengthMeter()
	master.OnChanged = func(s string) {
		b := []byte(s)
		meter.Set(a.cases.Access.MasterPasswordStrength(b), s == "")
		clear(b)
	}
	errL := NewText(TextError, "").Wrap()
	create := NewButton("Create vault", ButtonKey, nil)
	create.Disable()
	back := NewButton("‹ Back", ButtonText, a.Start)
	ack := NewAcknowledge("I understand that if I forget my master password, my vault ", "cannot be recovered", ".", func(on bool) {
		if on && !a.creating {
			create.Enable()
			return
		}
		create.Disable()
	})
	change.OnTapped = func() {
		if a.creating {
			return
		}
		a.changeNewVault(parent, name, func(picked fyne.URI, n string, loc vault.Location) {
			parent, name, target = picked, n, loc
			where.SetText(shortPath(loc))
			errL.SetText("")
		})
	}
	create.OnTapped = func() {
		if a.creating || !ack.Checked {
			return
		}
		if target == "" {
			errL.SetText("Choose where to save the vault")
			return
		}
		in := access.CreateVaultInput{Location: target, Master: []byte(master.Text), Confirm: []byte(confirm.Text), Acknowledged: ack.Checked}
		request, cancel := context.WithCancel(a.ctx)
		a.cancelCreate = cancel
		a.creating = true
		selectedName, screen, session := name, a.screen, a.session
		create.Disable()
		back.Disable()
		change.Disable()
		create.SetText("Creating…")
		errL.SetText("")
		// The key derivation takes a moment; keep the window responsive.
		go func() {
			err := a.cases.Access.CreateVault(request, in)
			cancel()
			clear(in.Master)
			clear(in.Confirm)
			fyne.Do(func() {
				a.cancelCreate = nil
				a.creating = false
				if a.screen != screen || a.session != session {
					// Locked just after the vault was made: Unlock is on screen, and opens this one.
					if err == nil && a.screen == screen+1 && a.session == session+1 {
						a.loc, a.name = in.Location, selectedName
						a.Unlock()
					}
					return
				}
				create.SetText("Create vault")
				if ack.Checked {
					create.Enable()
				}
				back.Enable()
				change.Enable()
				if err != nil {
					errL.SetText(message(err))
					return
				}
				a.loc, a.name = in.Location, selectedName
				a.Main()
			})
		}()
	}
	card := cardSurface.around(container.New(column{gap: space4},
		NewText(TextTitle, "Create a vault"),
		NewField("Vault file", NewWell(where, change)),
		NewField("Master password", NewInput(master, nil, nil), meter.Box),
		NewField("Confirm master password", NewInput(confirm, nil, nil)),
		ack,
		create,
		errL,
	))
	page := container.New(column{gap: space2}, container.New(row{}, back), card)
	a.show(tok.vault, NewPage(container.New(capped{width: 440, middle: true}, page)))
	a.Win.Canvas().Focus(master)
}

// VaultFile asks for a folder and a file name in a dialog of its own, for a vault that does not
// exist yet: a new one, or a copy elsewhere. It stays open after use, which closes it.
func (a *App) VaultFile(title, action string, folder fyne.ListableURI, name string,
	use func(b *Button, folder fyne.ListableURI, name string, loc vault.Location), cancelled func(),
) {
	at := NewText(TextPath, "No folder chosen").Wrap()
	if folder != nil {
		at.SetText(shortPath(location(folder)))
	}
	var file *Entry
	var field fyne.CanvasObject
	if a.mobile {
		file, field = vaultNameField(name)
	} else {
		file = NewEntry("Passwords.sandi")
		file.SetText(name)
		field = NewInput(file, nil, nil)
	}
	bad := NewText(TextError, "").Wrap()
	ok := NewButton(action, ButtonKey, nil)
	var modal *Modal
	if a.mobile {
		file.OnChanged = func(text string) {
			stem, valid := mobileVaultStem(text)
			bad.SetText("")
			if stem != "" && !valid {
				bad.SetText("This name can’t be used. Choose another name.")
			}
			if valid && folder != nil {
				ok.Enable()
			} else {
				ok.Disable()
			}
		}
		file.OnChanged(file.Text)
	}
	choose := NewButton("Choose folder", ButtonText, func() {
		d := dialog.NewFolderOpen(func(u fyne.ListableURI, err error) {
			if err == nil && u == nil {
				return
			}
			// Taking a Drive folder can wait for the network, and Android's activity callback must not.
			go func() {
				err := takeFolder(u, err)
				fyne.Do(func() {
					if a.dialog != modal || file.Disabled() {
						return
					}
					if err != nil {
						bad.SetText(message(err))
						return
					}
					bad.SetText("")
					folder = u
					a.lastFolder = u
					at.SetText(shortPath(location(u)))
					if file.OnChanged != nil {
						file.OnChanged(file.Text)
					}
				})
			}()
		}, a.Win)
		// On desktop the picker opens where the last one did; on Android, in the folder chosen.
		if start := a.pickerStart(); start != nil {
			d.SetLocation(start)
		} else if folder != nil {
			d.SetLocation(folder)
		}
		d.Resize(fyne.NewSize(760, 520))
		a.closePicker = d.Hide
		d.Show()
	})
	cancel := NewButton("Cancel", ButtonDefault, func() {
		a.closeDialog()
		cancelled()
	})
	ok.OnTapped = func() {
		n := strings.TrimSpace(file.Text)
		if folder == nil || n == "" {
			bad.SetText("Choose a folder and a file name")
			return
		}
		if a.mobile {
			stem, valid := mobileVaultStem(n)
			if !valid {
				bad.SetText("This name can’t be used. Choose another name.")
				return
			}
			n = stem + vaultSuffix
		} else if !strings.Contains(n, ".") {
			n += ".sandi"
		}
		loc, err := childLocation(folder, n)
		if err != nil {
			bad.SetText(message(err))
			return
		}
		// use may write the file, and nothing here can stop that. An edit of the name would enable ok again.
		file.Disable()
		cancel.Disable()
		choose.Disable()
		use(ok, folder, n, loc)
	}
	modal = NewModal(a.Win,
		NewText(TextDialogTitle, title),
		NewField("Folder", NewWell(at, choose)),
		NewField("File name", field),
		bad,
		container.New(inset{top: space1}, container.New(row{gap: space3}, ok, cancel)),
	)
	a.open(modal)
}
