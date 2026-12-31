package tests

import (
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/herryg91/sandi/internal/ui"
)

// spoken is what a screen reader finds on screen, in order.
func (h *harness) spoken() []string {
	h.objects()
	var out []string
	for _, s := range h.app.Spoken() {
		out = append(out, s.Label)
	}
	return out
}

func (h *harness) speaks(label string) bool { return slices.Contains(h.spoken(), label) }

func TestLogin_FormAndDetails(t *testing.T) {
	h := start(t)
	h.create()
	h.tap("Add item")
	if !h.button("Login").Selected || h.button("Secret Text").Selected || h.button("Secret File").Selected {
		t.Error("Login is not the type chosen at first")
	}
	e := h.entries()
	if h.app.Win.Canvas().Focused() != fyne.Focusable(e[1]) {
		t.Error("the title does not have the focus")
	}
	for _, field := range []string{"Title", "URL", "Username / ID", "Password", "Notes"} {
		if !h.shows(field) {
			t.Errorf("no field %q", field)
		}
	}
	// Show and Generate follow the password field in the visible part of the form.
	h.app.Win.Resize(fyne.NewSize(960, 1200))
	order := h.spoken()
	at := slices.IndexFunc(order, func(s string) bool { return strings.HasPrefix(s, "Password, edit field") })
	if at < 0 || at+2 >= len(order) || order[at+1] != "Show what you typed for User password" || order[at+2] != "Generate" {
		t.Errorf("after the password: %v", order)
	}
	e[1].SetText("Router")
	h.tap("Save")
	h.button("Edit")
	if !h.shows("No username") || !h.shows("No password") || h.shows("URL") {
		t.Error("missing values are not shown as missing")
	}
	h.tap("Edit")
	h.entries()[2].SetText("https://router.example")
	h.entries()[4].SetText("fake-password-1")
	h.tap("Save")
	h.button("Edit")
	if !h.shows("https://router.example") || h.shows("fake-password-1") {
		t.Error("the details miss the website or show the password")
	}
	h.tap("Edit")
	pw := h.entries()[4]
	if pw.Text != "" || !pw.Password || pw.PlaceHolder != "Leave empty to keep the current password" {
		t.Error("the form shows something of the stored password")
	}
	h.tap("Show")
	h.tap("Cancel")
	h.tap("Edit")
	if !h.entries()[4].Password {
		t.Error("the password field is not hidden again after leaving the form")
	}
	h.tap("Save")
	h.tap("Reveal")
	if !h.shows("fake-password-1") {
		t.Error("an edit with an empty field lost the password")
	}
}

// Every icon button works from the keyboard and has a name.
func TestLogin_KeyboardReachesIconButtons(t *testing.T) {
	h := start(t)
	h.create()
	h.tap("Add item")
	h.entries()[4].SetText("typed")
	show := h.button("Show")
	h.app.Win.Canvas().Focus(show)
	if !h.drawn("Show") {
		t.Error("a focused icon button does not show its name")
	}
	show.TypedKey(&fyne.KeyEvent{Name: fyne.KeySpace})
	if h.entries()[4].Password {
		t.Error("Space on Show did not show the password")
	}
	for _, o := range h.objects() {
		if b, ok := o.(*ui.Button); ok && b.AccessibilityLabel() == "" {
			t.Errorf("a button without a name at %v", b.Position())
		}
	}
}

