package access

import (
	"context"
	"time"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/syslock"
)

func (u *usecase) Lock(_ context.Context, _ LockReason) error {
	u.clip.Clear()
	u.vault.Lock()
	return nil
}

func (u *usecase) KeepAlive() {
	u.vault.Touch()
}

func (u *usecase) CheckIdle(_ context.Context, ev syslock.Event) (bool, error) {
	state := u.vault.State()
	if state != vault.StateUnlocked && state != vault.StateConflict {
		return false, nil
	}
	u.mu.Lock()
	since := u.backgroundAt
	u.mu.Unlock()
	lock := ev == syslock.Sleep || ev == syslock.ScreenLocked || (!since.IsZero() && time.Since(since) > BackgroundGrace)
	if !lock {
		s, err := u.vault.Settings()
		if err != nil {
			return false, err
		}
		lock = time.Since(u.vault.LastActive()) >= s.AutoLock
	}
	if !lock {
		return false, nil
	}
	u.clip.Clear()
	u.vault.Lock()
	return true, nil
}

func (u *usecase) LockIn() time.Duration {
	state := u.vault.State()
	if state != vault.StateUnlocked && state != vault.StateConflict {
		return 0
	}
	s, err := u.vault.Settings()
	if err != nil {
		return 0
	}
	return max(0, s.AutoLock-time.Since(u.vault.LastActive()))
}

func (u *usecase) Background(_ context.Context) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.backgroundAt = time.Now()
}

// Foreground locks before anything is drawn if the app was away longer than the grace period (Story 5 #3).
func (u *usecase) Foreground(_ context.Context) (bool, error) {
	u.mu.Lock()
	since := u.backgroundAt
	u.backgroundAt = time.Time{}
	u.mu.Unlock()
	state := u.vault.State()
	if state == vault.StateLocked {
		return true, nil
	}
	if since.IsZero() || time.Since(since) <= BackgroundGrace || (state != vault.StateUnlocked && state != vault.StateConflict) {
		return false, nil
	}
	u.clip.Clear()
	u.vault.Lock()
	return true, nil
}
