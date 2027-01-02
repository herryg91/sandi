//go:build !ios

package ui

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/test"

	"github.com/herryg91/sandi/internal/domain/vault"
)

// heldApp keeps what a goroutine hands to the UI thread until the test lets it through.
type heldApp struct {
	fyne.App
	driver heldDriver
}

func (a *heldApp) Driver() fyne.Driver { return a.driver }

type heldDriver struct {
	fyne.Driver
	work chan func()
}

func (d heldDriver) DoFromGoroutine(fn func(), _ bool) { d.work <- fn }

// openVaultTest is Open vault in a home folder with Documents, where the picker starts, and .sandi.
type openVaultTest struct {
	t      *testing.T
	app    *App
	home   string
	work   chan func()
	opened []vault.Location
}

func newOpenVaultTest(t *testing.T) *openVaultTest {
	t.Helper()
	o := &openVaultTest{t: t, home: t.TempDir(), work: make(chan func(), 16)}
	t.Setenv("HOME", o.home)
	base := test.NewTempApp(t)
	base.Settings().SetTheme(Theme{}) // before the driver is held: a new theme hands work to it too
	held := &heldApp{App: base, driver: heldDriver{base.Driver(), o.work}}
	fyne.SetCurrentApp(held)
	t.Cleanup(func() { fyne.SetCurrentApp(base) })
	for path, data := range map[string]string{
		"Documents/Work.sandi": "w", "Documents/renamed": "r", "Documents/.hidden": "h", "Documents/Sub/Deep.sandi": "d",
		".sandi/Passwords.sandi": "p",
	} {
		full := filepath.Join(o.home, path)
		if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	documents, err := storage.ListerForURI(storage.NewFileURI(filepath.Join(o.home, "Documents")))
	if err != nil {
		t.Fatal(err)
	}
	// The bridge that is trying already starts no search for a screen reader, which hands over work of its own.
	o.app = &App{Win: base.NewWindow("Sandi"), lastFolder: documents, bridge: bridge{trying: true}}
	o.app.Win.SetContent(canvas.NewRectangle(tok.vault)) // the test canvas has no size without content
	o.app.Win.Resize(fyne.NewSize(960, 640))
	return o
}

func (o *openVaultTest) pick() {
	o.app.pickVault(func(loc vault.Location) { o.opened = append(o.opened, loc) })
}

// step lets the next listing reach the window.
func (o *openVaultTest) step() { (<-o.work)() }

func (o *openVaultTest) objects() []fyne.CanvasObject {
	top := o.app.Win.Canvas().Overlays().Top()
	if top == nil {
		return nil
	}
	return everything(top)
}

// everything lists what is visible in top, outermost first.
func everything(top fyne.CanvasObject) []fyne.CanvasObject {
	var out []fyne.CanvasObject
	stack := []fyne.CanvasObject{top}
	for len(stack) > 0 {
		x := stack[0]
		stack = stack[1:]
		if x == nil || !x.Visible() {
			continue
		}
		out = append(out, x)
		switch v := x.(type) {
		case *fyne.Container:
			stack = append(stack, v.Objects...)
		case fyne.Widget:
			stack = append(stack, test.WidgetRenderer(v).Objects()...)
		}
	}
	return out
}

func (o *openVaultTest) button(text string) *Button {
	o.t.Helper()
	for _, x := range o.objects() {
		if b, ok := x.(*Button); ok && b.AccessibilityLabel() == text {
			return b
		}
	}
	o.t.Fatalf("no button %q", text)
	return nil
}

func (o *openVaultTest) rows() []string {
	var out []string
	for _, x := range o.objects() {
		if b, ok := x.(*Button); ok && b.Style == ButtonRow {
			out = append(out, b.Text)
		}
	}
	slices.Sort(out)
	return out
}

func (o *openVaultTest) says(text string) bool {
	return slices.ContainsFunc(o.objects(), func(x fyne.CanvasObject) bool {
		v, ok := x.(*Text)
		return ok && v.String() == text
	})
}

func (o *openVaultTest) expect(where string, rows ...string) {
	o.t.Helper()
	if got := o.rows(); !o.says(where) || !slices.Equal(got, rows) {
		o.t.Fatalf("want %s with %q, got %q", where, rows, got)
	}
}

func TestOpenVault_Navigate(t *testing.T) {
	o := newOpenVaultTest(t)
	o.pick()
	o.step()
	o.expect("~/Documents", "Sub", "Work.sandi", "renamed")
	o.button("Sub").OnTapped()
	o.step()
	o.expect("~/Documents/Sub", "Deep.sandi")
	o.button("Parent folder").OnTapped()
	o.step()
	o.expect("~/Documents", "Sub", "Work.sandi", "renamed")

	before := o.app.lastFolder
	o.button("Sandi folder").OnTapped()
	o.step()
	o.expect("~/.sandi", "Passwords.sandi")
	if len(o.opened) != 0 || o.app.lastFolder != before {
		t.Fatal("the shortcut opened a file or changed where pickers start")
	}
	file := o.button("Passwords.sandi")
	file.OnTapped()
	file.OnTapped()
	want := location(storage.NewFileURI(filepath.Join(o.home, ".sandi", "Passwords.sandi")))
	if len(o.opened) != 1 || o.opened[0] != want || o.app.dialog != nil {
		t.Fatalf("opened %v, want %s once", o.opened, want)
	}
	if got := o.app.lastFolder; got == nil || filepath.Clean(got.Path()) != filepath.Join(o.home, ".sandi") {
		t.Errorf("pickers start in %v after a file was chosen", got)
	}
}

// The space key on a row does what a tap does, and works on the next folder too.
func TestOpenVault_Keyboard(t *testing.T) {
	o := newOpenVaultTest(t)
	o.pick()
	o.step()
	for _, x := range o.objects() {
		if l, ok := x.(*RowList); ok {
			l.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown}) // renamed, Sub, Work.sandi
			l.TypedKey(&fyne.KeyEvent{Name: fyne.KeySpace})
			o.step()
			o.expect("~/Documents/Sub", "Deep.sandi")
			l.Highlight(0)
			l.TypedKey(&fyne.KeyEvent{Name: fyne.KeySpace})
		}
	}
	if len(o.opened) != 1 || fileName(o.opened[0]) != "Deep.sandi" {
		t.Fatalf("opened %v", o.opened)
	}
}

