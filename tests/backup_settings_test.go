package tests

import (
	"testing"

	"fyne.io/fyne/v2/test"
)

func TestBackupSettingsDraft(t *testing.T) {
	h := start(t)
	h.create()
	h.tap("Settings")
	input := h.entries()[0]
	original := input.Text
	input.SetText("11")
	h.tap("Save backup as…")
	if !h.shows("Save or discard pending edits first.") || input.Text != "11" {
		t.Fatal("backup accepted or discarded the draft")
	}
	input.SetText(original)
	test.Tap(h.chip("A–Z"))
	h.tap("Save backup as…")
	if !h.shows("Save or discard pending edits first.") {
		t.Fatal("backup accepted the unsaved generator toggle")
	}
	test.Tap(h.chip("A–Z"))
	h.tap("Save backup as…")
	if !h.shows("Save Sandi-") {
		t.Fatal("reverting the draft did not open the backup picker")
	}
}
