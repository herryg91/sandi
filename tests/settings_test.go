package tests

import "testing"

// Story 7: out-of-range values are refused with the range; a saved change is kept in the vault.
func TestStory7_Settings(t *testing.T) {
	h := start(t)
	h.create()
	h.tap("Settings")
	e := h.entries()
	// auto-lock, clipboard, length
	e[0].SetText("0")
	h.tap("Save")
	if !h.shows("must be between") {
		t.Fatal("auto-lock 0 was accepted")
	}
	e[0].SetText("1")
	e[1].SetText("10")
	h.tap("Save")
	h.tap("Settings")
	e = h.entries()
	if e[0].Text != "1" || e[1].Text != "10" {
		t.Errorf("settings after save: auto-lock %q, clipboard %q", e[0].Text, e[1].Text)
	}
}
