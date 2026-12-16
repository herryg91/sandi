// Package access is the business case of getting into a vault and out of it: create, open, unlock, lock, auto-lock.
package access

import (
	"context"
	"sync"
	"time"

	"github.com/herryg91/onepass/internal/domain/preference"
	"github.com/herryg91/onepass/internal/domain/vault"
	"github.com/herryg91/onepass/internal/pkg/clipboard"
	"github.com/herryg91/onepass/internal/pkg/strength"
	"github.com/herryg91/onepass/internal/pkg/syslock"
)

type IUsecase interface {
	// Start says what the first screen shows: the last vault if any (Story 2 #2), else Welcome.
	Start(ctx context.Context) (StartView, error)
	MasterPasswordStrength(master []byte) strength.Result
	// CreateVault leaves the new vault unlocked and remembers it as the last vault (Story 1).
	CreateVault(ctx context.Context, in CreateVaultInput) error
	// OpenVault checks the header only, then the unlock screen is shown (Story 2 #1, #5).
	OpenVault(ctx context.Context, loc vault.Location) (LockView, error)
	Unlock(ctx context.Context, master []byte) error
	// Lock is the lock button and every automatic lock; it clears the clipboard (FR-022).
	Lock(ctx context.Context, reason LockReason) error
	// KeepAlive is activity that is not a usecase call, such as a key press.
	KeepAlive()
	// CheckIdle is called every second; it locks on idle, sleep, screen lock or a long background (research R11).
	CheckIdle(ctx context.Context, ev syslock.Event) (locked bool, err error)
	// LockIn is the time left before the idle lock, for the countdown on the Lock button; 0 when locked.
	LockIn() time.Duration
	Background(ctx context.Context)
	Foreground(ctx context.Context) (locked bool, err error)
}

type CreateVaultInput struct {
	Location     vault.Location
	Master       []byte
	Confirm      []byte
	Acknowledged bool
}

type StartView struct {
	LastVault *vault.Location
	Name      string
	// Missing is "Vault file not found".
	Missing bool
}

type LockView struct {
	Location vault.Location
	Name     string
}

type LockReason string

const (
	LockReasonUser       LockReason = "user"
	LockReasonIdle       LockReason = "idle"
	LockReasonSleep      LockReason = "sleep"
	LockReasonScreen     LockReason = "screen"
	LockReasonBackground LockReason = "background"
	LockReasonQuit       LockReason = "quit"
)

// BackgroundGrace is how long the Android app may stay in the background before it locks (FR-021).
const BackgroundGrace = 30 * time.Second

type usecase struct {
	vault vault.IVault
	pref  preference.IPreference
	clip  clipboard.Clipboard

	mu           sync.Mutex
	backgroundAt time.Time
}

func New(v vault.IVault, pref preference.IPreference, clip clipboard.Clipboard) IUsecase {
	return &usecase{vault: v, pref: pref, clip: clip}
}
