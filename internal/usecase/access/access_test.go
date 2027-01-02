package access_test

import (
	"context"
	"testing"
	"time"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/syslock"
	"github.com/herryg91/sandi/internal/usecase/access"
)

var ctx = context.Background()

// fakeVault embeds IVault so any method a test did not expect panics.
type fakeVault struct {
	vault.IVault
	state      vault.State
	loc        vault.Location
	inspectErr error
	createErr  error
	lastActive time.Time
	autoLock   time.Duration
	locks      int
	touched    int
}

func (f *fakeVault) Inspect(_ context.Context, loc vault.Location) (string, error) {
	if f.inspectErr != nil {
		return "", f.inspectErr
	}
	f.loc, f.state = loc, vault.StateLocked
	return "pwd.sandi", nil
}
func (f *fakeVault) Create(_ context.Context, loc vault.Location, _, _ []byte, _ bool) error {
	if f.createErr != nil {
		return f.createErr
	}
	f.loc, f.state = loc, vault.StateUnlocked
	return nil
}
func (f *fakeVault) Open(_ context.Context, loc vault.Location, master []byte) error {
	if string(master) != "test-only-not-a-real-password" {
		return apperror.New(apperror.VaultWrongPasswordOrDamaged, "")
	}
	f.state = vault.StateUnlocked
	return nil
}
func (f *fakeVault) Location() vault.Location { return f.loc }
func (f *fakeVault) State() vault.State       { return f.state }
func (f *fakeVault) Lock()                    { f.locks++; f.state = vault.StateLocked }
func (f *fakeVault) Touch()                   { f.touched++ }
func (f *fakeVault) LastActive() time.Time    { return f.lastActive }
func (f *fakeVault) Settings() (vault.Settings, error) {
	s := vault.DefaultSettings
	s.AutoLock = f.autoLock
	return s, nil
}

type fakePref struct{ last string }

func (p *fakePref) LastVault() (string, bool)     { return p.last, p.last != "" }
func (p *fakePref) SetLastVault(loc string) error { p.last = loc; return nil }

type fakeClip struct{ clears int }

func (c *fakeClip) Copy([]byte, time.Duration) (time.Time, error) { return time.Now(), nil }
func (c *fakeClip) Clear()                                        { c.clears++ }
func (c *fakeClip) Guarded() bool                                 { return true }

func TestStart(t *testing.T) {
	u := access.New(&fakeVault{}, &fakePref{}, &fakeClip{})
	if v, err := u.Start(ctx); err != nil || v.LastVault != nil {
		t.Errorf("fresh device: %+v %v", v, err)
	}
	u = access.New(&fakeVault{}, &fakePref{last: "file:///tmp/pwd.sandi"}, &fakeClip{})
	if v, err := u.Start(ctx); err != nil || v.LastVault == nil || v.Name != "pwd.sandi" || v.Missing {
		t.Errorf("last vault: %+v %v", v, err)
	}
	u = access.New(&fakeVault{inspectErr: apperror.New(apperror.VaultNotFound, "")}, &fakePref{last: "file:///tmp/gone.sandi"}, &fakeClip{})
	if v, err := u.Start(ctx); err != nil || !v.Missing {
		t.Errorf("missing last vault: %+v %v", v, err)
	}
	u = access.New(&fakeVault{inspectErr: apperror.New(apperror.VaultNotSandi, "")}, &fakePref{}, &fakeClip{})
	if _, err := u.OpenVault(ctx, "file:///tmp/photo.jpg"); !apperror.Is(err, apperror.VaultNotSandi) {
		t.Errorf("open a file that is not a vault: %v", err)
	}
}

func TestCreateOpenUnlock_RememberLastVault(t *testing.T) {
	pref := &fakePref{}
	fv := &fakeVault{}
	u := access.New(fv, pref, &fakeClip{})
	if err := u.CreateVault(ctx, access.CreateVaultInput{Location: "file:///tmp/a.sandi"}); err != nil || pref.last != "file:///tmp/a.sandi" {
		t.Errorf("create: %v, last %q", err, pref.last)
	}
	if lv, err := u.OpenVault(ctx, "file:///tmp/b.sandi"); err != nil || lv.Name != "pwd.sandi" {
		t.Errorf("open: %+v %v", lv, err)
	}
	if err := u.Unlock(ctx, []byte("wrong")); !apperror.Is(err, apperror.VaultWrongPasswordOrDamaged) || pref.last != "file:///tmp/a.sandi" {
		t.Errorf("wrong password: %v, last %q", err, pref.last)
	}
	if err := u.Unlock(ctx, []byte("test-only-not-a-real-password")); err != nil || pref.last != "file:///tmp/b.sandi" {
		t.Errorf("unlock: %v, last %q", err, pref.last)
	}
}

