package tests

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/herryg91/sandi/internal/ui"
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

// A lock leaves no text or file name on screen, on the clipboard or in the widgets that showed them (spec 003 FR-011).
func TestSideLeak_LockWithTypedEntries(t *testing.T) {
	markers := []string{"fake-text-marker", "fake-file-name", "fake-draft-marker"}
	held := func(objects []fyne.CanvasObject) (found []string) {
		for _, o := range objects {
			text := ""
			switch v := o.(type) {
			case *ui.Entry:
				text = v.Text
			case *widget.Label:
				text = v.Text
			case *canvas.Text:
				text = v.Text
			}
			for _, m := range markers {
				if strings.Contains(text, m) {
					found = append(found, m)
				}
			}
		}
		return found
	}
	cases := map[string]struct {
		show func(h *harness)
		want string
		// The widget lets go of it too.
		old bool
	}{
		"revealed text": {func(h *harness) {
			h.draftText("Codes", "fake-text-marker")
			h.waitShows("Codes")
			h.tap("Reveal")
			test.Tap(h.button("Copy secret text"))
		}, "fake-text-marker", true},
		"file details": {func(h *harness) { h.addFile("Key", "fake-file-name", []byte("fake")) }, "fake-file-name", false},
		"text in the form": {func(h *harness) {
			h.tap("Add entry")
			h.tap("Secret Text")
			h.entries()[2].SetText("fake-draft-marker")
		}, "fake-draft-marker", true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			h := start(t)
			h.create()
			c.show(h)
			before := h.objects()
			if got := held(before); len(got) == 0 || got[0] != c.want {
				t.Fatalf("on screen before the lock: %v", got)
			}
			test.Tap(h.lockButton())
			if got := held(h.objects()); len(got) != 0 {
				t.Errorf("on screen after the lock: %v", got)
			}
			if got := held(before); c.old && len(got) != 0 {
				t.Errorf("the old widgets still hold %v", got)
			}
			if got := h.fa.Clipboard().Content(); got != "" {
				t.Errorf("the clipboard holds %d bytes", len(got))
			}
		})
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
