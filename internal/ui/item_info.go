package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"github.com/herryg91/sandi/internal/domain/vault"
)

// itemInfo is what every page starts with: the title with the folder under it, the URL and the notes. whole, if
// set, makes the title lead to the page of the whole item. It clears v.Notes.
func (a *App) itemInfo(v vault.ItemView, whole func()) *fyne.Container {
	item := v.Summary
	icon := fyne.Resource(iconStack)
	if len(item.Credentials) == 1 {
		icon = styleOf(item.Credentials[0].Kind).icon
	}
	title := fyne.CanvasObject(NewText(TextHeading, item.Title).Wrap())
	if whole != nil {
		b := NewButton(item.Title, ButtonTitle, whole)
		b.Tail, b.said = iconNext, item.Title+", show the whole item"
		title = b
	}
	lines := container.New(column{}, title, NewText(TextCaption, a.folderLabel(item.Folder)).Truncate())
	info := container.New(column{gap: space3}, container.New(row{gap: space3, grow: lines}, NewKindTile(icon, true), lines))
	if item.URL != "" {
		info.Add(NewField("URL", NewWell(NewText(TextMono, item.URL).Wrap())))
	}
	if len(v.Notes) > 0 {
		shown := NewText(TextBody, string(v.Notes)).Wrap()
		shown.said = "Shown on screen"
		shown.lines = noteLines
		toggle := NewButton("Show all", ButtonText, nil)
		toggle.said = "Show all notes"
		toggle.OnTapped = func() {
			shown.lines, toggle.said = noteLines-shown.lines, "Show less of the notes"
			if shown.lines != 0 {
				toggle.said = "Show all notes"
				toggle.SetText("Show all")
			} else {
				toggle.SetText("Show less")
			}
			shown.Refresh()
			info.Refresh()
		}
		info.Add(NewField("Notes", container.New(notesLayout{shown: shown, toggle: toggle}, NewWell(shown, toggle))))
	}
	clear(v.Notes)
	return info
}

// noteLines is how much of long notes a page shows at first, so the credential below stays near.
const noteLines = 3

// notesLayout is around the well of the notes and shows the toggle only if they are longer than noteLines there.
type notesLayout struct {
	shown  *Text
	toggle *Button
}

func (n notesLayout) MinSize(objects []fyne.CanvasObject) fyne.Size { return objects[0].MinSize() }

func (n notesLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	limit := n.shown.lines
	n.shown.lines = 0
	lines, _ := (&textRenderer{t: n.shown}).flow(max(1, size.Width-wellSurface.pad.left-wellSurface.pad.right))
	n.shown.lines = limit
	objects[0].Resize(size)
	if hide := len(lines) <= noteLines; hide != n.toggle.Hidden {
		n.toggle.Hidden = hide
		objects[0].Refresh()
	}
}
