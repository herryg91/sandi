package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// The name table of data-model.md "Validation".
func TestVaultStem(t *testing.T) {
	for _, tc := range []struct {
		text, stem string
		ok         bool
	}{
		{"Personal", "Personal", true},
		{"Personal.sandi", "Personal", true},
		{"Personal.SANDI.sandi", "Personal", true},
		{"  Personal .sandi .Sandi ", "Personal", true},
		{"Work.2027", "Work.2027", true},
		{"Work.sandi.2027", "Work.sandi.2027", true},
		{"Team #1 %20", "Team #1 %20", true},
		{"My  Vault 演", "My  Vault 演", true},
		{"sandi", "sandi", true},
		{"", "", false},
		{"   ", "", false},
		{".sandi", "", false},
		{" .sandi.sandi ", "", false},
		{".", ".", false},
		{"..", "..", false},
		{"...sandi", "..", false},
		{"../other", "../other", false},
		{"a/b", "a/b", false},
		{"a\x00b", "a\x00b", false},
	} {
		if stem, ok := vaultStem(tc.text); stem != tc.stem || ok != tc.ok {
			t.Errorf("%q: %q %v, want %q %v", tc.text, stem, ok, tc.stem, tc.ok)
		}
	}
}

func TestVaultNameField(t *testing.T) {
	test.NewTempApp(t)
	entry, field := vaultNameField("Passwords.sandi")
	if entry.Text != "Passwords" || entry.PlaceHolder != "Passwords" {
		t.Fatal(entry.Text)
	}
	if suffix := field.(*fyne.Container).Objects[1].(*Text).String(); suffix != ".sandi" {
		t.Fatal(suffix)
	}
	entry.SetText("Kerja.2027.SANDI.sandi")
	entry.onPaste()
	if entry.Text != "Kerja.2027" {
		t.Fatal(entry.Text)
	}
	if _, ok := mobileVaultStem("primary:wrong"); ok {
		t.Fatal("volume in a file name")
	}
}
