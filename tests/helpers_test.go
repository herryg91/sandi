// Package tests drives the real app (UI, usecases, domains, repositories, files in t.TempDir())
// through Fyne's test driver, one file per user story.
package tests

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/herryg91/sandi/internal/domain/preference"
	"github.com/herryg91/sandi/internal/domain/preference/repository/preference_repository"
	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/domain/vault/repository/vault_repository"
	"github.com/herryg91/sandi/internal/pkg/clipboard"
	"github.com/herryg91/sandi/internal/pkg/filestore"
	"github.com/herryg91/sandi/internal/ui"
	"github.com/herryg91/sandi/internal/usecase/access"
	"github.com/herryg91/sandi/internal/usecase/backup"
	"github.com/herryg91/sandi/internal/usecase/safekeeping"
	"github.com/herryg91/sandi/internal/usecase/setting"
)

const master = "test-only-not-a-real-password"

type harness struct {
	t    *testing.T
	app  *ui.App
	fa   fyne.App
	home string
}

// start runs a fresh app whose home folder, where Create saves by default, is a temp dir.
func start(t *testing.T) *harness {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home) // os.UserHomeDir reads this one on Windows
	return startIn(t, test.NewTempApp(t), home)
}

// startIn runs another app instance on the same preferences, like a second launch.
func startIn(t *testing.T, fa fyne.App, home string) *harness {
	if _, queued := fa.(*queuedTestApp); !queued {
		wrapped := &queuedTestApp{App: fa, driver: &queuedTestDriver{Driver: fa.Driver()}}
		fyne.SetCurrentApp(wrapped)
		t.Cleanup(func() {
			wrapped.driver.drain()
			fyne.SetCurrentApp(wrapped.App)
		})
		fa = wrapped
	}
	clip := clipboard.NewDesktop(fa.Clipboard())
	v := vault.New(vault_repository.New(filestore.Desktop{}))
	p := preference.New(preference_repository.New(fa.Preferences()))
	a := ui.New(fa, ui.Cases{
		Access:      access.New(v, p, clip),
		Safekeeping: safekeeping.New(v, p, clip),
		Setting:     setting.New(v),
		Backup:      backup.New(v),
		Version:     "9.8.7",
	})
	a.Start()
	return &harness{t: t, app: a, fa: fa, home: home}
}

// objects lists everything on the window and its dialogs, depth first.
func (h *harness) objects() []fyne.CanvasObject {
	h.fa.(*queuedTestApp).driver.drain()
	var out []fyne.CanvasObject
	var stack []fyne.CanvasObject
	c := h.app.Win.Canvas()
	stack = append(stack, c.Content())
	stack = append(stack, c.Overlays().List()...)
	for len(stack) > 0 {
		o := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if o == nil || !o.Visible() {
			continue // a hidden object and all it holds are not on screen
		}
		out = append(out, o)
		var kids []fyne.CanvasObject
		switch v := o.(type) {
		case *fyne.Container:
			kids = v.Objects
		case fyne.Widget:
			kids = test.WidgetRenderer(v).Objects()
		}
		for i := len(kids) - 1; i >= 0; i-- {
			stack = append(stack, kids[i])
		}
	}
	return out
}

func (h *harness) button(text string) *ui.Button {
	h.t.Helper()
	if b := h.buttons(text); len(b) > 0 {
		return b[0]
	}
	h.t.Fatalf("no button %q on screen", text)
	return nil
}

// buttons lists the visible buttons labelled text: a dialog's first, then the screen's in order.
func (h *harness) buttons(text string) []*ui.Button {
	var out []*ui.Button
	for _, o := range h.objects() {
		if b, ok := o.(*ui.Button); ok && b.Text == text && b.Visible() {
			out = append(out, b)
		}
	}
	return out
}

// lockButton is the top bar's Lock, whose text carries the auto-lock countdown: "Lock · 4:59".
func (h *harness) lockButton() *ui.Button {
	h.t.Helper()
	for _, o := range h.objects() {
		if b, ok := o.(*ui.Button); ok && strings.HasPrefix(b.Text, "Lock · ") {
			return b
		}
	}
	h.t.Fatal("no Lock button on screen")
	return nil
}

