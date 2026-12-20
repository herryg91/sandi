package ui

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"

	"github.com/herryg91/sandi/internal/usecase/access"
)

// Create asks where the new vault goes and for the master password twice (Story 1). Change picks
// a folder and a file name, not a file, so a picker can never truncate an existing vault; an
// existing name is refused.
func (a *App) Create() {
	a.wipe()
	a.lock = nil
	a.Win.SetTitle("Sandi")
	folder := startFolder()
	name := "Passwords.sandi"
	// The whole path, wrapped: on Android it is the only place that says where the file goes (FR-003a).
	where := NewText(TextPath, "Choose a folder").Wrap()
	if folder != nil {
		if loc, err := childLocation(folder, name); err == nil {
			where.SetText(shortPath(loc))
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
	ack := NewAcknowledge("I understand that if I forget my master password, my vault ", "cannot be recovered", ".", func(on bool) {
		if on {
			create.Enable()
			return
		}
		create.Disable()
	})
	change.OnTapped = func() {
		// The folder and the file name, in a dialog of their own.
		at := NewText(TextPath, " ").Wrap()
		if folder != nil {
			at.SetText(shortPath(location(folder)))
		}
		picked := folder
		file := NewEntry("Passwords.sandi")
		file.SetText(name)
		bad := NewText(TextError, "").Wrap()
		choose := NewButton("Choose folder", ButtonText, func() {
			d := dialog.NewFolderOpen(func(u fyne.ListableURI, err error) {
				if err == nil && u == nil {
					return
				}
				// On Android the picker answers off the UI thread, and taking the folder calls Java.
				err = takeFolder(u, err)
				fyne.Do(func() {
					if err != nil {
						bad.SetText(message(err))
						return
					}
					bad.SetText("")
					picked = u
					a.lastFolder = u
					at.SetText(shortPath(location(u)))
				})
			}, a.Win)
			// On desktop the picker opens where the last one did; on Android, in the folder chosen.
			if start := a.pickerStart(); start != nil {
				d.SetLocation(start)
			} else if picked != nil {
				d.SetLocation(picked)
			}
			d.Resize(fyne.NewSize(760, 520))
			d.Show()
		})
		use := NewButton("Use this file", ButtonKey, nil)
		cancel := NewButton("Cancel", ButtonDefault, nil)
		m := NewModal(a.Win,
			NewText(TextDialogTitle, "Vault file"),
			NewField("Folder", NewWell(at, choose)),
			NewField("File name", NewInput(file, nil, nil)),
			bad,
			container.New(inset{top: space1}, container.New(row{gap: space3}, use, cancel)),
		)
		cancel.OnTapped = m.Close
		use.OnTapped = func() {
			n := strings.TrimSpace(file.Text)
			if picked == nil || n == "" {
				return
			}
			if !strings.Contains(n, ".") {
				n += ".sandi"
			}
			loc, err := childLocation(picked, n)
			if err != nil {
				bad.SetText(message(err))
				return
			}
			folder, name = picked, n
			where.SetText(shortPath(loc))
			m.Close()
		}
		a.dialog = m
		m.Open()
	}
	create.OnTapped = func() {
		if folder == nil {
			errL.SetText("Choose where to save the vault")
			return
		}
		target, err := childLocation(folder, name)
		if err != nil {
			errL.SetText(message(err))
			return
		}
		in := access.CreateVaultInput{Location: target, Master: []byte(master.Text), Confirm: []byte(confirm.Text), Acknowledged: ack.Checked}
		create.Disable()
		create.SetText("Creating…")
		errL.SetText("")
		// The key derivation takes a moment; keep the window responsive.
		go func() {
			err := a.cases.Access.CreateVault(a.ctx, in)
			clear(in.Master)
			clear(in.Confirm)
			fyne.Do(func() {
				create.SetText("Create vault")
				create.Enable()
				if err != nil {
					errL.SetText(message(err))
					return
				}
				a.loc, a.name = in.Location, name
				a.Main()
			})
		}()
	}
	back := NewButton("‹ Back", ButtonText, a.Start)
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
