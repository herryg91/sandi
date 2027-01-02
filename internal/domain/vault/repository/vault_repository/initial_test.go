package vault_repository_test

import (
	"bytes"
	"errors"
	"path/filepath"
	"testing"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/domain/vault/repository/vault_repository"
	"github.com/herryg91/sandi/internal/pkg/cryptobox"
	"github.com/herryg91/sandi/internal/pkg/filestore"
)

type ordinaryCreationStore struct {
	filestore.Store
	writes int
}

func (s *ordinaryCreationStore) WriteNew(loc string, data []byte) error {
	s.writes++
	return s.Store.WriteNew(loc, data)
}

type initialCreationStore struct {
	*ordinaryCreationStore
	data  []byte
	child string
	err   error
}

func (s *initialCreationStore) WriteInitial(loc string, data []byte, child string) error {
	s.data = bytes.Clone(data)
	s.child = child
	if s.err != nil {
		return s.err
	}
	return s.Store.WriteNew(loc, data)
}

func TestRepositoryInitialCapability(t *testing.T) {
	for _, mode := range []string{"legacy", "initial", "failure"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			base := &ordinaryCreationStore{Store: filestore.Desktop{}}
			var store filestore.Store = base
			initial := &initialCreationStore{ordinaryCreationStore: base}
			if mode != "legacy" {
				store = initial
			}
			if mode == "failure" {
				initial.err = errors.New("test-only writer error")
			}
			repo := vault_repository.New(store, filestore.Files{})
			t.Cleanup(repo.Close)
			loc := vault.Location(filestore.FileURI(filepath.Join(dir, "vault.sandi")))
			v := vault.Vault{Settings: vault.DefaultSettings}
			err := repo.Create(ctx, loc, []byte(master), v)
			if err != initial.err {
				t.Fatalf("create: %v, want %v", err, initial.err)
			}
			if mode == "legacy" {
				if base.writes != 1 {
					t.Fatalf("legacy writes: %d", base.writes)
				}
				return
			}
			if base.writes != 0 || initial.child != vault.DefaultHomeChild || bytes.Contains(initial.data, []byte(master)) {
				t.Fatal("wrong initial write dispatch or payload")
			}
			header, err := cryptobox.ReadHeader(initial.data)
			if err != nil || header.Version != cryptobox.VersionItems {
				t.Fatalf("version: %v %v", header.Version, err)
			}
			if mode == "failure" {
				return
			}
			to := vault.Location(filestore.FileURI(filepath.Join(dir, "copy.sandi")))
			if err := repo.SaveAsCopy(ctx, vault.SaveOperation{Vault: v, Known: true, Check: vault.SaveCheck{Target: vault.FormatItems}, Authorize: always}, to); err != nil {
				t.Fatal(err)
			}
			if base.writes != 1 {
				t.Fatalf("copy writes: %d", base.writes)
			}
		})
	}
}
