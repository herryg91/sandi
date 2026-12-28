package tests

import (
	"testing"

	"fyne.io/fyne/v2/test"
)

// The app's version is on the two screens before a vault is open: Welcome and Unlock.
func TestVersion_WelcomeAndUnlock(t *testing.T) {
	h := start(t)
	if !h.shows("Version 9.8.7") {
		t.Error("no version on Welcome")
	}
	h.create()
	test.Tap(h.lockButton())
	h.waitShows("Forgot it?")
	if !h.shows("Version 9.8.7") {
		t.Error("no version on Unlock")
	}
}
