package tests

import (
	"bytes"
	"log"
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2/test"
)

// fixtureSecrets are the values a session types; none may leave through logs or the title.
var fixtureSecrets = []string{
	"GitHub", "sam@example.com", "fake-password-1", "fake recovery note", master,
	"fake-text-marker", "fake-file-name", "fake-file-body",
	"fake-pin-marker", "sample-credential-name", "sample-folder-name",
}

// session walks through create, add, reveal, copy, edit, generate, settings, lock and unlock,
// calling check after every step.
func session(h *harness, check func(step string)) {
	h.create()
	check("create")
	h.tap("Add item")
	e := h.entries()
	// search, title, URL, username, password, notes
	test.Type(e[1], "GitHub")
	test.Type(e[3], "sam@example.com")
	test.Type(e[4], "fake-password-1")
	test.Type(e[5], "fake recovery note")
	h.tap("No folder")
	h.tap("New folder")
	h.entries()[0].SetText("sample-folder-name")
	h.tap("Create folder")
	h.tap("Save")
	h.waitShows("GitHub")
	check("add")
	h.tap("Reveal")
	check("reveal")
	h.copyPassword()
	check("copy")
	h.tap("Edit")
	h.tap("Generate")
	h.tap("Use password")
	h.tap("Cancel")
	h.tap("Discard")
	check("generate")
	h.tap("Add credential")
	h.tap("Secret Text")
	for _, field := range h.rawEntries() {
		if field.PlaceHolder == "Credential name" {
			field.SetText("sample-credential-name")
		}
	}
	h.entries()[1].SetText("fake-pin-marker")
	h.tap("Save")
	h.tap("Reveal")
	if h.shows("fake-password-1") {
		h.t.Fatal("revealing the PIN exposed a second credential")
	}
	check("multi-credential reveal")
	h.draftText("Codes", "fake-text-marker\n")
	h.waitShows("Codes")
	h.tap("Reveal")
	check("secret text")
	h.addFile("Key", "fake-file-name.key", []byte("fake-file-body"))
	check("secret file")
	out := h.t.TempDir()
	h.tap("Download")
	h.approve(out)
	h.tap("Download")
	h.waitShows("File downloaded")
	h.tap("OK")
	check("download")
	h.tap("Settings")
	h.tap("Cancel")
	check("settings")
	test.Tap(h.lockButton())
	check("lock")
	h.unlock("wrong-guess")
	h.waitShows("Wrong master password")
	h.unlock(master)
	h.waitShows("GitHub")
	check("unlock")
}

// T30: nothing the user typed or saved reaches stdout, stderr or the log.
func TestSideLeak_Logs(t *testing.T) {
	out, err := os.Create(filepath.Join(t.TempDir(), "output.txt"))
	if err != nil {
		t.Fatal(err)
	}
	stdout, stderr, logOut := os.Stdout, os.Stderr, log.Writer()
	restore := func() error {
		os.Stdout, os.Stderr = stdout, stderr
		log.SetOutput(logOut)
		return out.Close()
	}
	// A failed step stops the test early: put the outputs back and close the file anyway, or
	// Windows cannot remove the temp dir while the file is still open.
	t.Cleanup(func() { _ = restore() })
	os.Stdout, os.Stderr = out, out
	log.SetOutput(out)
	h := start(t)
	session(h, func(string) {})
	if err := restore(); err != nil {
		t.Fatal(err)
	}
	written := readFile(t, out.Name())
	for _, s := range fixtureSecrets {
		if bytes.Contains(written, []byte(s)) {
			t.Errorf("%q was written to stdout, stderr or the log", s)
		}
	}
}

// T37: the window title is only "Sandi", or "Sandi — " and the vault's file name, on every screen.
func TestSideLeak_WindowTitle(t *testing.T) {
	h := start(t)
	session(h, func(step string) {
		if got := h.app.Win.Title(); got != "Sandi" && got != title {
			t.Errorf("after %s the window title is %q", step, got)
		}
	})
}

// Nothing a session handles is on disk in the clear, but for the copy that the user asked for.
func TestSideLeak_Disk(t *testing.T) {
	h := start(t)
	clean := func(step string) {
		_ = filepath.WalkDir(h.home, func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			data := readFile(t, p)
			for _, s := range fixtureSecrets {
				if bytes.Contains(data, []byte(s)) {
					t.Errorf("%s: %s holds %q", step, filepath.Base(p), s)
				}
			}
			return nil
		})
	}
	session(h, clean)
}
