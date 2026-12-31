//go:build !android

package vault_repository_test

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/domain/vault/repository/vault_repository"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/cryptobox"
	"github.com/herryg91/sandi/internal/pkg/filestore"
)

func TestBackupSavedCiphertext(t *testing.T) {
	repo, loc, dir := newVault(t)
	store := filestore.Desktop{}
	old, err := store.Read(string(loc), cryptobox.MaxFileSize)
	if err != nil {
		t.Fatal(err)
	}
	sibling := store.Sibling(string(loc), "pwd.sandi.bak")
	previous, err := store.Read(sibling, cryptobox.MaxFileSize)
	if err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	name := "Sandi-2026-12-19-1504.sandi"
	op := vault.BackupOperation{
		Source: loc, Folder: vault.Location(filestore.FileURI(folder)), Name: name,
		Authorize: func() bool { return true },
	}
	target, err := repo.Backup(ctx, op)
	if err != nil {
		t.Fatal(err)
	}
	for loc, want := range map[string][]byte{string(loc): old, string(target): old, sibling: previous} {
		got, err := store.Read(loc, cryptobox.MaxFileSize)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("file mismatch: %s %v", loc, err)
		}
	}
	copyRepo := vault_repository.New(store, filestore.Files{})
	t.Cleanup(copyRepo.Close)
	copyVault, err := copyRepo.Open(ctx, target, []byte(master))
	if err != nil || len(copyVault.Items) != 1 || copyVault.Items[0].Title != fixtureSecrets[0] {
		t.Fatalf("opening copied vault: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "pwd.sandi"), []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Backup(ctx, op); !apperror.Is(err, apperror.BackupSourceChanged) {
		t.Fatalf("external change: %v", err)
	}
	files, err := os.ReadDir(folder)
	if err != nil || len(files) != 1 {
		t.Fatalf("backup directory: %v %v", files, err)
	}
}

type stalledBackupStore struct {
	filestore.Desktop
	started chan struct{}
	resume  chan struct{}
}

func (s stalledBackupStore) ReadBackupSource(ctx context.Context, loc string, max int) ([]byte, error) {
	close(s.started)
	<-s.resume
	return s.Desktop.ReadBackupSource(ctx, loc, max)
}

func TestBackupLockWhileReading(t *testing.T) {
	_, source, _ := newVault(t)
	store := stalledBackupStore{started: make(chan struct{}), resume: make(chan struct{})}
	v := vault.New(vault_repository.New(store, filestore.Files{}))
	if err := v.Open(ctx, source, []byte(master)); err != nil {
		t.Fatal(err)
	}
	req, err := v.BeginBackup(ctx, false, false)
	if err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	done := make(chan error, 1)
	go func() {
		_, err := v.FinishBackup(ctx, req.ID, vault.Location(filestore.FileURI(folder)))
		done <- err
	}()
	<-store.started
	v.Lock()
	close(store.resume)
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("locked request: %v", err)
	}
	files, err := os.ReadDir(folder)
	if err != nil || len(files) != 0 {
		t.Fatalf("locked request created output: %v %v", files, err)
	}
}

func BenchmarkBackup(b *testing.B) {
	for _, fixture := range []struct {
		name  string
		items int
		notes int
	}{
		{"small", 2, 40},
		{"typical", 250, 160},
		{"entry-limit", vault.MaxItems, 153},
		{"near-size-limit", 6500, vault.MaxNotes},
	} {
		b.Run(fixture.name, func(b *testing.B) {
			dir := b.TempDir()
			store := filestore.Desktop{}
			file := filepath.Join(dir, "source.sandi")
			source := vault.Location(filestore.FileURI(file))
			repo := vault_repository.New(store, filestore.Files{})
			b.Cleanup(repo.Close)
			data := vault.Vault{Settings: vault.DefaultSettings}
			if err := repo.Create(ctx, source, []byte(master), data); err != nil {
				b.Fatal(err)
			}
			note := bytes.Repeat([]byte("x"), fixture.notes)
			stamp := time.Now().UTC()
			for i := range fixture.items {
				id, err := repo.NewID()
				if err != nil {
					b.Fatal(err)
				}
				notes, err := repo.Seal(vault.SecretOwner{ID: id, Field: vault.SecretNotes}, note)
				if err != nil {
					b.Fatal(err)
				}
				data.Items = append(data.Items, vault.Item{
					ID:          id,
					Title:       fmt.Sprintf("Synthetic entry %d", i),
					Notes:       notes,
					CreatedAt:   stamp,
					UpdatedAt:   stamp,
					Credentials: []vault.Credential{{ID: id, Kind: vault.KindLogin, Username: "test"}},
				})
			}
			if err := save(repo, data); err != nil {
				b.Fatal(err)
			}
			info, err := os.Stat(file)
			if err != nil {
				b.Fatal(err)
			}
			folder := b.TempDir()
			const name = "Sandi-2026-12-19-1504.sandi"
			op := vault.BackupOperation{
				Source: source, Folder: vault.Location(filestore.FileURI(folder)), Name: name,
				Authorize: func() bool { return true },
			}
			b.SetBytes(info.Size())
			b.ReportAllocs()
			for b.Loop() {
				if _, err := repo.Backup(ctx, op); err != nil {
					b.Fatal(err)
				}
				b.StopTimer()
				if err := os.Remove(filepath.Join(folder, name)); err != nil {
					b.Fatal(err)
				}
				b.StartTimer()
			}
			b.ReportMetric(float64(info.Size()), "fixture-B")
		})
	}
}

