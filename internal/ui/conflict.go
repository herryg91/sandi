package ui

import (
	"net/url"
	"path"
	"strings"

	"fyne.io/fyne/v2/container"

	"github.com/herryg91/onepass/internal/usecase/safekeeping"
)

// Conflict is the ConflictDialog: the file changed on another device since it was opened (Story 6).
// It names the change being held and offers three equal choices; it never merges.
func (a *App) Conflict() {
	errL := NewText(TextError, "").Wrap()
	change := "Your change has not been saved."
	if p := a.cases.Safekeeping.PendingChange(); p != "" {
		change = "Your change: " + strings.ToLower(p[:1]) + p[1:] + ". Nothing has been saved yet."
	}
	choices := container.New(column{gap: space2})
	m := NewModal(a.Win,
		NewText(TextDialogTitle, "This vault was changed on another device").Wrap(),
		NewText(TextMuted, change).Wrap(),
		choices,
		errL,
	)
	for _, c := range []struct {
		label, sub string
		choice     safekeeping.ConflictChoice
	}{
		{"Reload theirs", "Discard my change", safekeeping.ConflictReloadTheirs},
		{"Keep mine", "Theirs becomes the backup", safekeeping.ConflictKeepMine},
		{"Save mine as a copy", "The original file is untouched", safekeeping.ConflictSaveCopy},
	} {
		b := NewButton(c.label, ButtonChoice, func() {
			r, err := a.cases.Safekeeping.ResolveConflict(a.ctx, c.choice)
			if err != nil {
				errL.SetText(message(err))
				return
			}
			a.unsaved = false
			m.Close()
			a.dialog = nil
			if r.Copy != nil {
				a.loc = *r.Copy
				if u, err := url.Parse(string(*r.Copy)); err == nil {
					a.name = path.Base(u.Path)
				}
			}
			a.Main()
			switch {
			case r.Dropped != "":
				a.notify("Their version loaded", "Your change was discarded: "+r.Dropped)
			case r.Copy != nil:
				a.notify("Saved as a copy", "Your version is now "+a.name+". The other file is unchanged.")
			}
		})
		b.Sub = c.sub
		choices.Add(b)
	}
	a.dialog = m
	m.Open()
}
