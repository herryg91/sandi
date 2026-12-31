package tests

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/ui"
)

// A revealed text has room to be read, and scrolls inside its own box when it is long.
func TestSecretText_RevealHasRoom(t *testing.T) {
	h := start(t)
	h.create()
	h.draftText("Codes", strings.Repeat("line\n", 200))
	h.tap("Reveal")
	for _, o := range h.objects() {
		if l, ok := o.(*ui.SecretLines); ok {
			if got := l.Size().Height; got < 150 || got > 400 {
				t.Errorf("200 lines are shown %v units tall", got)
			}
			hide := fyne.CurrentApp().Driver().AbsolutePositionForObject(h.button("Hide"))
			if bottom := fyne.CurrentApp().Driver().AbsolutePositionForObject(l).Y + l.Size().Height; hide.Y < bottom {
				t.Errorf("Hide at %v lies over the text, which ends at %v", hide.Y, bottom)
			}
		}
	}
}

// revealed is the secret text on screen, or "" while it is hidden.
func (h *harness) revealed() string {
	for _, o := range h.objects() {
		if l, ok := o.(*ui.SecretLines); ok {
			return l.String()
		}
	}
	return ""
}

// Every sample survives paste, save, lock and copy from both places byte for byte (spec 003 SC-002).
func TestSecretText_ExactRoundTrip(t *testing.T) {
	h := start(t)
	h.create()
	samples := map[string]string{
		"windows lines": "first\r\n\tsecond\r\n\r\n  third  \r\n",
		"one space":     " ",
	}
	for _, n := range textSizes {
		samples[strings.Repeat("s", len(samples))+" bytes"] = string(textSample(n))
	}
	i := 0
	for name, sample := range samples {
		h.tap("Add item")
		h.tap("Secret Text")
		e := h.entries()
		e[1].SetText(name)
		h.fa.Clipboard().SetContent(sample)
		e[3].TypedShortcut(&fyne.ShortcutPaste{Clipboard: h.fa.Clipboard()})
		h.fa.Clipboard().SetContent("")
		h.tap("Save")
		i++
		if h.list().Length() != i {
			t.Fatalf("%s was not saved", name)
		}
	}
	h.app.LockNow()
	h.unlock(master)
	h.waitShows("windows lines")
	for i := range h.list().Length() {
		h.list().Select(i)
		var name string
		for n := range samples {
			if len(h.buttons("Edit")) > 0 && h.heading() == n {
				name = n
			}
		}
		want := samples[name]
		h.copyPassword()
		if got := h.fa.Clipboard().Content(); got != want {
			t.Errorf("%q: details copied %d bytes, want %d", name, len(got), len(want))
		}
		h.tap("Reveal")
		if got := h.revealed(); got != want {
			t.Errorf("%q: %d bytes shown, want %d", name, len(got), len(want))
		}
		h.tap("Hide")
		if h.revealed() != "" {
			t.Errorf("%q: Hide left the text on screen", name)
		}
	}
	h.fa.Clipboard().SetContent("")
	h.app.Win.Resize(fyne.NewSize(960, 1200))
	rows := h.buttons("Copy secret text")
	if len(rows) != len(samples) {
		t.Fatalf("%d rows offer Copy secret text", len(rows))
	}
	test.Tap(rows[0])
	found := false
	for _, s := range samples {
		found = found || s == h.fa.Clipboard().Content()
	}
	if !found || !h.shows("Secret text copied. Clears in") {
		t.Error("the row did not copy the whole text")
	}
}

// heading is the title in the details pane, over the name of its folder.
func (h *harness) heading() string {
	texts := []string{}
	for _, o := range h.objects() {
		if v, ok := o.(*ui.Text); ok {
			texts = append(texts, v.String())
		}
	}
	for i, s := range texts {
		if i > 0 && s == vault.NoFolder {
			return texts[i-1]
		}
	}
	return ""
}

func TestSecretText_EditorKeysAndMask(t *testing.T) {
	h := start(t)
	h.create()
	h.tap("Add item")
	h.tap("Secret Text")
	e := h.entries()
	field := e[3]
	h.app.Win.Canvas().Focus(field)
	test.Type(field, "ab")
	field.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	field.TypedKey(&fyne.KeyEvent{Name: fyne.KeyTab})
	test.Type(field, "c")
	if field.Text != "ab\n\tc" {
		t.Errorf("Enter and Tab gave %q", field.Text)
	}
	if !field.Password {
		t.Error("the editor does not start masked")
	}
	h.fa.Clipboard().SetContent("untouched")
	for _, shown := range []bool{false, true} {
		if shown {
			h.tap("Show")
		}
		if field.Password == shown {
			t.Fatalf("shown %v: the mask is wrong", shown)
		}
		field.TypedShortcut(&fyne.ShortcutSelectAll{})
		field.TypedShortcut(&fyne.ShortcutCopy{Clipboard: h.fa.Clipboard()})
		field.TypedShortcut(&fyne.ShortcutCut{Clipboard: h.fa.Clipboard()})
		if h.fa.Clipboard().Content() != "untouched" || field.Text != "ab\n\tc" {
			t.Errorf("shown %v: copy or cut worked: clipboard %q, field %q", shown, h.fa.Clipboard().Content(), field.Text)
		}
		field.TappedSecondary(&fyne.PointEvent{})
		for _, item := range []string{"Copy", "Cut", "Undo"} {
			if h.menuHas(item) {
				t.Errorf("shown %v: the menu offers %s", shown, item)
			}
		}
		h.app.Win.Canvas().Overlays().Top().Hide()
		h.app.Win.Canvas().Overlays().Remove(h.app.Win.Canvas().Overlays().Top())
	}
	h.tap("Hide")
	if !field.Password || field.Text != "ab\n\tc" {
		t.Error("Hide lost the mask or the draft")
	}
	h.tap("Cancel")
	h.tap("Discard")
	field.Undo()
	if field.Text != "" {
		t.Error("the text is still in the field after Cancel")
	}
}