// Rows are used again while the list is searched and scrolled: icon, name and Copy always fit the item.
func TestLogin_RecycledRows(t *testing.T) {
	h := start(t)
	h.create()
	h.app.Win.Resize(fyne.NewSize(960, 640))
	for i := range 12 {
		name := string(rune('a' + i))
		switch i % 3 {
		case 0:
			h.add(name+" login", "sam", "pw-"+name)
		case 1:
			h.draftText(name+" text", "text-"+name)
			h.waitShows(name + " text")
		default:
			h.addFile(name+" file", name+".key", []byte("file-"+name))
		}
	}
	// check compares the rows on screen with what their titles say.
	check := func(step string, atLeast int) {
		t.Helper()
		said := h.spoken()
		n := 0
		for i, s := range said {
			title, kind, row := strings.Cut(s, ", ")
			if !row || !slices.Contains([]string{"Login", "Secret Text", "Secret File"}, kind) {
				continue
			}
			n++
			next := ""
			if i+1 < len(said) {
				next = said[i+1]
			}
			want, copies := "", map[string]string{"login": "Copy password of ", "text": "Copy secret text of "}
			for word, k := range map[string]string{"login": "Login", "text": "Secret Text", "file": "Secret File"} {
				if strings.HasSuffix(title, word) {
					want = k
					if c := copies[word]; c != "" && next != c+title {
						t.Errorf("%s: after %q comes %q", step, s, next)
					}
				}
			}
			if kind != want || kind == "Secret File" && strings.HasPrefix(next, "Copy") {
				t.Errorf("%s: %q, then %q", step, s, next)
			}
		}
		if n < atLeast {
			t.Errorf("%s: %d rows are read out, want at least %d: %v", step, n, atLeast, said)
		}
	}
	check("at the top", 5)
	h.list().ScrollToBottom()
	check("at the bottom", 5)
	h.entries()[0].SetText("text")
	check("searched", 4)
	h.entries()[0].SetText("")
	h.list().ScrollToTop()
	for _, o := range h.objects() {
		if r, ok := o.(*ui.ItemRow); ok && r.AccessibilityLabel() == "b text, Secret Text" {
			for _, b := range h.buttons("Copy secret text") {
				test.Tap(b)
				break
			}
		}
	}
	if got := h.fa.Clipboard().Content(); got != "text-b" {
		t.Errorf("Copy on the first text row put %q on the clipboard", got)
	}
}

// Assistive tools are told names, types and states, never a secret, and nothing after a lock.
func TestSideLeak_Accessibility(t *testing.T) {
	h := start(t)
	h.create()
	h.tap("Add item")
	e := h.entries()
	e[1].SetText("GitHub")
	e[3].SetText("sam@example.com")
	e[4].SetText("fake-password-1")
	e[5].SetText("fake-note-5")
	h.tap("Save")
	h.waitShows("GitHub")
	h.draftText("Codes", "fake-code-2")
	h.addFile("Key", "id.key", []byte("fake-body-3"))
	secrets := []string{"fake-password-1", "fake-code-2", "fake-body-3", "typed-secret-4", "fake-note-5"}
	silent := func(step string, more ...string) {
		t.Helper()
		all := strings.Join(h.spoken(), "\n")
		for _, s := range append(secrets, more...) {
			if strings.Contains(all, s) {
				t.Errorf("%s: %q is read out", step, s)
			}
		}
	}
	for i := range 3 {
		h.list().Select(i)
		if len(h.buttons("Reveal")) > 0 {
			if !h.speaks("Hidden") {
				t.Error("a hidden secret is not read out as hidden")
			}
			h.tap("Reveal")
		}
		silent("revealed")
	}
	h.tap("Add item")
	h.app.Win.Resize(fyne.NewSize(960, 1200))
	h.entries()[4].SetText("typed-secret-4")
	silent("typed")
	if !h.speaks("Password, edit field, filled, hidden") {
		t.Errorf("the filled field reads %v", h.spoken())
	}
	h.tap("Show")
	silent("shown")
	h.tap("Generate")
	silent("generated")
	h.tap("Secret Text")
	if s := h.spoken(); !slices.Contains(s, "Change the type?") || slices.Contains(s, "Add item") {
		t.Errorf("behind a dialog the screen is still read out: %v", s)
	}
	h.tap("Discard and change")
	if !h.speaks("Secret Text, selected") || !h.speaks("Save, unavailable") {
		t.Errorf("states are missing: %v", h.spoken())
	}
	h.app.LockNow()
	silent("locked", "GitHub", "Codes", "Key", "sam@example.com", "id.key")
}
