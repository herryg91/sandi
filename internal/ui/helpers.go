package ui

import (
	"errors"
	"fmt"
	"image/color"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/mobile"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/saf"
)

// message is the text the user sees for an error: the message from contracts/errors.md, without the code.
func message(err error) string {
	var e *apperror.Error
	if errors.As(err, &e) {
		return e.Msg
	}
	// Every usecase error is an apperror; anything else comes from a file picker.
	return apperror.Messages[apperror.VaultUnreadable]
}

// location turns a URI from a file picker into a vault location. A local file becomes the
// escaped file:// form the file store reads, as filestore.FileURI writes it.
func location(u fyne.URI) vault.Location {
	if u.Scheme() != "file" {
		return vault.Location(u.String())
	}
	p := filepath.ToSlash(u.Path())
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return vault.Location((&url.URL{Scheme: "file", Path: p}).String())
}

// shortPath is where a vault is, as the screens show it: the home folder becomes ~; an Android
// location reads as a file manager shows it, "Internal storage › Documents › x.sandi" (FR-003a);
// any other location shows only its name.
func shortPath(loc vault.Location) string {
	u, err := url.Parse(string(loc))
	if err != nil {
		return string(loc)
	}
	if u.Scheme == "content" {
		return saf.Readable(string(loc))
	}
	if u.Scheme != "file" {
		return path.Base(u.Path)
	}
	p := filepath.FromSlash(u.Path)
	if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(p, home+string(filepath.Separator)) {
		return "~" + p[len(home):]
	}
	return p
}

// fileName is the name of the vault file at loc, as the title and the top bar show it.
func fileName(loc vault.Location) string {
	u, err := url.Parse(string(loc))
	switch {
	case err != nil:
		return string(loc)
	case u.Scheme == "content":
		return saf.Name(string(loc))
	}
	return path.Base(u.Path)
}

// versionText is the app's version, under Welcome and Unlock; empty, so no space, when it is not known.
func (a *App) versionText() *Text {
	if a.cases.Version == "" {
		return NewText(TextCaption, "")
	}
	return NewText(TextCaption, "Version "+a.cases.Version).Center()
}

// wipe clears the previous screen's secrets and closes its dialog.
func (a *App) wipe() {
	if a.cancelCreate != nil {
		a.cancelCreate()
	}
	if a.cancelOpen != nil {
		a.cancelOpen()
		a.cancelOpen = nil
	}
	if a.cancelBackupScreen != nil {
		a.cancelBackupScreen()
		a.cancelBackupScreen = nil
	}
	if a.closePicker != nil {
		closePicker := a.closePicker
		a.closePicker = nil
		closePicker()
	}
	if a.fileForm != 0 {
		a.cases.Transfer.CloseEditor(a.fileForm)
		a.fileForm = 0
	}
	if a.download != 0 {
		a.cases.Transfer.Cancel(a.download)
		a.download = 0
	}
	a.screen++
	for _, s := range a.secrets {
		s.Wipe()
	}
	a.secrets = nil
	a.formChanged, a.formSaves = nil, false
	a.back, a.backLabel, a.fromItem = nil, "", false
	a.clearReadable()
	clear(a.generated)
	a.generated = nil
	a.closeDialog()
	if a.blink != nil {
		a.blink.Stop()
		a.blink = nil
	}
}

// locked takes the app to the unlock screen after any lock, noting unsaved work to report after the next unlock.
func (a *App) locked() {
	a.session++
	a.interrupted = a.interrupted || a.saves > 0
	a.discarded = a.discarded || a.formChanged != nil && a.formChanged() || a.unsaved
	a.saves, a.unsaved = 0, false
	a.listing, a.query, a.folder = vault.Listing{}, "", nil
	a.list, a.listRows, a.rows, a.expanded, a.selection = nil, nil, nil, nil, nil
	a.pane, a.shown, a.shownCredential = nil, nil, nil
	a.toast.Hide()
	if a.loc == "" {
		a.Start()
		return
	}
	a.Unlock()
}

