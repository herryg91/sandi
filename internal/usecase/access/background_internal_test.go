package access

import (
	"context"
	"testing"
	"time"

	"github.com/herryg91/sandi/internal/domain/vault"
)

type stubVault struct {
	vault.IVault
	locked bool
}

func (s *stubVault) State() vault.State {
	if s.locked {
		return vault.StateLocked
	}
	return vault.StateUnlocked
}
func (s *stubVault) Lock() { s.locked = true }

type stubClip struct{ clears int }

func (c *stubClip) Copy([]byte, time.Duration) (time.Time, error) { return time.Time{}, nil }
func (c *stubClip) Guarded() bool                                 { return true }
func (c *stubClip) Clear()                                        { c.clears++ }

// Story 5 #3 and FR-021: back after more than 30 s in the background locks before anything is drawn.
func TestForeground_AfterGraceLocks(t *testing.T) {
	v, clip := &stubVault{}, &stubClip{}
	u := &usecase{vault: v, clip: clip}
	u.backgroundAt = time.Now().Add(-BackgroundGrace - time.Second)
	if locked, err := u.Foreground(context.Background()); err != nil || !locked || !v.locked || clip.clears != 1 {
		t.Errorf("foreground after %v: locked %v %v, vault locked %v, clears %d", BackgroundGrace, locked, err, v.locked, clip.clears)
	}
	v2 := &stubVault{}
	u2 := &usecase{vault: v2, clip: &stubClip{}}
	u2.backgroundAt = time.Now().Add(-BackgroundGrace + 5*time.Second)
	if locked, _ := u2.Foreground(context.Background()); locked || v2.locked {
		t.Error("locked before the grace period ended")
	}
}

func TestForeground_AlreadyLockedResumesOnUnlock(t *testing.T) {
	u := &usecase{vault: &stubVault{locked: true}}
	if locked, err := u.Foreground(context.Background()); err != nil || !locked {
		t.Fatalf("foreground must report the locked state: %v, %v", locked, err)
	}
}
