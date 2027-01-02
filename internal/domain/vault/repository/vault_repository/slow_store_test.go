package vault_repository_test

import (
	"testing"
	"time"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/domain/vault/repository/vault_repository"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/filestore"
)

// openOn opens the vault at loc with a repository of its own on store.
func openOn(t *testing.T, store filestore.Store, loc vault.Location) (vault.IRepositoryVault, vault.Vault) {
	t.Helper()
	repo := vault_repository.New(store, filestore.Files{})
	v, err := repo.Open(ctx, loc, []byte(master))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(repo.Close)
	return repo, v
}

// unconfirmedStore replaces the vault and then reports that it could not confirm it, as a lost connection does.
type unconfirmedStore struct {
	filestore.Desktop
	fail bool
}

func (s *unconfirmedStore) WriteAtomic(loc string, data, backup []byte) error {
	if err := s.Desktop.WriteAtomic(loc, data, backup); err != nil || !s.fail {
		return err
	}
	return apperror.New(apperror.VaultSaveFailed, "")
}

// A write that was not confirmed but did land is the session's own file, not a change by another device.
func TestSave_UnconfirmedWriteIsNoConflict(t *testing.T) {
	_, loc, _ := newVault(t)
	store := &unconfirmedStore{fail: true}
	repo, v := openOn(t, store, loc)
	if err := save(repo, v); !apperror.Is(err, apperror.VaultSaveFailed) {
		t.Fatal(err)
	}
	store.fail = false
	if err := save(repo, v); err != nil {
		t.Fatalf("the next save: %v", err)
	}
	other, theirs := openOn(t, filestore.Desktop{}, loc)
	if err := save(other, theirs); err != nil {
		t.Fatal(err)
	}
	if err := save(repo, v); !apperror.Is(err, apperror.VaultChangedOnDisk) {
		t.Fatalf("a real change by another device: %v", err)
	}
}

// slowStore stops inside the named step until it is released.
type slowStore struct {
	filestore.Desktop
	step             string
	reached, release chan struct{}
}

func (s *slowStore) wait(step string) {
	if s.step == step {
		s.step = ""
		close(s.reached)
		<-s.release
	}
}

func (s *slowStore) Read(loc string, limit int) ([]byte, error) {
	s.wait("read")
	return s.Desktop.Read(loc, limit)
}

func (s *slowStore) WriteAtomic(loc string, data, backup []byte) error {
	s.wait("write")
	return s.Desktop.WriteAtomic(loc, data, backup)
}

// Close ends the session at once, however long the folder takes, and the write that had begun still lands whole.
func TestClose_DoesNotWaitForTheFolder(t *testing.T) {
	for _, step := range []string{"read", "write"} {
		t.Run(step, func(t *testing.T) {
			_, loc, _ := newVault(t)
			store := &slowStore{reached: make(chan struct{}), release: make(chan struct{})}
			repo, v := openOn(t, store, loc)
			store.step = step
			done := make(chan error, 1)
			go func() {
				if step == "read" {
					_, err := repo.Reload(ctx)
					done <- err
					return
				}
				done <- save(repo, v)
			}()
			<-store.reached
			closed := make(chan struct{})
			go func() { repo.Close(); close(closed) }()
			select {
			case <-closed:
			case <-time.After(5 * time.Second):
				t.Error("Close waited for the folder")
			}
			close(store.release)
			if err := <-done; step == "read" && !apperror.Is(err, apperror.VaultLocked) || step == "write" && err != nil {
				t.Errorf("after Close: %v", err)
			}
			<-closed
			if _, err := repo.Reveal(vault.SecretOwner{}, vault.Secret{1}); !apperror.Is(err, apperror.VaultLocked) {
				t.Errorf("the session came back: %v", err)
			}
			if _, err := repo.Open(ctx, loc, []byte(master)); err != nil {
				t.Errorf("open again: %v", err)
			}
		})
	}
}
