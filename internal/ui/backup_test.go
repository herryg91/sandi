package ui

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
)

type backupTestApp struct {
	fyne.App
	driver *backupTestDriver
}

func (a backupTestApp) Driver() fyne.Driver { return a.driver }

type backupTestDriver struct {
	fyne.Driver
	render chan func()
}

func (d *backupTestDriver) DoFromGoroutine(f func(), _ bool) { d.render <- f }

type screenBackupActions struct {
	cancelled   []uint64
	began       int
	saving      chan vault.Location
	sharing     chan context.Context
	saveResult  chan error
	shareResult chan error
}

func (f *screenBackupActions) BeginLocal(context.Context, bool) (vault.BackupRequest, error) {
	f.began++
	return vault.BackupRequest{ID: uint64(f.began), Name: "Sandi-2026-12-19-1504.sandi"}, nil
}
func (f *screenBackupActions) Cancel(id uint64) { f.cancelled = append(f.cancelled, id) }
func (f *screenBackupActions) SaveLocal(_ context.Context, _ uint64, folder vault.Location) (vault.Location, error) {
	f.saving <- folder
	return folder + "/copied.sandi", <-f.saveResult
}
func (f *screenBackupActions) Share(ctx context.Context, _ bool) error {
	f.sharing <- ctx
	return <-f.shareResult
}

func takeBackupEvent[T any](t *testing.T, events <-chan T) T {
	t.Helper()
	select {
	case event := <-events:
		return event
	case <-time.After(5 * time.Second):
		t.Fatal("backup event did not arrive")
		var zero T
		return zero
	}
}

func TestMobileBackupSectionLifecycle(t *testing.T) {
	base := test.NewTempApp(t)
	driver := &backupTestDriver{Driver: base.Driver(), render: make(chan func(), 8)}
	fyne.SetCurrentApp(backupTestApp{App: base, driver: driver})
	t.Cleanup(func() { fyne.SetCurrentApp(base) })
	for _, tc := range []struct {
		scenario string
		shareErr error
		lock     bool
	}{
		{scenario: "local cancellation and retry"},
		{scenario: "no receiver", shareErr: apperror.New(apperror.BackupShareUnavailable, "")},
		{scenario: "cancelled share", shareErr: context.Canceled},
		{scenario: "receiver handoff"},
		{scenario: "lock while chooser pending", lock: true},
	} {
		t.Run(tc.scenario, func(t *testing.T) {
			fake := &screenBackupActions{saving: make(chan vault.Location, 1), sharing: make(chan context.Context, 1), saveResult: make(chan error, 1), shareResult: make(chan error, 1)}
			app := &App{ctx: context.Background(), mobile: true, cases: Cases{Backup: fake}}
			var selectFolder func(vault.Location, error)
			panel := app.backupSection(backupSurface{
				saveLabel: "Save to device", sharing: true, uploadHint: "Check the local file.",
				pick: func(_ string, callback func(vault.Location, error)) { selectFolder = callback },
			}, func() bool { return false }).(*fyne.Container)
			share, save, status := panel.Objects[1].(*Button), panel.Objects[2].(*Button), panel.Objects[3].(*Text)
			if tc.scenario == "local cancellation and retry" {
				save.Tapped(nil)
				save.Tapped(nil)
				if fake.began != 1 || !save.Disabled() || !share.Disabled() {
					t.Fatal("the pending request did not block repeat taps")
				}
				first := selectFolder
				first("", nil)
				takeBackupEvent(t, driver.render)()
				if len(fake.cancelled) != 1 || status.String() != "" || save.Disabled() {
					t.Fatal("dismissal left visible success or a pending request")
				}
				save.Tapped(nil)
				first("outdated", nil)
				takeBackupEvent(t, driver.render)()
				selectFolder("Downloads/Sandi", nil)
				takeBackupEvent(t, driver.render)()
				if folder := takeBackupEvent(t, fake.saving); folder != "Downloads/Sandi" {
					t.Fatalf("wrong folder %q", folder)
				}
				fake.saveResult <- nil
				takeBackupEvent(t, driver.render)()
				if !strings.Contains(status.String(), "Backup saved to") || save.Disabled() {
					t.Fatal("confirmed local save not presented")
				}
				save.Tapped(nil)
				app.wipe()
				selectFolder("late-after-lock", nil)
				takeBackupEvent(t, driver.render)()
				if len(fake.saving) != 0 {
					t.Fatal("late selection began a save after lock")
				}
				return
			}
			share.Tapped(nil)
			share.Tapped(nil)
			ctx := takeBackupEvent(t, fake.sharing)
			if !share.Disabled() || !save.Disabled() {
				t.Fatal("share did not block repeat taps")
			}
			if tc.lock {
				app.wipe()
			}
			fake.shareResult <- tc.shareErr
			takeBackupEvent(t, driver.render)()
			if len(fake.sharing) != 0 || strings.Contains(status.String(), "Upload complete") || strings.Contains(status.String(), "Backup saved") {
				t.Fatalf("duplicate or misleading share result: %q", status.String())
			}
			switch {
			case tc.lock:
				if ctx.Err() == nil || status.String() != "" {
					t.Fatal("late handoff changed the locked screen")
				}
			case errors.Is(tc.shareErr, context.Canceled):
				if status.String() != "" || save.Disabled() {
					t.Fatal("cancelled chooser left a result")
				}
			case tc.shareErr != nil:
				if !strings.Contains(status.String(), "Save to device") || save.Disabled() {
					t.Fatal("local save fallback unavailable")
				}
			default:
				if status.String() != "Check the receiving app for upload status." {
					t.Fatalf("handoff text: %q", status.String())
				}
				app.wipe()
				if ctx.Err() == nil {
					t.Fatal("leaving after a handoff left the screen context active")
				}
			}
		})
	}
}
