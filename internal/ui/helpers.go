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

// versionText is the app's version, under Welcome and Unlock; empty, so no space, when it is not known.
func (a *App) versionText() *Text {
	if a.cases.Version == "" {
		return NewText(TextCaption, "")
	}
	return NewText(TextCaption, "Version "+a.cases.Version).Center()
}

// wipe clears the secrets of the screen being left and closes its dialog (S1, S3, S4, S5). A form
// left this way is not unsaved work: blanking its fields fires their OnChanged, which marks the
// form dirty, so dirty is cleared after. locked reads dirty before it calls wipe.
func (a *App) wipe() {
	if a.cancelBackupScreen != nil {
		a.cancelBackupScreen()
		a.cancelBackupScreen = nil
	}
	if a.closeBackupPicker != nil {
		closePicker := a.closeBackupPicker
		a.closeBackupPicker = nil
		closePicker()
	}
	for _, e := range a.secrets {
		e.SetText("")
	}
	a.secrets = nil
	a.dirty = false
	clear(a.generated)
	a.generated = nil
	if a.dialog != nil {
		a.dialog.Close()
		a.dialog = nil
	}
	if a.blink != nil {
		a.blink.Stop()
		a.blink = nil
	}
}

// locked takes the app to the unlock screen after any lock, noting unsaved work to report after the next unlock.
func (a *App) locked() {
	a.discarded = a.discarded || a.dirty || a.unsaved
	a.dirty, a.unsaved = false, false
	a.entries, a.list, a.pane, a.shown = nil, nil, nil, nil
	a.toast.Hide()
	a.Unlock()
}

// saved handles the error of a call that saves. kept is true when the change is in memory: either
// saved, or kept until the vault locks after a failed write (FR-024), with msg to tell the user.
// A conflict opens its dialog and is not kept until the user chooses (Story 6).
func (a *App) saved(err error) (msg string, kept bool) {
	if err == nil {
		return "", true
	}
	var e *apperror.Error
	if !errors.As(err, &e) {
		return apperror.Messages[apperror.VaultUnreadable], false
	}
	switch e.Code {
	case apperror.VaultChangedOnDisk:
		a.Conflict()
		return "", false
	case apperror.VaultSaveFailed, apperror.VaultNoWritePermission:
		a.unsaved = true
		return e.Msg, true
	}
	return e.Msg, false
}

// notify opens a notice the user must read, such as a save that failed.
func (a *App) notify(title, msg string) {
	a.dialog = NewNotice(a.Win, title, msg)
	a.dialog.Open()
}

// show puts a screen on the window: ground behind it, the screen padding around it, and the
// clipboard toast floating over it.
func (a *App) show(ground color.Color, content fyne.CanvasObject) {
	pad := space5
	if a.mobile {
		pad = space4
	}
	a.Win.SetContent(container.NewStack(canvas.NewRectangle(ground), container.New(inset{pad, pad, pad, pad}, content), a.toast.Layer))
}

// topBar is the unlocked screens' bar: the open vault's name, Settings, and Lock, which is
// always one click away (Story 5). On the phone Lock is an icon.
func (a *App) topBar() fyne.CanvasObject {
	dot := canvas.NewCircle(tok.key)
	name := NewText(TextName, a.name).Truncate()
	vname := container.New(row{gap: space2, grow: name}, container.New(sized{width: 8, height: 8}, dot), name)
	settings := NewButton("Settings", ButtonText, a.Settings)
	a.lock = NewButton("Lock", ButtonDefault, a.LockNow)
	a.lock.Icon = iconLock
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
func (a *App) showPane(view fyne.CanvasObject) {
	scroll := NewPage(container.New(inset{ringRoom, ringRoom, ringRoom, ringRoom}, view))
	if a.mobile || a.pane == nil {
		back := NewButton("‹ Entries", ButtonText, a.Main)
		body := container.New(inset{-ringRoom, -ringRoom, -ringRoom, -ringRoom}, scroll)
		a.show(tok.ground, container.New(column{gap: 14, grow: body}, a.topBar(), container.New(row{}, back), body))
		return
	}
	a.pane.Objects = []fyne.CanvasObject{scroll}
	a.pane.Refresh()
}
