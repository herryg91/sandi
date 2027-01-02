package vault_test

import (
	"context"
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

// slowReads is a repository whose Inspect and Reload wait for a slow folder once slow is set.
type slowReads struct {
	*fakeRepo
	slow             bool
	reached, release chan struct{}
}

func (r *slowReads) wait() {
	if r.slow {
		r.slow = false
		close(r.reached)
		<-r.release
	}
}

func (r *slowReads) Inspect(ctx context.Context, loc vault.Location) (string, error) {
	r.wait()
	return r.fakeRepo.Inspect(ctx, loc)
}

func (r *slowReads) Reload(ctx context.Context) (vault.Vault, error) {
	r.wait()
	return r.fakeRepo.Reload(ctx)
}

// within fails the test if f does not return soon.
func within(t *testing.T, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() { f(); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatalf("%s waited for the folder", what)
	}
}

// The window asks for the state every second and may lock at any time, also while a slow folder is read.
func TestSlowRead_DoesNotHoldTheVault(t *testing.T) {
	start := func(t *testing.T) (vault.IVault, *slowReads) {
		repo := &slowReads{fakeRepo: &fakeRepo{}, reached: make(chan struct{}), release: make(chan struct{})}
		v := vault.New(repo)
		if err := v.Create(ctx, "file:///tmp/pwd.sandi", []byte(master), []byte(master), true); err != nil {
			t.Fatal(err)
		}
		return v, repo
	}
	t.Run("lock during Reload theirs", func(t *testing.T) {
		v, repo := start(t)
		repo.saveErr = apperror.New(apperror.VaultChangedOnDisk, "")
		if _, err := v.AddItem(ctx, textInput); !apperror.Is(err, apperror.VaultChangedOnDisk) {
			t.Fatal(err)
		}
		repo.slow = true
		done := make(chan error, 1)
		go func() { _, err := v.ReloadTheirs(ctx); done <- err }()
		<-repo.reached
		within(t, "Lock", v.Lock)
		close(repo.release)
		if err := <-done; !apperror.Is(err, apperror.VaultLocked) || v.State() != vault.StateLocked {
			t.Errorf("%v, state %s", err, v.State())
		}
	})
	t.Run("a cancelled Inspect changes nothing", func(t *testing.T) {
		v, repo := start(t)
		repo.slow = true
		asked, cancel := context.WithCancel(ctx)
		done := make(chan error, 1)
		go func() { _, err := v.Inspect(asked, "file:///tmp/slow.sandi"); done <- err }()
		<-repo.reached
		within(t, "State", func() { _ = v.State() })
		cancel()
		if _, err := v.Inspect(ctx, "file:///tmp/chosen.sandi"); err != nil {
			t.Fatal(err)
		}
		close(repo.release)
		if err := <-done; err == nil || v.Location() != "file:///tmp/chosen.sandi" {
			t.Errorf("%v, location %s", err, v.Location())
		}
	})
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