// Without a usable default folder Open vault is Fyne's own picker.
func TestOpenVault_NoShortcut(t *testing.T) {
	for _, state := range []string{"missing", "file", "link", "unreadable"} {
		t.Run(state, func(t *testing.T) {
			o := newOpenVaultTest(t)
			dir := filepath.Join(o.home, ".sandi")
			if state == "unreadable" {
				if err := os.Chmod(dir, 0); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
			} else if err := os.Rename(dir, filepath.Join(o.home, "real")); err != nil {
				t.Fatal(err)
			}
			switch state {
			case "file":
				if err := os.WriteFile(dir, nil, 0o600); err != nil {
					t.Fatal(err)
				}
			case "link":
				if err := os.Symlink(filepath.Join(o.home, "real"), dir); err != nil {
					t.Fatal(err)
				}
			}
			o.pick()
			if o.app.dialog != nil || o.app.Win.Canvas().Overlays().Top() == nil {
				t.Fatal("the ordinary picker did not open")
			}
		})
	}
}

// A folder that goes away, or cannot be read, leaves the view that works and says so.
func TestOpenVault_FolderGoesAway(t *testing.T) {
	const gone = "This folder is unavailable. Choose another folder."
	o := newOpenVaultTest(t)
	o.pick()
	o.step()
	dir := filepath.Join(o.home, ".sandi")
	if err := os.Rename(dir, dir+"-moved"); err != nil {
		t.Fatal(err)
	}
	o.button("Sandi folder").OnTapped()
	o.step()
	o.expect("~/Documents", "Sub", "Work.sandi", "renamed")
	if !o.says(gone) {
		t.Fatal("no reason for the missing folder")
	}
	if err := os.Symlink(dir+"-moved", dir); err != nil {
		t.Fatal(err)
	}
	o.button("Sandi folder").OnTapped()
	o.step()
	if !o.says("~/Documents") || !o.says(gone) {
		t.Fatal("the shortcut followed a link")
	}
	sub := filepath.Join(o.home, "Documents", "Sub")
	if err := os.Chmod(sub, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(sub, 0o700) })
	o.button("Sub").OnTapped()
	o.step()
	o.expect("~/Documents", "Sub", "Work.sandi", "renamed")
	if err := os.Chmod(sub, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(sub, "Deep.sandi")); err != nil {
		t.Fatal(err)
	}
	o.button("Sub").OnTapped()
	o.step()
	o.expect("~/Documents/Sub")
	if o.says(gone) || !o.says("Nothing to open here. Use Browse… to look elsewhere.") {
		t.Fatal("an empty folder does not say that it is empty")
	}
	o.button("Browse…")
}

