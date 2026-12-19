//go:build !android

package vault_repository_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/domain/vault/repository/vault_repository"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/filestore"
)

func TestBackupSavedCiphertext(t *testing.T) {
	repo, loc, dir := newVault(t)
	store := filestore.Desktop{}
	old, err := store.Read(string(loc))
	if err != nil {
		t.Fatal(err)
	}
	sibling := store.Sibling(string(loc), "pwd.sandi.bak")
	previous, err := store.Read(sibling)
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
		got, err := store.Read(loc)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("file mismatch: %s %v", loc, err)
		}
	}
	copyRepo := vault_repository.New(store)
	t.Cleanup(copyRepo.Close)
	copyVault, err := copyRepo.Open(ctx, target, []byte(master))
	if err != nil || len(copyVault.Entries) != 1 || copyVault.Entries[0].Title != fixtureSecrets[0] {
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
	v := vault.New(vault_repository.New(store))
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
		name    string
		entries int
		notes   int
	}{
		{"small", 2, 40},
		{"typical", 250, 160},
		{"entry-limit", vault.MaxEntries, 153},
		{"near-size-limit", 6500, vault.MaxNotes},
	} {
		b.Run(fixture.name, func(b *testing.B) {
			dir := b.TempDir()
			store := filestore.Desktop{}
			file := filepath.Join(dir, "source.sandi")
			source := vault.Location(filestore.FileURI(file))
			repo := vault_repository.New(store)
			b.Cleanup(repo.Close)
			data := vault.Vault{Settings: vault.DefaultSettings}
			if err := repo.Create(ctx, source, []byte(master), data); err != nil {
				b.Fatal(err)
			}
			note := bytes.Repeat([]byte("x"), fixture.notes)
			stamp := time.Now().UTC()
			for i := range fixture.entries {
				id, err := repo.NewEntryID()
				if err != nil {
					b.Fatal(err)
				}
				notes, err := repo.Seal(vault.SecretOwner{Entry: id, Field: vault.SecretNotes}, note)
				if err != nil {
					b.Fatal(err)
				}
				data.Entries = append(data.Entries, vault.Entry{
					ID: id, Title: fmt.Sprintf("Synthetic entry %d", i), Username: "test",
					Notes: notes, CreatedAt: stamp, UpdatedAt: stamp,
				})
			}
			if err := repo.Save(ctx, data); err != nil {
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
