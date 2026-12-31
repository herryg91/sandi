package tests

import (
	"testing"

	"github.com/herryg91/sandi/internal/domain/vault"
)

// Story 4: the form's generator stays closed until Generate, then starts from the vault's
// defaults; "Use password" fills the password field; Copy puts it on the clipboard with the
// countdown; no character type is refused.
func TestStory4_Generator(t *testing.T) {
	h := start(t)
	h.create()
	h.tap("Add item")
	if h.shows("Generated password") || len(h.buttons("Use password")) != 0 {
		t.Error("the generator is open before Generate")
	}
	h.tap("Generate")
	if !h.shows("Length 20") {
		t.Error("the generator did not open with the default length")
	}
	h.tap("Use password")
	pw := h.entries()[4] // search, title, URL, username, password
	if len(pw.Text) != vault.DefaultSettings.Generator.Length {
		t.Errorf("the password field holds %d characters", len(pw.Text))
	}
	if !h.shows("Generated password set") {
		t.Error("Use password did not say the password is set")
	}
	h.tap("Cancel")
	h.tap("Discard")
	if pw.Text != "" {
		t.Error("Cancel left the generated password in the field")
	}

	h.tap("Add item")
	h.tap("Generate")
	h.copyPassword() // the generator's Copy, the last on screen
	if got := h.fa.Clipboard().Content(); len(got) != vault.DefaultSettings.Generator.Length {
		t.Errorf("clipboard holds %d characters", len(got))
	}
	if !h.shows("Password copied. Clears in") {
		t.Error("no clipboard toast")
	}
	for _, c := range []string{"A–Z", "a–z", "0–9", "!@#"} {
		h.chip(c).SetOn(false)
	}
	if !h.shows("Choose at least one character type") {
		t.Error("no message with every character type off")
	}
	if !h.button("Use password").Disabled() {
		t.Error("Use password is enabled with no password")
	}
}