// The remembered vault changes after a creation or an unlock that worked, and after nothing else.
func TestLastVaultChangesOnSuccessOnly(t *testing.T) {
	const old, other, right = "file:///home/Passwords.sandi", "file:///home/.sandi/Passwords.sandi", "test-only-not-a-real-password"
	refused := apperror.New(apperror.VaultCreateUnconfirmed, "")
	for _, c := range []struct {
		name string
		fv   *fakeVault
		run  func(u access.IUsecase) error
		code apperror.Code
		want string
	}{
		{"start", &fakeVault{}, func(u access.IUsecase) error { _, err := u.Start(ctx); return err }, "", old},
		{"create", &fakeVault{}, func(u access.IUsecase) error {
			return u.CreateVault(ctx, access.CreateVaultInput{Location: other})
		}, "", other},
		{"failed create", &fakeVault{createErr: refused}, func(u access.IUsecase) error {
			return u.CreateVault(ctx, access.CreateVaultInput{Location: other})
		}, apperror.VaultCreateUnconfirmed, old},
		{"inspect", &fakeVault{}, func(u access.IUsecase) error { _, err := u.OpenVault(ctx, other); return err }, "", old},
		{"failed inspect", &fakeVault{inspectErr: apperror.New(apperror.VaultNotSandi, "")}, func(u access.IUsecase) error {
			_, err := u.OpenVault(ctx, other)
			return err
		}, apperror.VaultNotSandi, old},
		{"failed unlock", &fakeVault{loc: other}, func(u access.IUsecase) error { return u.Unlock(ctx, []byte("wrong")) }, apperror.VaultWrongPasswordOrDamaged, old},
		{"unlock", &fakeVault{loc: other}, func(u access.IUsecase) error { return u.Unlock(ctx, []byte(right)) }, "", other},
	} {
		pref := &fakePref{last: old}
		err := c.run(access.New(c.fv, pref, &fakeClip{}))
		if c.code == "" && err != nil || c.code != "" && !apperror.Is(err, c.code) || pref.last != c.want {
			t.Errorf("%s: %v, last %q, want %q", c.name, err, pref.last, c.want)
		}
	}
}

func TestLockAndAutoLock(t *testing.T) {
	cases := []struct {
		name       string
		state      vault.State
		idle       time.Duration
		ev         syslock.Event
		wantLocked bool
	}{
		{"active", vault.StateUnlocked, time.Minute, syslock.None, false},
		{"idle past auto-lock", vault.StateUnlocked, 6 * time.Minute, syslock.None, true},
		{"sleep", vault.StateUnlocked, 0, syslock.Sleep, true},
		{"screen locked", vault.StateUnlocked, 0, syslock.ScreenLocked, true},
		{"conflict, idle", vault.StateConflict, 6 * time.Minute, syslock.None, true},
		{"saving, screen locked", vault.StateSaving, 0, syslock.ScreenLocked, true},
		{"already locked", vault.StateLocked, time.Hour, syslock.Sleep, false},
	}
	for _, c := range cases {
		fv := &fakeVault{state: c.state, lastActive: time.Now().Add(-c.idle), autoLock: 5 * time.Minute}
		clip := &fakeClip{}
		u := access.New(fv, &fakePref{}, clip)
		locked, err := u.CheckIdle(ctx, c.ev)
		if err != nil || locked != c.wantLocked || (fv.locks > 0) != c.wantLocked || (clip.clears > 0) != c.wantLocked {
			t.Errorf("%s: locked %v %v, vault locks %d, clipboard clears %d", c.name, locked, err, fv.locks, clip.clears)
		}
	}
	for _, r := range []access.LockReason{access.LockReasonUser, access.LockReasonIdle, access.LockReasonSleep, access.LockReasonScreen, access.LockReasonBackground, access.LockReasonQuit} {
		fv := &fakeVault{state: vault.StateUnlocked}
		clip := &fakeClip{}
		u := access.New(fv, &fakePref{}, clip)
		if err := u.Lock(ctx, r); err != nil || fv.locks != 1 || clip.clears != 1 {
			t.Errorf("lock %s: %v, vault locks %d, clipboard clears %d", r, err, fv.locks, clip.clears)
		}
	}
	fv := &fakeVault{state: vault.StateUnlocked}
	u := access.New(fv, &fakePref{}, &fakeClip{})
	u.KeepAlive()
	if fv.touched != 1 {
		t.Error("KeepAlive did not touch the vault")
	}
}

func TestBackgroundForeground(t *testing.T) {
	fv := &fakeVault{state: vault.StateUnlocked}
	u := access.New(fv, &fakePref{}, &fakeClip{})
	u.Background(ctx)
	if locked, _ := u.Foreground(ctx); locked || fv.locks != 0 {
		t.Error("locked after a short background")
	}
	// A background longer than the grace period is seen by the next CheckIdle, before any content is drawn.
	fv2 := &fakeVault{state: vault.StateUnlocked, lastActive: time.Now(), autoLock: 5 * time.Minute}
	u2 := access.New(fv2, &fakePref{}, &fakeClip{})
	u2.Background(ctx)
	if locked, _ := u2.CheckIdle(ctx, syslock.None); locked {
		t.Error("locked at once in the background")
	}
}

// LockIn is the time left before the idle lock, for the countdown on the Lock button.
func TestLockIn(t *testing.T) {
	cases := []struct {
		name     string
		state    vault.State
		idle     time.Duration
		min, max time.Duration
	}{
		{"just active", vault.StateUnlocked, 0, 4*time.Minute + 59*time.Second, 5 * time.Minute},
		{"two minutes idle", vault.StateUnlocked, 2 * time.Minute, 2*time.Minute + 59*time.Second, 3 * time.Minute},
		{"conflict", vault.StateConflict, 4 * time.Minute, 59 * time.Second, time.Minute},
		{"past the time", vault.StateUnlocked, 6 * time.Minute, 0, 0},
		{"locked", vault.StateLocked, 0, 0, 0},
	}
	for _, c := range cases {
		fv := &fakeVault{state: c.state, lastActive: time.Now().Add(-c.idle), autoLock: 5 * time.Minute}
		u := access.New(fv, &fakePref{}, &fakeClip{})
		if got := u.LockIn(); got < c.min || got > c.max {
			t.Errorf("%s: LockIn %v, want %v–%v", c.name, got, c.min, c.max)
		}
	}
}
