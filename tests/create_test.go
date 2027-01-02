package tests

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2/test"
)

// Story 1: create a vault and add the first entry; nothing readable reaches the file.
func TestStory1_CreateAndAdd(t *testing.T) {
	h := start(t)
	if !h.shows("One password to remember") {
		t.Fatal("a fresh device does not open on Welcome")
	}
	path := h.create()
	h.add("GitHub", "sam@example.com", "fake-password-1")
	file := readFile(t, path)
	for _, s := range []string{"GitHub", "sam@example.com", "fake-password-1", master} {
		if bytes.Contains(file, []byte(s)) {
			t.Errorf("the vault file contains %q in plain text", s)
		}
	}
}

// Story 1 #1–#4: the create rules, each with its message.
func TestStory1_CreateRules(t *testing.T) {
	h := start(t)
	h.tap("Create new vault")
	create := h.button("Create vault")
	if !create.Disabled() {
		t.Error("Create vault is enabled before the box is ticked")
	}
	e := h.entries()
	// master password, confirm
	test.Type(e[0], "password")
	if !h.shows("Weak") {
		t.Error("the strength meter does not show Weak")
	}
	test.Type(e[1], "password")
	h.check("I understand").SetChecked(true)
	h.tap("Create vault")
	h.waitShows("Master password is too weak")

	e[0].SetText(master)
	e[1].SetText(master + "x")
	h.tap("Create vault")
	h.waitShows("Passwords do not match")

	if err := os.MkdirAll(h.defaultVaultParent(), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(h.defaultVaultParent(), "Passwords.sandi"), []byte("someone else's file"), 0o600); err != nil {
		t.Fatal(err)
	}
	e[1].SetText(master)
	h.tap("Create vault")
	h.waitShows("A file with this name already exists")
}

// Story 1 #6: a title is required.
func TestStory1_TitleRequired(t *testing.T) {
	h := start(t)
	h.create()
	h.tap("Add item")
	test.Type(h.entries()[1], "   ")
	if !h.button("Save").Disabled() {
		t.Error("an entry without a title can be saved")
	}
	test.Type(h.entries()[1], "GitHub")
	if h.button("Save").Disabled() {
		t.Error("a login with only a title cannot be saved")
	}
}

// The entry form's Show/Hide reveals the typed password; a new form always starts with dots.
func TestStory1_ShowPassword(t *testing.T) {
	h := start(t)
	h.create()
	h.tap("Add item")
	pw := h.entries()[4] // search, title, URL, username, password
	test.Type(pw, "fake-password-1")
	if !pw.Password {
		t.Fatal("the password field does not start as dots")
	}
	h.tap("Show")
	if pw.Password || len(h.buttons("Hide")) == 0 {
		t.Error("Show did not reveal the password or did not become Hide")
	}
	h.tap("Hide")
	if !pw.Password || len(h.buttons("Show")) == 0 {
		t.Error("Hide did not put the dots back")
	}
	h.tap("Show")
	h.tap("Cancel")
	h.tap("Discard")
	h.tap("Add item")
	if !h.entries()[4].Password || len(h.buttons("Hide")) != 0 {
		t.Error("a new form kept the password revealed")
	}
}
