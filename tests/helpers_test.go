// Package tests drives the real app (UI, usecases, domains, repositories, files in t.TempDir())
// through Fyne's test driver, one file per user story.
package tests

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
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
	"github.com/herryg91/sandi/internal/usecase/tidy"
	"github.com/herryg91/sandi/internal/usecase/transfer"
)

const master = "test-only-not-a-real-password"

type harness struct {
	t    *testing.T
	app  *ui.App
	fa   fyne.App
	home string
	pick *fakePicker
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
	return startOn(t, fa, home, filestore.Desktop{})
}

// startOn is startIn with a store that a test can make fail.
func startOn(t *testing.T, fa fyne.App, home string, store filestore.Store) *harness {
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
	v := vault.New(vault_repository.New(store, filestore.Files{}))
	// An open vault holds a locked page of memory, and Windows gives a process few of them.
	t.Cleanup(v.Lock)
	p := preference.New(preference_repository.New(fa.Preferences()))
	pick := &fakePicker{}
	a := ui.New(fa, ui.Cases{
		Access:      access.New(v, p, clip),
		Safekeeping: safekeeping.New(v, p, clip),
		Setting:     setting.New(v),
		Backup:      backup.New(v),
		Transfer:    transfer.New(v),
		Tidy:        tidy.New(v),
		Picker:      pick,
		Version:     "9.8.7",
	})
	a.Start()
	return &harness{t: t, app: a, fa: fa, home: home, pick: pick}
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

// buttons lists the visible buttons labelled text, an icon button by its accessible label: a dialog's first, then the screen's in order.
func (h *harness) buttons(text string) []*ui.Button {
	var out []*ui.Button
	for _, o := range h.objects() {
		if b, ok := o.(*ui.Button); ok && b.AccessibilityLabel() == text && b.Visible() {
			out = append(out, b)
		}
	}
	return out
}

// waitButton waits for a button that a slow step, such as reading a folder, brings on screen.
func (h *harness) waitButton(text string) {
	h.t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for len(h.buttons(text)) == 0 {
		if time.Now().After(deadline) {
			h.t.Fatalf("button %q never appeared", text)
		}
		time.Sleep(5 * time.Millisecond)
	}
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

// tap taps a button and waits for the save it may start, which runs off the main thread.
func (h *harness) tap(text string) {
	h.t.Helper()
	test.Tap(h.button(text))
	deadline := time.Now().Add(15 * time.Second)
	for len(h.buttons("Saving…")) > 0 {
		if time.Now().After(deadline) {
			h.t.Fatalf("%q is still saving", text)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// entries lists the visible text fields in screen order.
func (h *harness) entries() []*ui.Entry {
	var ordinary, notes []*ui.Entry
	for _, e := range h.rawEntries() {
		switch e.PlaceHolder {
		case "Credential name":
		case "Optional notes":
			notes = append(notes, e)
		default:
			ordinary = append(ordinary, e)
		}
	}
	return append(ordinary, notes...)
}

func (h *harness) rawEntries() []*ui.Entry {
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

// drawn reports whether a plain canvas text on screen, such as a button's hint, reads text.
func (h *harness) drawn(text string) bool {
	for _, o := range h.objects() {
		if v, ok := o.(*canvas.Text); ok && v.Text == text {
			return true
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

// create makes Passwords.sandi in the default folder through the Create screen and waits for the list.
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
	h.waitShows("No items yet")
	return filepath.Join(h.defaultVaultParent(), "Passwords.sandi")
}

func (h *harness) defaultVaultParent() string {
	if runtime.GOOS == "darwin" {
		return filepath.Join(h.home, ".sandi")
	}
	return h.home
}

// fillMaster types the master password twice and ticks the box on the Create screen.
func (h *harness) fillMaster() {
	h.t.Helper()
	e := h.entries()
	e[0].SetText(master)
	e[1].SetText(master)
	h.check("I understand").SetChecked(true)
}

// pickerButton presses a button of Fyne's own picker, which is on top.
func (h *harness) pickerButton(label string) {
	h.t.Helper()
	for _, o := range h.objects() {
		if b, ok := o.(*widget.Button); ok && b.Text == label {
			test.Tap(b)
			return
		}
	}
	h.t.Fatalf("no picker button %q", label)
}

// pickerItem opens a folder or selects a file in Fyne's own picker; name has no extension there.
func (h *harness) pickerItem(name string) {
	h.t.Helper()
	for _, o := range h.objects() {
		item, ok := o.(fyne.Tappable)
		w, isWidget := o.(fyne.Widget)
		if !ok || !isWidget {
			continue
		}
		for _, part := range test.WidgetRenderer(w).Objects() {
			if l, ok := part.(*widget.Label); ok && l.Text == name {
				item.Tapped(&fyne.PointEvent{})
				return
			}
		}
	}
	h.t.Fatalf("no %q in the picker", name)
}

// pickFolder answers Choose folder with the folder name in the one the picker opens in, or with that one.
func (h *harness) pickFolder(name string) {
	h.t.Helper()
	h.tap("Choose folder")
	if name != "" {
		h.pickerItem(name)
	}
	h.pickerButton("Open")
}

// add saves an entry through the form.
func (h *harness) add(name, username, password string) {
	h.t.Helper()
	h.tap("Add item")
	e := h.entries()
	// search, title, website, username, password, notes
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

// startV1 opens a copy of the released v1 vault, "Old.sandi" in a folder of its own, and unlocks it.
func startV1(t *testing.T, store filestore.Store) (*harness, string) {
	t.Helper()
	return startLegacy(t, store, readFile(t, "../testdata/vault-v1.sandi"), "Example Mail")
}

func startLegacy(t *testing.T, store filestore.Store, data []byte, firstTitle string) (*harness, string) {
	t.Helper()
	h := start(t)
	path := filepath.Join(h.home, "Old.sandi")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := preference.New(preference_repository.New(h.fa.Preferences())).SetLastVault(filestore.FileURI(path)); err != nil {
		t.Fatal(err)
	}
	h = startOn(t, h.fa, h.home, store)
	h.unlock(master)
	h.waitShows(firstTitle)
	return h, path
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path) // #nosec G304 -- a test vault in t.TempDir()
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// rowsOf keeps only the rows of a listing.
func rowsOf(l vault.Listing, err error) ([]vault.ItemSummary, error) { return l.Rows, err }
