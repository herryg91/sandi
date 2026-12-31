package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
)

// bottomBar holds the actions of a page or form, which stay in place while it scrolls.
func bottomBar(actions ...fyne.CanvasObject) fyne.CanvasObject {
	return container.New(inset{space2, ringRoom, ringRoom, ringRoom}, container.New(row{gap: space3}, actions...))
}

// dialogBar holds the answers of a dialog.
func dialogBar(answers ...fyne.CanvasObject) fyne.CanvasObject {
	return container.New(inset{top: space1}, container.New(row{gap: space3}, answers...))
}
