package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"github.com/herryg91/sandi/internal/domain/vault"
)

// Upgrade asks before a save that older versions of Sandi cannot open (spec 003 contracts/ui.md
// "Confirmations"). Nothing is written until the user agrees; Cancel goes back to the draft.
func (a *App) Upgrade(req vault.UpgradeRequest, done func(vault.SaveOutcome), failed func(msg string)) {
	yes := NewButton("Upgrade and save", ButtonKey, nil)
	cancel := NewButton("Cancel", ButtonDefault, nil)
	content := []fyne.CanvasObject{
		NewText(TextDialogTitle, "Upgrade this vault?").Wrap(),
		NewText(TextMuted, "This version of Sandi saves in a newer vault format. If you cancel, you can still view and copy, but not save changes.").Wrap(),
	}
	if removed := a.removedURLs(req); removed != nil {
		content = append(content, removed)
	}
	older := "Older versions of Sandi cannot open the upgraded vault."
	if req.KeepsCopy {
		older += " Sandi keeps an encrypted copy of the old vault, with everything in it."
	}
	content = append(content, NewText(TextCaption, older).Wrap())
	content = append(content, dialogBar(yes, cancel))
	cancel.OnTapped = func() {
		a.closeDialog()
		_, _ = a.cases.Safekeeping.DecideUpgrade(a.ctx, req.ID, false)
		failed("")
	}
	yes.OnTapped = func() {
		cancel.Disable()
		a.save(yes, func() (vault.SaveOutcome, error) {
			return a.cases.Safekeeping.DecideUpgrade(a.ctx, req.ID, true)
		}, func(out vault.SaveOutcome) {
			a.closeDialog()
			done(out)
		}, func(msg string) {
			a.closeDialog()
			failed(msg)
		})
	}
	a.open(NewModal(a.Win, content...))
}

// SaveElsewhere tells that the vault cannot be replaced safely where it is, and offers a new vault
// in another folder with the change in it. The vault on disk stays as it is.
func (a *App) SaveElsewhere(req vault.UpgradeRequest, done func(vault.SaveOutcome), failed func(msg string)) {
	title := "Unable to save this vault"
	texts := []string{"This location doesn't support safe saves. You can save a copy in another location. Your original vault will remain unchanged."}
	if req.To > req.From {
		title = "Unable to upgrade this vault"
		texts = []string{
			"This location doesn't support safe vault upgrades. You can save an upgraded copy in another location. Your original vault will remain unchanged.",
			"Older versions of Sandi cannot open the new copy.",
		}
	}
	decline := func() {
		_, _ = a.cases.Safekeeping.SaveAsCopy(a.ctx, req.ID, "")
		failed("")
	}
	content := []fyne.CanvasObject{NewText(TextDialogTitle, title).Wrap()}
	for _, t := range texts {
		content = append(content, NewText(TextMuted, t).Wrap())
	}
	if removed := a.removedURLs(req); removed != nil {
		content = append(content, removed)
	}
	choose := NewButton("Save as a copy", ButtonKey, func() {
		a.VaultFile("Save as a copy", "Save copy", nil, a.name, func(save *Button, _ fyne.ListableURI, _ string, loc vault.Location) {
			a.save(save, func() (vault.SaveOutcome, error) {
				return a.cases.Safekeeping.SaveAsCopy(a.ctx, req.ID, loc)
			}, func(out vault.SaveOutcome) {
				a.closeDialog()
				done(out)
			}, func(msg string) {
				a.closeDialog()
				failed(msg)
			})
		}, decline)
	})
	cancel := NewButton("Cancel", ButtonDefault, func() {
		a.closeDialog()
		decline()
	})
	content = append(content, dialogBar(choose, cancel))
	a.open(NewModal(a.Win, content...))
}

// removedURLs lists what the upgrade takes out of the URL fields; nil without any.
func (a *App) removedURLs(req vault.UpgradeRequest) fyne.CanvasObject {
	if len(req.RemovedURLs) == 0 {
		return nil
	}
	list := container.New(column{gap: space2})
	for _, removed := range req.RemovedURLs {
		list.Add(container.New(column{}, NewText(TextSmall, removed.Text).Wrap(), NewText(TextCaption, removed.Title).Wrap()))
	}
	box := container.New(upTo{height: 144}, container.NewVScroll(list))
	return NewField("Not a web address, removed from the URL field", box)
}
