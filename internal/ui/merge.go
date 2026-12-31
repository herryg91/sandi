package ui

import (
	"strings"

	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"

	"github.com/herryg91/sandi/internal/domain/vault"
)

// mergeItems asks which of the items to keep and shows what the merged item will hold. Another choice opens it again.
func (a *App) mergeItems(ids []vault.ID, keep vault.ID) {
	plan, err := a.cases.Tidy.PlanMerge(a.ctx, keep, ids)
	if err != nil {
		a.notify("Cannot merge items", message(err))
		return
	}
	merge := NewButton("Merge items", ButtonKey, nil)
	errText := NewText(TextError, "").Wrap()
	choices := container.New(column{gap: space2})
	var chosen *Button
	for _, id := range ids {
		item, _ := a.findSummary(id)
		choice := NewButton(item.Title, ButtonChoice, func() {
			if !merge.Disabled() {
				a.mergeItems(ids, id)
			}
		})
		choice.Sub, choice.Selected = a.folderLabel(item.Folder), id == keep
		if choice.Selected {
			chosen = choice
		}
		choices.Add(choice)
	}
	credentials := container.New(column{gap: space2})
	for _, c := range plan.Credentials {
		style := styleOf(c.Kind)
		name := NewText(TextBody, c.Name).Truncate()
		credentials.Add(container.New(row{gap: space3, grow: name}, NewIcon(style.icon, theme.ColorNameForeground), name, NewText(TextCaption, style.name)))
	}
	preview := container.New(column{gap: space3}, choices, NewField("Credentials of the merged item", credentials))
	if plan.URL != "" {
		preview.Add(NewText(TextCaption, "URL: "+plan.URL).Wrap())
	}
	if len(plan.MovedURLs) > 0 {
		preview.Add(NewText(TextCaption, "Added to the notes: "+strings.Join(plan.MovedURLs, ", ")).Wrap())
	}
	if plan.JoinNotes {
		preview.Add(NewText(TextCaption, "The notes are joined.").Wrap())
	}
	merge.OnTapped = func() {
		a.save(merge, func() (vault.SaveOutcome, error) {
			return a.cases.Tidy.MergeItems(a.ctx, keep, ids)
		}, func(out vault.SaveOutcome) {
			if a.folder != nil && *a.folder != out.Item.Folder {
				a.folder = &out.Item.Folder
			}
			a.Main()
			a.Details(out.Item.ID)
		}, errText.SetText)
	}
	a.open(NewModal(a.Win,
		NewText(TextDialogTitle, "Merge "+plural(len(ids), "item")).Wrap(),
		NewText(TextMuted, "Keep the title, URL and folder of").Wrap(),
		a.scrollBox(preview), errText,
		dialogBar(merge, NewButton("Cancel", ButtonDefault, a.closeDialog))))
	a.focusButton(chosen)
}
