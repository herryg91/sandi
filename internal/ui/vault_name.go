package ui

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
)

// vaultSuffix is shown beside the editable name on macOS and Android.
const vaultSuffix = ".sandi"

// vaultStem is the part of a typed or pasted file name before the suffix, and whether a vault may have it.
func vaultStem(text string) (string, bool) {
	stem := strings.TrimSpace(text)
	for len(stem) >= len(vaultSuffix) && strings.EqualFold(stem[len(stem)-len(vaultSuffix):], vaultSuffix) {
		stem = strings.TrimSpace(stem[:len(stem)-len(vaultSuffix)])
	}
	return stem, stem != "" && stem != "." && stem != ".." && !strings.ContainsAny(stem, "/\x00")
}

// A colon separates the storage volume from the path in Android's local document IDs.
func mobileVaultStem(text string) (string, bool) {
	stem, valid := vaultStem(text)
	return stem, valid && !strings.Contains(stem, ":")
}

func vaultNameField(name string) (*Entry, fyne.CanvasObject) {
	file := NewEntry("Passwords")
	stem, _ := vaultStem(name)
	file.SetText(stem)
	file.onPaste = func() {
		if stem, _ := vaultStem(file.Text); stem != file.Text {
			file.SetText(stem)
			file.CursorColumn = len([]rune(stem))
			file.Refresh()
		}
	}
	input := NewInput(file, nil, nil)
	input.label = "File name"
	return file, container.New(row{gap: space2, grow: input}, input, NewText(TextMuted, vaultSuffix))
}
