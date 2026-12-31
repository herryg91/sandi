package tests

import (
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/mobile"

	"github.com/herryg91/sandi/internal/domain/vault"
)

func TestLeaveForm_CancelOnlyAsksForChanges(t *testing.T) {
	h := start(t)
	h.create()
	for _, title := range []string{"", "Changed", ""} {
		h.tap("Add item")
		h.entries()[1].SetText("Changed")
		h.entries()[1].SetText(title)
		h.tap("Cancel")
		if title == "" {
			if h.shows("Discard changes?") {
				t.Fatal("an unchanged form asked")
			}
			continue
		}
		h.waitShows("Discard changes?")
		h.tap("Keep editing")
		if h.entries()[1].Text != title {
			t.Fatal("keeping the draft changed the title")
		}
		h.tap("Cancel")
		h.tap("Discard")
	}
}

func TestLeaveForm_BackWithAndWithoutFocusedEntry(t *testing.T) {
	for _, focused := range []bool{true, false} {
		h := start(t)
		h.create()
		h.tap("Add item")
		field := h.entries()[1]
		field.SetText("Changed")
		key := &fyne.KeyEvent{Name: mobile.KeyBack}
		if focused {
			field.TypedKey(key)
		} else {
			h.app.Win.Canvas().OnTypedKey()(key)
		}
		h.waitShows("Discard changes?")
		h.tap("Keep editing")
		if h.entries()[1].Text != "Changed" {
			t.Fatal("Back discarded the draft")
		}
		h.app.LockNow()
		h.unlock(master)
		h.waitShows("Unsaved changes discarded")
	}
}

// Back leads from a form to the list, as the button at the top does, and leaves a dialog alone.
func TestLeaveForm_BackLeadsToTheList(t *testing.T) {
	h, _ := startWith(t, login("Example", ""))
	h.list().Select(0)
	h.tap("Edit")
	back := func() { h.app.Win.Canvas().OnTypedKey()(&fyne.KeyEvent{Name: mobile.KeyBack}) }
	h.entries()[1].SetText("Changed")
	back()
	h.waitShows("Discard changes?")
	back()
	if !h.shows("Discard changes?") {
		t.Fatal("Back closed the question")
	}
	h.tap("Discard")
	h.waitShows("No item selected.")
}

// Every way out asks after a change, and not after no change or one that was undone.
func TestLeaveForm_EveryWayOut(t *testing.T) {
	bank := vault.ItemInput{Title: "Demo bank", Credentials: []vault.CredentialInput{
		{Kind: vault.KindLogin, Name: "User password"}, {Kind: vault.KindText, Name: "PIN", Text: []byte("1234")},
	}}
	h, _ := startWith(t, bank, login("Demo shop", ""))
	closed := 0
	h.app.Win.SetOnClosed(func() { closed++ })
	h.tap("Show the credentials of Demo bank")
	for _, way := range []struct {
		name string
		out  func()
		left func() bool
	}{
		{"another item", func() { h.list().Select(3) }, func() bool { return h.shows("Username / ID") }},
		{"another credential", func() { h.list().Select(2) }, func() bool { return len(h.buttons("Edit credential")) == 1 }},
		{"Add item", func() { h.tap("Add item") }, func() bool { return h.shows("Type") && h.rawEntries()[1].Text == "" }},
		{"Select", func() { h.tap("Select") }, func() bool { return h.shows("0 selected") }},
		{"Settings", func() { h.tap("Settings") }, func() bool { return h.shows("Vault file") }},
		{"closing the window", func() { h.app.Win.(*closableWindow).intercept() }, func() bool { return closed == 1 }},
	} {
		for _, state := range []string{"changed", "undone", "untouched"} {
			if way.name == "closing the window" && state != "changed" {
				continue
			}
			h.list().UnselectAll()
			h.list().Select(0)
			h.tap("Edit item")
			title := h.rawEntries()[1]
			if state != "untouched" {
				title.SetText("Changed")
			}
			if state == "undone" {
				title.SetText("Demo bank")
			}
			way.out()
			if h.shows("Discard changes?") != (state == "changed") {
				t.Fatalf("%s, %s: asked %v", way.name, state, state != "changed")
			}
			if state == "changed" {
				h.tap("Keep editing")
				if title.Text != "Changed" || !h.shows("Edit item") {
					t.Fatalf("%s: Keep editing lost the form", way.name)
				}
				h.list().UnselectAll()
				way.out()
				h.tap("Discard")
			}
			if !way.left() {
				t.Fatalf("%s, %s: the form is still there", way.name, state)
			}
			if len(h.buttons("Cancel")) > 0 {
				h.tap("Cancel")
			}
		}
	}
}

// The starting type and name do not count, and neither does an empty extra credential; a chosen file does.
func TestLeaveForm_WhatCounts(t *testing.T) {
	h := start(t)
	h.create()
	asks := func(name string, want bool, change func()) {
		t.Helper()
		h.tap("Add item")
		change()
		h.tap("Cancel")
		if h.shows("Discard changes?") != want {
			t.Errorf("%s: asked %v", name, !want)
		}
		if h.shows("Discard changes?") {
			h.tap("Discard")
		}
	}
	asks("an empty credential", false, func() { h.tap("Add credential") })
	asks("another type and back", false, func() { h.tap("Secret Text"); h.tap("Login") })
	asks("a file that is not chosen yet", false, func() { h.tap("Secret File"); h.tap("Upload file") })
	if h.pick.open != 0 {
		t.Error("the picker outlived the form")
	}
	path := filepath.Join(t.TempDir(), "sample.key")
	if err := os.WriteFile(path, []byte("sample"), 0o600); err != nil {
		t.Fatal(err)
	}
	asks("a chosen file", true, func() { h.tap("Secret File"); h.upload("Upload file", path, "sample.key") })
}