// save runs a call that saves, off the UI thread, while b shows that it runs and takes no more taps.
// done follows a change that is saved, or kept in memory after a failed write (FR-024); failed follows
// anything else, with the message, or none when the user said no or a dialog says it. A save the
// user must decide on opens its dialog first, which then calls done or failed.
func (a *App) save(b *Button, run func() (vault.SaveOutcome, error), done func(vault.SaveOutcome), failed func(msg string)) {
	label, screen, session := b.Text, a.screen, a.session
	b.Disable()
	b.SetText("Saving…")
	a.saves++
	go func() {
		out, err := run()
		fyne.Do(func() {
			if a.session != session {
				return
			}
			a.saves--
			b.SetText(label)
			b.Enable()
			if a.screen != screen {
				// The user left the screen meanwhile: the result must not take them back.
				done = func(vault.SaveOutcome) {
					if a.list != nil {
						a.reload()
					}
				}
				failed = func(msg string) {
					if msg != "" {
						a.notify("Not saved", msg)
					}
				}
			}
			switch {
			case out.Upgrade != nil && out.Upgrade.Reason == vault.ReasonFormat:
				a.Upgrade(*out.Upgrade, done, failed)
			case out.Upgrade != nil:
				a.SaveElsewhere(*out.Upgrade, done, failed)
			case err == nil || out.Retained:
				a.unsaved = out.Retained
				if out.Moved != "" {
					a.loc, a.name = out.Moved, fileName(out.Moved)
					a.Win.SetTitle("Sandi — " + a.name)
				}
				done(out)
				switch {
				case out.Retained:
					a.notify("Not saved", message(err))
				case out.Moved != "":
					a.notify("Saved as a copy", "Your version is now "+a.name+". The other file is unchanged.")
				case out.Kept != "":
					a.notify("Vault upgraded", "The vault from before is kept, encrypted, as "+shortPath(out.Kept)+". Older versions of Sandi can open that copy only.")
				}
			case apperror.Is(err, apperror.VaultChangedOnDisk):
				own := a.formSaves && a.screen == screen
				failed("")
				a.formSaves = own
				a.Conflict("")
			default:
				failed(message(err))
			}
		})
	}()
}

// setEnabled lets the user change fields, or stops it while a save of what they hold runs.
func setEnabled(on bool, fields ...*Entry) {
	for _, e := range fields {
		if on {
			e.Enable()
		} else {
			e.Disable()
		}
	}
}

// open shows m in place of the dialog on screen, if any.
func (a *App) open(m *Modal) {
	a.closeDialog()
	a.dialog = m
	m.Open()
	a.describe()
}

// closeDialog closes the dialog on screen, if any.
func (a *App) closeDialog() {
	if a.dialog != nil {
		a.dialog.Close()
		a.dialog = nil
		a.describe()
	}
}

// notify opens a notice the user must read, such as a save that failed.
func (a *App) notify(title, msg string) {
	a.open(NewModal(a.Win, NewText(TextDialogTitle, title).Wrap(), NewText(TextMuted, msg).Wrap(),
		container.New(row{gap: space3}, NewButton("OK", ButtonKey, a.closeDialog))))
}

// show puts a screen on the window: ground behind it, the screen padding around it, and the
// clipboard toast floating over it.
func (a *App) show(ground color.Color, content fyne.CanvasObject) {
	pad := space5
	if a.mobile {
		pad = space4
	}
	a.Win.SetContent(container.NewStack(canvas.NewRectangle(ground), container.New(inset{pad, pad, pad, pad}, content), a.toast.Layer, a.bridge.layer()))
	a.describe()
}

// topBar is the unlocked screens' bar: the open vault's name, Settings, and Lock, which is
// always one click away (Story 5). On the phone Lock is an icon.
func (a *App) topBar() fyne.CanvasObject {
	dot := canvas.NewCircle(tok.key)
	name := NewText(TextName, a.name).Truncate()
	vname := container.New(row{gap: space2, grow: name}, container.New(sized{width: 8, height: 8}, dot), name)
	settings := NewButton("Settings", ButtonText, func() { a.leaveForm(a.Settings) })
	a.lock = NewButton("Lock", ButtonDefault, a.LockNow)
	a.lock.Icon, a.lock.said = iconLock, "Lock"
	a.countdown()
	return container.New(row{gap: space1, grow: vname}, vname, settings, a.lock)
}

// countdown shows on the Lock button the time left before the idle lock: "Lock · 4:59", or only
// "4:59" beside the icon on the phone. Any activity starts it again from the auto-lock time.
func (a *App) countdown() {
	if a.lock == nil {
		return
	}
	left := int((a.cases.Access.LockIn() + time.Second - 1) / time.Second)
	text := fmt.Sprintf("%d:%02d", left/60, left%60)
	if !a.mobile {
		text = "Lock · " + text
	}
	a.lock.SetText(text)
}

