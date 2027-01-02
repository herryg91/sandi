// Package ui is the Fyne interface: one file per screen. A screen reads input, makes one usecase call
// and renders the result (Principle VIII). It never sees a key or the vault file.
package ui

import (
	"context"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/mobile"
	"fyne.io/fyne/v2/widget"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/syslock"
	"github.com/herryg91/sandi/internal/usecase/access"
	"github.com/herryg91/sandi/internal/usecase/backup"
	"github.com/herryg91/sandi/internal/usecase/safekeeping"
	"github.com/herryg91/sandi/internal/usecase/setting"
	"github.com/herryg91/sandi/internal/usecase/tidy"
	"github.com/herryg91/sandi/internal/usecase/transfer"
)

// Cases is what main.go hands the UI.
type Cases struct {
	Access              access.IUsecase
	Safekeeping         safekeeping.IUsecase
	Setting             setting.IUsecase
	Backup              backup.IUsecase
	Transfer            transfer.IUsecase
	Tidy                tidy.IUsecase
	Picker              Picker // nil is the system's own
	Watcher             syslock.Watcher
	CleanupBackupShares func()
	Version             string // the app's version, such as "0.2.2", shown on Welcome and Unlock
}

// App is the one window. Its exported methods are the screens, so tests can drive them.
type App struct {
	Win                fyne.Window
	cases              Cases
	ctx                context.Context
	cancelBackupScreen context.CancelFunc
	closePicker        func()
	picker             Picker
	mobile             bool
	creating           bool
	cancelCreate       context.CancelFunc
	cancelOpen         context.CancelFunc // drops the result of a vault file that is still being read

	loc  vault.Location
	name string

	// lastFolder is the folder last picked in a desktop file picker, so the next picker opens there.
	// It lives in memory only: the preferences hold the vault location and nothing else (T32).
	lastFolder fyne.ListableURI

	// secrets are the fields and revealed texts on screen, and generated the generator's last
	// password (S4); wipe clears them when the screen goes.
	secrets []wiper
	// hideReadable hides the one secret that can be read on screen (research R10).
	hideReadable func()
	// formChanged reports whether leaving the open form loses something; nil is no form.
	formChanged func() bool
	// formSaves: the change that is being saved, or is in conflict, is the open form's own.
	formSaves bool
	generated []byte
	dialog    *Modal
	toast     *ClipboardToast
	blink     *fyne.Animation

	// unsaved: a save failed and the change lives only in memory. discarded: that or a form's edits were
	// lost to a lock, and the user is told after the next unlock (FR-022).
	unsaved, discarded bool

	// saves counts the saves still running; interrupted: a lock came during one, so nobody knows here if it was written.
	// screen changes when a screen is left and session when the vault locks, so a late result knows it is late.
	saves, screen, session int
	interrupted            bool

	// fileForm is the open form that has chosen a file and download the approved download, both by their transfer IDs.
	fileForm, download uint64
	// uncertain: a download may have left a file, which the user must be told once the app is in front; away: it is not.
	uncertain, away bool

	// listing is what the list shows for query and folder; folder nil is All items, the zero ID is No folder.
	listing     vault.Listing
	query       string
	folder      *vault.ID
	listRows    []itemListRow
	expanded    map[vault.ID]bool
	selection   map[vault.ID]bool // the items chosen to move or merge; nil is not choosing
	selecting   bool              // the list's selection is set by highlight, not by the user
	list        *widget.List
	rows        []*ItemRow // every row the list made, in use or not
	search      *Entry
	empty       *Text // what an empty list says
	bar, bottom *fyne.Container

	// shown and shownCredential are what the page is about, highlighted in the list; back leaves the page.
	shown, shownCredential *vault.ID
	back                   func()
	backLabel              string // where back leads, if not to the list
	fromItem               bool   // the credential that opens was chosen on its item's page
	pane                   *fyne.Container
	lock                   *Button // the top bar's Lock, which counts down to the idle lock

	// spoken is what assistive tools were last told is on screen.
	spoken []Spoken
	bridge bridge
}

