package tests

import (
	"os"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/ui"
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

// The notice stays for up to 30 seconds, so it must not cover a button that the user needs next.
func TestCopy_NoticeLeavesTheButtonsFree(t *testing.T) {
	bank := login("Alpha", "")
	bank.Credentials[0].Password = []byte("Demo-1")
	bank.Credentials = append(bank.Credentials, vault.CredentialInput{Kind: vault.KindText, Name: "PIN", Text: []byte("0000")})
	h, _ := startWith(t, bank)
	free := func(where string, names ...string) {
		t.Helper()
		var notice fyne.CanvasObject
		for _, o := range h.objects() {
			if x, ok := o.(*ui.Text); ok && strings.Contains(x.String(), "Clears in") {
				notice = o
			}
		}
		if notice == nil {
			t.Fatalf("%s: no notice", where)
		}
		d := fyne.CurrentApp().Driver()
		bottom := d.AbsolutePositionForObject(notice).Y + notice.Size().Height
		for _, name := range names {
			if top := d.AbsolutePositionForObject(h.button(name)).Y; bottom > top {
				t.Errorf("%s: the notice ends at %.0f, over %q at %.0f", where, bottom, name, top)
			}
		}
	}
	h.app.Win.Resize(fyne.NewSize(960, 640))
	h.tap("Show the credentials of Alpha")
	h.list().Select(1)
	h.copyPassword()
	free("page", "Edit credential", "Delete credential", "Add item")
	h.tap("Edit credential")
	free("form", "Save", "Cancel")
}
