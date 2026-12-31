package vault_test

import (
	"testing"
	"time"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
)

// A lock during a save stops it before it writes, or lets a write that has begun finish, and the late result never unlocks.
func TestSaveLock(t *testing.T) {
	for name, afterAuthorize := range map[string]bool{"while encrypting": false, "while writing": true} {
		t.Run(name, func(t *testing.T) {
			v, repo := unlocked(t)
			reached, resume := make(chan struct{}), make(chan struct{})
			allowed := false
			repo.onSave = func(op vault.SaveOperation) {
				if afterAuthorize {
					allowed = op.Authorize()
				}
				close(reached)
				<-resume
				if !afterAuthorize {
					allowed = op.Authorize()
				}
			}
			saved := make(chan error, 1)
			go func() {
				_, err := v.AddItem(ctx, vault.ItemInput{Title: "Late", Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, Name: "User password"}}})
				saved <- err
			}()
			<-reached
			if v.State() != vault.StateSaving {
				t.Errorf("state %s during a save", v.State())
			}
			if _, err := rowsOf(v.ListItems("", nil)); err != nil {
				t.Errorf("reading during a save: %v", err)
			}
			if _, err := v.BeginBackup(ctx, false, false); err == nil {
				t.Error("a backup began during a save")
			}
			locked := make(chan struct{})
			go func() { v.Lock(); close(locked) }()
			select {
			case <-locked:
			case <-time.After(2 * time.Second):
				t.Error("Lock waited for the save")
			}
			close(resume)
			if err := <-saved; !apperror.Is(err, apperror.VaultLocked) {
				t.Errorf("the save after a lock: %v", err)
			}
			if allowed != afterAuthorize {
				t.Errorf("authorized %v", allowed)
			}
			if _, err := rowsOf(v.ListItems("", nil)); v.State() != vault.StateLocked || !apperror.Is(err, apperror.VaultLocked) {
				t.Errorf("state %s, entries %v", v.State(), err)
			}
		})
	}
}

// Two changes at once are applied one after the other, and none is lost.
func TestSaveLock_ChangesRunOneAtATime(t *testing.T) {
	v, repo := unlocked(t)
	done := make(chan error, 5)
	for range cap(done) {
		go func() {
			_, err := v.AddItem(ctx, vault.ItemInput{Title: "x", Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, Name: "User password"}}})
			done <- err
		}()
	}
	for range cap(done) {
		if err := <-done; err != nil {
			t.Error(err)
		}
	}
	if got, _ := rowsOf(v.ListItems("", nil)); len(got) != 5 || len(repo.disk.Items) != 5 {
		t.Errorf("%d entries in memory, %d on disk", len(got), len(repo.disk.Items))
	}
}
