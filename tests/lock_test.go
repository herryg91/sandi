package tests

import (
	"testing"

	"fyne.io/fyne/v2/test"
)

// Story 5: the lock button clears the screen and the clipboard (T36, TestSideLeak_ClipboardCleared).
func TestSideLeak_ClipboardCleared(t *testing.T) {
	h := start(t)
	h.create()
	h.add("GitHub", "sam@example.com", "fake-password-1")
	h.list().Select(0)
	h.button("Reveal")
	h.copyPassword()
	test.Tap(h.lockButton())
	if got := h.fa.Clipboard().Content(); got != "" {
		t.Errorf("clipboard holds %q after lock", got)
	}
	if h.shows("GitHub") || h.shows("sam@example.com") {
		t.Error("entry data is still on screen after lock")
	}
	if len(h.entries()) != 1 {
		t.Error("lock did not return to the unlock screen")
	}
}

// Story 5 #5: an unsaved edit is discarded by a lock and reported after the next unlock.
func TestStory5_UnsavedEditDiscarded(t *testing.T) {
	h := start(t)
	h.create()
	h.tap("Add entry")
	test.Type(h.entries()[1], "Half-typed")
	h.app.LockNow()
	h.unlock(master)
	h.waitShows("Unsaved changes discarded")
	if h.list().Length() != 0 {
		t.Error("the discarded entry was saved")
	}
}

// A saved entry is not unsaved work: after Save and a lock, nothing is reported as discarded.
func TestStory5_SavedEditNotReportedDiscarded(t *testing.T) {
	h := start(t)
	h.create()
	h.add("GitHub", "sam@example.com", "fake-password-1")
	for range 2 {
		h.app.LockNow()
		h.unlock(master)
		h.waitShows("GitHub")
		if h.shows("Unsaved changes discarded") {
			t.Fatal("a saved entry was reported as discarded")
		}
	}
}

// Story 5 #1: the lock button is on every unlocked screen, counting down to the idle lock.
func TestStory5_LockButtonEverywhere(t *testing.T) {
	h := start(t)
	h.create()
	if got := h.lockButton().Text; got != "Lock · 5:00" {
		t.Errorf("the Lock button reads %q, want the default 5 minutes", got)
	}
	h.add("GitHub", "sam@example.com", "fake-password-1")
	h.list().Select(0)
	h.button("Reveal")
	h.lockButton()
	h.tap("Edit")
	h.lockButton()
	h.tap("Cancel")
	h.tap("Settings")
	h.lockButton()
}

// T36: quitting the app clears the clipboard too.
func TestSideLeak_ClipboardClearedOnQuit(t *testing.T) {
	h := start(t)
	h.create()
	h.add("GitHub", "sam@example.com", "fake-password-1")
	h.list().Select(0)
	h.button("Reveal")
	h.copyPassword()
	stopped, ok := h.fa.Lifecycle().(interface{ OnStopped() func() })
	if !ok {
		t.Skip("the test app cannot trigger a quit")
	}
	stopped.OnStopped()()
	if got := h.fa.Clipboard().Content(); got != "" {
		t.Errorf("clipboard holds %q after quit", got)
	}
}
