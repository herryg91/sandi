//go:build !ios

package tests

import (
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/herryg91/sandi/internal/ui"
)

// overlays counts the dialogs and pickers on screen.
func (h *harness) overlays() int {
	h.objects()
	return len(h.app.Win.Canvas().Overlays().List())
}

// hasText reports whether a text on screen reads exactly text.
func (h *harness) hasText(text string) bool {
	for _, o := range h.objects() {
		if v, ok := o.(*ui.Text); ok && v.String() == text {
			return true
		}
	}
	return false
}

func (h *harness) noDefaultFolder() {
	h.t.Helper()
	if _, err := os.Lstat(filepath.Join(h.home, ".sandi")); !os.IsNotExist(err) {
		h.t.Fatalf("the default folder exists before the vault is created: %v", err)
	}
}

// Story 2 #1, #2, #6: only the name is editable, and editing it opens no picker and makes no folder.
func TestMacChange_NameOnly(t *testing.T) {
	h := start(t)
	h.tap("Create new vault")
	h.tap("Change")
	name := h.rawEntries()[0]
	if name.Text != "Passwords" || name.SelectedText() != "Passwords" || h.app.Win.Canvas().Focused() != name {
		t.Fatalf("name %q, selected %q", name.Text, name.SelectedText())
	}
	if !h.hasText("~/.sandi") || !h.hasText(".sandi") || h.overlays() != 1 || len(h.buttons("Use default folder")) != 0 {
		t.Fatal("the dialog does not show the folder and the fixed extension alone")
	}
	use := h.button("Use this file")
	for _, bad := range []string{"", "  ", ".sandi", "..", "a/b", "../other"} {
		name.SetText(bad)
		if !use.Disabled() || !h.hasText(".sandi") {
			t.Errorf("%q can be confirmed", bad)
		}
		name.OnSubmitted(bad)
		if h.overlays() != 1 {
			t.Fatalf("Enter confirmed %q", bad)
		}
	}
	name.SetText("Passwords")
	name.TypedShortcut(&fyne.ShortcutSelectAll{})
	test.Type(name, "Work.sandi.2027")
	if name.Text != "Work.sandi.2027" || use.Disabled() {
		t.Fatalf("typing was changed to %q", name.Text)
	}
	name.TypedShortcut(&fyne.ShortcutSelectAll{})
	h.fa.Clipboard().SetContent(" Personal.SANDI.sandi ")
	name.TypedShortcut(&fyne.ShortcutPaste{Clipboard: h.fa.Clipboard()})
	if name.Text != "Personal" {
		t.Fatalf("pasted name %q", name.Text)
	}
	h.tap("Use this file")
	if h.overlays() != 0 || !h.hasText("~/.sandi/Personal.sandi") {
		t.Fatal("the form does not show the confirmed name")
	}
	h.noDefaultFolder()
	h.tap("Change")
	if h.rawEntries()[0].Text != "Personal" {
		t.Fatal("the dialog did not open on the confirmed name")
	}
	h.rawEntries()[0].SetText("Work.2027")
	h.rawEntries()[0].OnSubmitted("")
	if !h.hasText("~/.sandi/Work.2027.sandi") {
		t.Fatal("a dotted name lost a part")
	}
	h.noDefaultFolder()
}

// Story 2 #3, #7: the folder changes alone, and one click brings the default back with the name kept.
func TestMacChange_FolderAndDefault(t *testing.T) {
	for _, existing := range []bool{false, true} {
		h := start(t)
		folders := []string{"Documents"}
		if existing {
			folders = append(folders, ".sandi")
		}
		for _, name := range folders {
			if err := os.Mkdir(filepath.Join(h.home, name), 0o700); err != nil {
				t.Fatal(err)
			}
		}
		h.tap("Create new vault")
		h.tap("Change")
		h.rawEntries()[0].SetText("Personal")
		h.tap("Choose folder")
		h.pickerButton("Cancel")
		if h.rawEntries()[0].Text != "Personal" || !h.hasText("~/.sandi") || h.overlays() != 1 {
			t.Fatal("dismissing the picker changed the draft")
		}
		h.pickFolder("Documents")
		if h.rawEntries()[0].Text != "Personal" || !h.hasText("~/Documents") {
			t.Fatal("choosing a folder changed the name, or not the folder")
		}
		h.tap("Use this file")
		if !h.hasText("~/Documents/Personal.sandi") {
			t.Fatal("the custom path is not confirmed")
		}

		h.tap("Change")
		h.tap("Use default folder")
		if h.overlays() != 1 || !h.hasText("~/.sandi") || h.rawEntries()[0].Text != "Personal" || len(h.buttons("Use default folder")) != 0 {
			t.Fatal("Use default folder did more or less than change the folder")
		}
		h.rawEntries()[0].SetText("Dropped")
		h.tap("Cancel")
		if h.overlays() != 0 || !h.hasText("~/Documents/Personal.sandi") {
			t.Fatal("Cancel kept a part of the draft")
		}

		h.tap("Change")
		h.tap("Use default folder")
		h.tap("Use this file")
		if !h.hasText("~/.sandi/Personal.sandi") {
			t.Fatal("the default folder is not confirmed")
		}
		if !existing {
			h.noDefaultFolder()
		}
		h.fillMaster()
		h.tap("Create vault")
		h.waitShows("No items yet")
		files, err := os.ReadDir(filepath.Join(h.home, ".sandi"))
		if err != nil || len(files) != 1 || files[0].Name() != "Personal.sandi" {
			t.Fatalf("files: %v %v", files, err)
		}
		if files, err := os.ReadDir(filepath.Join(h.home, "Documents")); err != nil || len(files) != 0 {
			t.Fatalf("the folder that was not confirmed: %v %v", files, err)
		}
	}
}

// A vault in a custom folder is saved at the path that was confirmed, and leaves the default folder absent.
func TestMacChange_CustomPath(t *testing.T) {
	h := start(t)
	if err := os.Mkdir(filepath.Join(h.home, "Documents"), 0o700); err != nil {
		t.Fatal(err)
	}
	h.tap("Create new vault")
	h.tap("Change")
	h.pickFolder("Documents")
	h.rawEntries()[0].SetText("Team #1 %20")
	h.tap("Use this file")
	h.fillMaster()
	h.tap("Create vault")
	h.waitShows("No items yet")
	if _, err := os.Stat(filepath.Join(h.home, "Documents", "Team #1 %20.sandi")); err != nil {
		t.Fatal(err)
	}
	h.noDefaultFolder()
	again := startIn(t, h.fa, h.home)
	again.waitShows("~/Documents/Team #1 %20.sandi")
}