// copyPassword taps the details pane's password Copy, the last Copy on screen.
func (h *harness) copyPassword() {
	h.t.Helper()
	b := h.buttons("Copy")
	if len(b) == 0 {
		h.t.Fatal("no Copy button on screen")
	}
	test.Tap(b[len(b)-1])
}

func (h *harness) tap(text string) {
	h.t.Helper()
	test.Tap(h.button(text))
}

// entries lists the visible text fields in screen order.
func (h *harness) entries() []*ui.Entry {
	var out []*ui.Entry
	for _, o := range h.objects() {
		if e, ok := o.(*ui.Entry); ok && e.Visible() {
			out = append(out, e)
		}
	}
	return out
}

func (h *harness) check(text string) *ui.Acknowledge {
	h.t.Helper()
	for _, o := range h.objects() {
		if c, ok := o.(*ui.Acknowledge); ok && strings.HasPrefix(c.Text, text) {
			return c
		}
	}
	h.t.Fatalf("no tick box %q on screen", text)
	return nil
}

func (h *harness) chip(text string) *ui.Chip {
	h.t.Helper()
	for _, o := range h.objects() {
		if c, ok := o.(*ui.Chip); ok && c.Text == text && c.Visible() {
			return c
		}
	}
	h.t.Fatalf("no chip %q on screen", text)
	return nil
}

func (h *harness) list() *widget.List {
	h.t.Helper()
	for _, o := range h.objects() {
		if l, ok := o.(*widget.List); ok {
			return l
		}
	}
	h.t.Fatal("no entry list on screen")
	return nil
}

// shows reports whether a label or rich text on screen contains text.
func (h *harness) shows(text string) bool {
	for _, o := range h.objects() {
		switch v := o.(type) {
		case *widget.Label:
			if v.Visible() && strings.Contains(v.Text, text) {
				return true
			}
		case *ui.Text:
			if v.Visible() && strings.Contains(v.String(), text) {
				return true
			}
		}
	}
	return false
}

// waitShows waits for slow steps, such as the key derivation, that finish off the main thread.
func (h *harness) waitShows(text string) {
	h.t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for !h.shows(text) {
		if time.Now().After(deadline) {
			h.t.Fatalf("%q never appeared", text)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func (h *harness) waitTitle(title string) {
	h.t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for {
		h.fa.(*queuedTestApp).driver.drain()
		if h.app.Win.Title() == title {
			return
		}
		if time.Now().After(deadline) {
			h.t.Fatalf("the window title stayed %q, want %q", h.app.Win.Title(), title)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// title is the window title while a vault is open or locked: the app and the file name only (T37).
const title = "Sandi — Passwords.sandi"

// create makes Passwords.sandi in the home folder through the Create screen and waits for the list.
func (h *harness) create() string {
	h.t.Helper()
	h.tap("Create new vault")
	e := h.entries()
	// master password, confirm
	test.Type(e[0], master)
	test.Type(e[1], master)
	h.check("I understand").SetChecked(true)
	h.tap("Create vault")
	h.waitTitle(title)
	h.waitShows("No entries yet")
	return filepath.Join(h.home, "Passwords.sandi")
}

// add saves an entry through the form.
func (h *harness) add(name, username, password string) {
	h.t.Helper()
	h.tap("Add entry")
	e := h.entries()
	// search, title, URL, username, password, notes
	test.Type(e[1], name)
	test.Type(e[3], username)
	test.Type(e[4], password)
	h.tap("Save")
	h.waitShows(name)
}

func (h *harness) unlock(password string) {
	h.t.Helper()
	pw := h.entries()[0]
	test.Type(pw, password)
	h.tap("Unlock")
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path) // #nosec G304 -- a test vault in t.TempDir()
	if err != nil {
		t.Fatal(err)
	}
	return b
}