// Only the folder asked for last is shown, whichever listing ends first, and nothing after the dialog is gone.
func TestOpenVault_LateListings(t *testing.T) {
	o := newOpenVaultTest(t)
	o.pick()
	o.step()
	o.button("Sub").OnTapped()
	sub := <-o.work
	o.button("Sandi folder").OnTapped()
	shortcut := <-o.work
	shortcut()
	sub()
	o.expect("~/.sandi", "Passwords.sandi")

	o.button("Parent folder").OnTapped()
	late := <-o.work
	file := o.button("Passwords.sandi")
	o.button("Cancel").OnTapped()
	late()
	file.OnTapped()
	if o.app.dialog != nil || o.app.Win.Canvas().Overlays().Top() != nil || len(o.opened) != 0 {
		t.Fatal("a cancelled dialog came back or opened a file")
	}
}

// A long folder scrolls with the wheel and draws only the rows in view.
func TestOpenVault_LongFolder(t *testing.T) {
	o := newOpenVaultTest(t)
	for i := range 400 {
		if err := os.WriteFile(filepath.Join(o.home, ".sandi", "copy-"+string(rune('a'+i/26))+string(rune('a'+i%26))+".bak"), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	o.pick()
	o.step()
	o.button("Sandi folder").OnTapped()
	o.step()
	if n := len(o.rows()); n == 0 || n > 40 {
		t.Fatalf("%d rows are drawn", n)
	}
	first := o.rows()[0]
	at := fyne.CurrentApp().Driver().AbsolutePositionForObject(o.button(first)).AddXY(20, 10)
	for _, x := range o.objects() {
		if w, ok := x.(*pageWheel); ok {
			// test.Scroll leaves out the absolute position, which the real driver gives.
			w.Scrolled(&fyne.ScrollEvent{PointEvent: fyne.PointEvent{AbsolutePosition: at}, Scrolled: fyne.NewDelta(0, -3000)})
		}
	}
	if o.rows()[0] == first {
		t.Fatal("the wheel does not scroll the files")
	}
}

// Exercise the mobile dialog with a desktop folder so the callback can be
// checked without an Android device.
func TestMobileVaultFile(t *testing.T) {
	o := newOpenVaultTest(t)
	o.app.mobile = true
	var saved string
	o.app.VaultFile("Vault file", "Use this file", o.app.lastFolder, "Passwords.sandi", func(_ *Button, _ fyne.ListableURI, name string, loc vault.Location) {
		saved = name
		if fileName(loc) != name {
			t.Fatalf("inconsistent name %q and location %q", name, loc)
		}
	}, func() {})
	defer o.app.closeDialog()
	var file *Entry
	for _, obj := range o.objects() {
		if e, ok := obj.(*Entry); ok {
			file = e
			break
		}
	}
	if file == nil || file.Text != "Passwords" || !o.says(".sandi") {
		t.Fatal("missing name or fixed suffix")
	}
	use := o.button("Use this file")
	file.SetText(".sandi")
	if !use.Disabled() {
		t.Fatal("accepted an empty name")
	}
	file.SetText("Kerja.2027.SANDI.sandi")
	use.Tapped(nil)
	if saved != "Kerja.2027.sandi" {
		t.Fatal(saved)
	}
	if !file.Disabled() {
		t.Fatal("the name can change, and enable the button again, while the file is written")
	}
}