// showPane puts a view in the detail pane on desktop, or full screen with a way back on the phone.
func (a *App) showPane(view fyne.CanvasObject, bar ...fyne.CanvasObject) *Page {
	scroll := NewPage(container.New(inset{ringRoom, ringRoom, ringRoom, ringRoom}, view))
	if a.back == nil {
		a.back, a.backLabel = a.Main, "Items"
	}
	bodyWithBar := fyne.CanvasObject(scroll)
	if len(bar) != 0 {
		bodyWithBar = container.NewBorder(nil, bar[0], nil, nil, scroll)
	}
	if a.mobile || a.pane == nil {
		label := []rune(a.backLabel)
		if len(label) > 24 {
			label = append(label[:23:23], '…')
		}
		back := NewButton("‹ "+string(label), ButtonText, func() { a.leaveForm(a.back) })
		body := container.New(inset{-ringRoom, -ringRoom, -ringRoom, -ringRoom}, bodyWithBar)
		a.show(tok.ground, container.New(column{gap: 14, grow: body}, a.topBar(), container.New(row{}, back), body))
		return scroll
	}
	a.pane.Objects = []fyne.CanvasObject{bodyWithBar}
	a.pane.Refresh()
	a.describe()
	return scroll
}

// clearReadable hides what can be read on screen, before another secret is shown or the screen goes.
func (a *App) clearReadable() {
	if hide := a.hideReadable; hide != nil {
		a.hideReadable = nil
		hide()
	}
}

// confirmEdit asks before something entered is lost.
func (a *App) confirmEdit(title, note, action string, confirm func()) {
	keep := NewButton("Keep editing", ButtonDefault, a.closeDialog)
	discard := NewButton(action, ButtonDanger, func() { a.closeDialog(); confirm() })
	a.open(NewModal(a.Win, NewText(TextDialogTitle, title).Wrap(), NewText(TextMuted, note).Wrap(),
		dialogBar(discard, keep)))
}

// leaveForm goes on to next, and asks first if the open form would lose something.
func (a *App) leaveForm(next func()) {
	if a.formChanged == nil || !a.formChanged() {
		next()
		return
	}
	a.confirmEdit("Discard changes?", "What you entered is not saved yet.", "Discard", next)
}

// goBack is Back on Android: it leads where the button at the top does. A dialog waits for one of its own answers.
func (a *App) goBack() {
	if a.dialog != nil {
		return
	}
	if a.back != nil {
		a.leaveForm(a.back)
		return
	}
	if d, ok := fyne.CurrentApp().Driver().(mobile.Driver); ok {
		d.GoBack()
	}
}

// focusButton gives a button the keyboard focus, but not on a phone: there Fyne opens the on-screen keyboard for
// anything with the focus, and the next tap only closes it again.
func (a *App) focusButton(b fyne.Focusable) {
	if !a.mobile {
		a.Win.Canvas().Focus(b)
	}
}

// scrollBox lets the long part of a dialog scroll, so its title and buttons stay on screen.
func (a *App) scrollBox(content fyne.CanvasObject) fyne.CanvasObject {
	height := max(144, a.Win.Canvas().Size().Height-300)
	scroll := container.NewVScroll(container.New(inset{ringRoom, ringRoom, ringRoom, ringRoom}, content))
	return container.New(inset{-ringRoom, -ringRoom, -ringRoom, -ringRoom}, container.New(upTo{height: height}, scroll))
}

// credentialName tells credentials with the same name in one item apart by position: "Password, 2 of 3".
func credentialName(item vault.ItemSummary, c vault.CredentialSummary) string {
	at, same := 0, 0
	for _, other := range item.Credentials {
		if other.Name == c.Name {
			same++
			if other.ID == c.ID {
				at = same
			}
		}
	}
	if same < 2 {
		return c.Name
	}
	return fmt.Sprintf("%s, %d of %d", c.Name, at, same)
}

// plural is a number of things: "1 item", "2 items".
func plural(n int, thing string) string {
	if n == 1 {
		return "1 " + thing
	}
	return fmt.Sprintf("%d %ss", n, thing)
}