// wiper is something on screen that holds a secret.
type wiper interface{ Wipe() }

// New builds the window and hooks the app's lifecycle; Start shows the first screen.
func New(fa fyne.App, cases Cases) *App {
	fa.Settings().SetTheme(Theme{})
	a := &App{cases: cases, ctx: context.Background(), mobile: fyne.CurrentDevice().IsMobile(), toast: NewClipboardToast()}
	a.Win = fa.NewWindow("Sandi")
	a.picker = cases.Picker
	if a.picker == nil {
		a.picker = a.systemPicker()
	}
	a.Win.SetPadded(false) // the screens pad themselves by the spacing tokens
	a.Win.Resize(fyne.NewSize(960, 640))
	if a.mobile {
		fa.Lifecycle().SetOnExitedForeground(func() {
			a.away = true
			a.cases.Access.Background(a.ctx)
		})
		fa.Lifecycle().SetOnEnteredForeground(func() {
			go secureWindow()
			if a.cases.CleanupBackupShares != nil {
				go a.cases.CleanupBackupShares()
			}
			if locked, err := a.cases.Access.Foreground(a.ctx); err == nil && locked && a.lock != nil {
				a.locked()
			}
			a.away = false
			a.remind()
		})
	}
	a.Win.SetCloseIntercept(func() {
		a.leaveForm(func() {
			if a.cancelCreate != nil {
				a.cancelCreate()
			}
			a.Win.SetCloseIntercept(nil)
			a.Win.Close()
		})
	})
	a.Win.Canvas().SetOnTypedKey(func(key *fyne.KeyEvent) {
		if key.Name == mobile.KeyBack {
			a.goBack()
		}
	})
	fa.Lifecycle().SetOnStopped(func() { _ = a.cases.Access.Lock(a.ctx, access.LockReasonQuit) })
	return a
}

// Run shows the first screen, starts the one-second tick and runs the app until it quits.
func Run(fa fyne.App, cases Cases) {
	a := New(fa, cases)
	a.Start()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	go func() {
		for range ticker.C {
			fyne.Do(a.Tick)
		}
	}()
	a.Win.ShowAndRun()
}

// Start opens on the last vault's unlock screen, or on Welcome (Story 2 #2).
func (a *App) Start() {
	v, err := a.cases.Access.Start(a.ctx)
	switch {
	case v.LastVault == nil:
		a.Welcome("")
	case v.Missing:
		a.Welcome(apperror.Messages[apperror.VaultNotFound])
	case apperror.Is(err, apperror.VaultUnreadable):
		// A cloud folder may only be offline, so the last vault stays one tap away.
		a.welcome(message(err), func() { a.openVault(*v.LastVault) })
	case err != nil:
		a.Welcome(message(err))
	default:
		a.loc, a.name = *v.LastVault, v.Name
		a.Unlock()
	}
}

// Tick runs every second on the main thread: auto-lock (research R11) and the clipboard countdown.
func (a *App) Tick() {
	ev := syslock.None
	if a.cases.Watcher != nil {
		ev = a.cases.Watcher.Poll()
	}
	if a.creating && (ev == syslock.Sleep || ev == syslock.ScreenLocked) {
		a.LockNow()
		return
	}
	if locked, err := a.cases.Access.CheckIdle(a.ctx, ev); err == nil && locked {
		a.locked()
		a.describe()
		return
	}
	a.countdown()
	a.toast.Tick()
	a.describe()
}

// LockNow is the lock button, on every unlocked screen.
func (a *App) LockNow() {
	if a.cancelCreate != nil {
		a.cancelCreate()
	}
	_ = a.cases.Access.Lock(a.ctx, access.LockReasonUser)
	a.locked()
}