// A dated backup is the saved file byte for byte in either version, and a change in it stays there.
func TestBackupKeepsVersion(t *testing.T) {
	store := filestore.Desktop{}
	open := func(t *testing.T, loc vault.Location) (vault.IRepositoryVault, vault.Vault) {
		t.Helper()
		repo := vault_repository.New(store, filestore.Files{})
		t.Cleanup(repo.Close)
		v, err := repo.Open(ctx, loc, []byte(master))
		if err != nil {
			t.Fatal(err)
		}
		return repo, v
	}
	cases := map[string]struct {
		version uint16
		file    func(t *testing.T) []byte
	}{
		"version 1": {cryptobox.VersionLogin, func(t *testing.T) []byte { return readFile(t, fixturePath) }},
		"version 2": {cryptobox.VersionTyped, func(t *testing.T) []byte { return readFile(t, fixtureV2Path) }},
		"all types": {cryptobox.VersionItems, func(t *testing.T) []byte {
			repo, _, dir := newVault(t)
			v := vault.Vault{Settings: vault.Settings{AutoLock: 10 * time.Minute, ClipboardClear: 20 * time.Second, Generator: vault.DefaultSettings.Generator}}
			now := time.Now().UTC()
			for _, kind := range []vault.CredentialKind{vault.KindLogin, vault.KindText, vault.KindFile} {
				id, _ := repo.NewID()
				seal := func(field vault.SecretField, plain string) vault.Secret {
					s, err := repo.Seal(vault.SecretOwner{ID: id, Field: field}, []byte(plain))
					if err != nil {
						t.Fatal(err)
					}
					return s
				}
				e := vault.Item{ID: id, Title: "Fake", CreatedAt: now, UpdatedAt: now, Credentials: []vault.Credential{{ID: id, Kind: kind}}}
				switch kind {
				case vault.KindText:
					e.Credentials[0].Text = seal(vault.SecretText, "fake\ttext\n")
				case vault.KindFile:
					e.Credentials[0].FileSize, e.Credentials[0].FileName, e.Credentials[0].File = 9, seal(vault.SecretFilename, "fake.key"), seal(vault.SecretFile, "fake\x00file")
				}
				v.Items = append(v.Items, e)
			}
			if err := save(repo, v); err != nil {
				t.Fatal(err)
			}
			return readFile(t, filepath.Join(dir, "pwd.sandi"))
		}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			saved := c.file(t)
			path := filepath.Join(t.TempDir(), "source.sandi")
			if err := os.WriteFile(path, saved, 0o600); err != nil {
				t.Fatal(err)
			}
			source := vault.Location(filestore.FileURI(path))
			repo, want := open(t, source)
			target, err := repo.Backup(ctx, vault.BackupOperation{
				Source: source, Folder: vault.Location(filestore.FileURI(t.TempDir())), Name: "Sandi-2026-12-30-1200.sandi", Authorize: always,
			})
			if err != nil {
				t.Fatal(err)
			}
			copied, err := store.Read(string(target), cryptobox.MaxFileSize)
			if err != nil || !bytes.Equal(copied, saved) || binary.BigEndian.Uint16(copied[8:]) != c.version {
				t.Fatalf("the backup is not the saved file: %v", err)
			}
			other, got := open(t, target)
			if got.Settings != want.Settings || len(got.Items) != len(want.Items) {
				t.Fatalf("the backup holds %+v and %d entries", got.Settings, len(got.Items))
			}
			got.Items = got.Items[1:]
			if err := save(other, got); err != nil {
				t.Fatal(err)
			}
			changed, err := store.Read(string(target), cryptobox.MaxFileSize)
			if err != nil || binary.BigEndian.Uint16(changed[8:]) != cryptobox.VersionItems {
				t.Errorf("the changed copy has another version: %v", err)
			}
			if !bytes.Equal(readFile(t, path), saved) {
				t.Error("a change in the copy reached the original")
			}
		})
	}
}
