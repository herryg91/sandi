package tests

import (
	"os"
	"strings"
	"testing"

	"fyne.io/fyne/v2/test"
)

// Story 2: the next launch opens on the last vault; a wrong password gets the one message;
// search filters; Copy puts the password on the clipboard and shows the countdown.
func TestStory2_OpenSearchCopy(t *testing.T) {
	h := start(t)
	h.create()
	h.add("GitHub", "sam@example.com", "fake-password-1")
	h.add("Mail", "sam@example.com", "fake-password-2")
	h.app.LockNow()

	again := startIn(t, h.fa, h.home)
	if again.app.Win.Title() != title || len(again.entries()) != 1 {
		t.Fatal("the second launch did not open on the last vault's unlock screen")
	}
	again.unlock("not-the-password")
	again.waitShows("Wrong master password or damaged vault file")
	again.unlock(master)
	again.waitShows("GitHub")

	test.Type(again.entries()[0], "mai")
	if l := again.list(); l.Length() != 1 {
		t.Errorf("search for mai shows %d entries", l.Length())
	}
	again.entries()[0].SetText("")
	if l := again.list(); l.Length() != 2 {
		t.Errorf("an empty search shows %d entries", l.Length())
	}

	again.list().Select(0)
	again.button("Reveal")
	if again.shows("fake-password-1") {
		t.Error("the password is shown before Reveal")
	}
	again.copyPassword()
	if got := again.fa.Clipboard().Content(); got != "fake-password-1" {
		t.Errorf("clipboard holds %q", got)
	}
	if !again.shows("Password copied. Clears in") {
		t.Error("no clipboard toast")
	}
	again.tap("Reveal")
	if !again.shows("fake-password-") {
		t.Error("Reveal did not show the password")
	}
	again.tap("Hide")
	if again.shows("fake-password-") {
		t.Error("Hide left the password on screen")
	}
	if !strings.Contains(again.app.Win.Title(), "Passwords") {
		t.Errorf("window title %q", again.app.Win.Title())
	}
}

// Story 2 #3: a flipped byte in the file gets the same message as a wrong password (FR-008).
func TestStory2_DamagedFileSameMessage(t *testing.T) {
	h := start(t)
	path := h.create()
	h.app.LockNow()
	file := readFile(t, path)
	file[len(file)-20] ^= 0x01
	if err := os.WriteFile(path, file, 0o600); err != nil {
		t.Fatal(err)
	}
	h.unlock(master)
	h.waitShows("Wrong master password or damaged vault file")
}

// The app is called Sandi: a first start shows the name as the window title and the wordmark.
func TestWelcome_ShowsSandi(t *testing.T) {
	h := start(t)
	if got := h.app.Win.Title(); got != "Sandi" {
		t.Errorf("the window title is %q", got)
	}
	if !h.shows("Sandi") {
		t.Error("Welcome does not show the Sandi wordmark")
	}
}
