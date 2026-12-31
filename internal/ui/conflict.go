package ui

import (
	"strings"

	"fyne.io/fyne/v2/container"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/usecase/safekeeping"
)

// Conflict is the ConflictDialog: the file changed on another device since it was opened (Story 6).
// It names the change being held and offers three equal choices; it never merges. failure says why
// the last choice did not work, if one did not.
func (a *App) Conflict(failure string) {
	change := "Your change has not been saved."
	if p := a.cases.Safekeeping.PendingChange(); p != "" {
		change = "Your change: " + strings.ToLower(p[:1]) + p[1:] + ". Nothing has been saved yet."
	}
	choices := container.New(column{gap: space2})
	m := NewModal(a.Win,
		NewText(TextDialogTitle, "This vault was changed on another device").Wrap(),
		NewText(TextMuted, change).Wrap(),
		choices,
		NewText(TextError, failure).Wrap(),
	)
	var buttons []*Button
	for _, c := range []struct {
		label, sub string
		choice     safekeeping.ConflictChoice
	}{
		{"Reload theirs", "Discard my change", safekeeping.ConflictReloadTheirs},
		{"Keep mine", "Theirs becomes the backup", safekeeping.ConflictKeepMine},
		{"Save mine as a copy", "The original file is untouched", safekeeping.ConflictSaveCopy},
	} {
		b := NewButton(c.label, ButtonChoice, nil)
		b.Sub = c.sub
		b.OnTapped = func() {
			for _, other := range buttons {
				other.Disable()
			}
			var dropped string
			a.save(b, func() (vault.SaveOutcome, error) {
				r, err := a.cases.Safekeeping.ResolveConflict(a.ctx, c.choice)
				dropped = r.Dropped
				return r.SaveOutcome, err
			}, func(vault.SaveOutcome) {
				if !a.formSaves && a.formChanged != nil && a.formChanged() {
					a.closeDialog() // the open form is about something else, and keeps its draft
					a.reload()
				} else {
					a.Main()
				}
				if dropped != "" {
					a.notify("Their version loaded", "Your change was discarded: "+dropped)
				}
			}, a.Conflict)
		}
		buttons = append(buttons, b)
		choices.Add(b)
	}
	a.open(m)
}