// menuHas reports whether a pop-up menu on screen has an item with this label.
func (h *harness) menuHas(label string) bool {
	for _, o := range h.objects() {
		if v, ok := o.(interface{ AccessibilityLabel() string }); ok && v.AccessibilityLabel() == label {
			if _, button := o.(*ui.Button); !button {
				return true
			}
		}
	}
	return false
}

// A bad replacement keeps the draft and the stored text; an empty one keeps the text; Cancel changes nothing.
func TestSecretText_Replace(t *testing.T) {
	h := start(t)
	h.create()
	h.draftText("Codes", "DEMO-01\n")
	h.tap("Edit")
	e := h.entries()
	e[3].SetText(string(textSample(65537)))
	h.tap("Save")
	h.waitShows("Secret text can be at most 64 KB")
	if len(e[3].Text) != 65537 {
		t.Error("the refused text was cut or lost")
	}
	h.tap("Cancel")
	h.tap("Discard")
	h.copyPassword()
	if got := h.fa.Clipboard().Content(); got != "DEMO-01\n" {
		t.Errorf("a refused replacement changed the text to %q", got)
	}
	h.tap("Edit")
	h.entries()[1].SetText("Renamed")
	h.tap("Save")
	h.waitShows("Renamed")
	h.copyPassword()
	if got := h.fa.Clipboard().Content(); got != "DEMO-01\n" {
		t.Errorf("a new title changed the text to %q", got)
	}
	h.tap("Edit")
	h.entries()[3].SetText("\nDEMO-02")
	h.tap("Save")
	h.tap("Reveal")
	if h.revealed() != "\nDEMO-02" {
		t.Errorf("the replacement reads %q", h.revealed())
	}
	h.tap("Settings")
	h.tap("Cancel")
	h.list().Select(0)
	if h.revealed() != "" {
		t.Error("the text is still revealed after leaving")
	}
	h.tap("Reveal")
	h.app.LockNow()
	if h.revealed() != "" || h.shows("DEMO") {
		t.Error("the text is still on screen after a lock")
	}
}

// Icon buttons say what they do on hover and with the keyboard.
func TestSecretText_IconLabels(t *testing.T) {
	h := start(t)
	h.create()
	h.draftText("Codes", "DEMO-01")
	b := h.button("Copy secret text")
	for name, change := range map[string]struct{ on, off func() }{
		"hover": {func() { b.MouseIn(&desktop.MouseEvent{}) }, b.MouseOut},
		"focus": {b.FocusGained, b.FocusLost},
	} {
		change.on()
		if !h.drawn("Copy secret text") {
			t.Errorf("%s shows no label", name)
		}
		change.off()
		if h.drawn("Copy secret text") {
			t.Errorf("the label stays after %s", name)
		}
	}
	if s := b.MinSize(); s.Width < 44 || s.Height < 44 {
		t.Errorf("the target is %v", s)
	}
}

// What a phone keyboard hands over in one step arrives whole: emoji, tabs, no-break spaces and line breaks.
func TestSecretText_KeyboardEdits(t *testing.T) {
	h := start(t)
	h.create()
	h.tap("Add item")
	h.tap("Secret Text")
	field := h.entries()[3]
	h.app.Win.Canvas().Focus(field)
	field.Edit(0, []byte("a\tb\u00a0🗝👩‍💻"))
	field.Edit(0, []byte("\n"))
	field.Edit(1, []byte("\r\nend"))
	field.Edit(2, nil)
	if want := "a\tb\u00a0🗝👩‍💻\r\ne"; field.Text != want {
		t.Errorf("the field holds %q, want %q", field.Text, want)
	}
}

// A long text is covered instead of dotted: Fyne's dots grow with the square of its length.
func TestSecretText_LongTextIsCovered(t *testing.T) {
	h := start(t)
	h.create()
	h.tap("Add item")
	h.tap("Secret Text")
	field := h.entries()[3]
	h.app.Win.Canvas().Focus(field)
	long := strings.Repeat("a\n", 32<<10)
	h.fa.Clipboard().SetContent(long)
	field.TypedShortcut(&fyne.ShortcutPaste{Clipboard: h.fa.Clipboard()})
	if field.Visible() || field.Password || !h.shows("A long text is hidden here") {
		t.Fatal("the long text is not covered")
	}
	if h.app.Win.Canvas().Focused() == field {
		t.Error("the covered field still takes keys")
	}
	h.tap("Show")
	if !field.Visible() || field.Password || field.Text != long || h.shows("A long text is hidden here") {
		t.Fatal("Show does not give the text back")
	}
	h.tap("Hide")
	if field.Visible() {
		t.Fatal("Hide leaves the text on screen")
	}
	h.tap("Login")
	h.tap("Discard and change")
	h.tap("Secret Text")
	if !field.Visible() || !field.Password || field.Text != "" {
		t.Error("the emptied field is not an ordinary masked one")
	}
}
