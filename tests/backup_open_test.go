//go:build !android

package tests

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/herryg91/sandi/internal/domain/preference"
	"github.com/herryg91/sandi/internal/domain/preference/repository/preference_repository"
	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/domain/vault/repository/vault_repository"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/clipboard"
	"github.com/herryg91/sandi/internal/pkg/filestore"
	"github.com/herryg91/sandi/internal/usecase/access"
)

func TestBackupOpenWorkingCopy(t *testing.T) {
	ctx := context.Background()
	h := start(t)
	original := h.create()
	h.add("Original snapshot entry", "sample-user", "synthetic-archive-password")
	h.tap("Settings")
	h.entries()[0].SetText("11")
	h.tap("Save")
	directory := t.TempDir()
	archive := filepath.Join(directory, "Archive.sandi")
	working := filepath.Join(directory, "Working.sandi")
	saved := readFile(t, original)
	for _, dest := range []string{archive, working} {
		if err := os.WriteFile(dest, saved, 0600); err != nil {
			t.Fatal(err)
		}
	}
	h.add("Entry added after backup", "sample-user", "synthetic-later-password")
	originalLater := readFile(t, original)
	h.app.LockNow()

	pref := preference.New(preference_repository.New(h.fa.Preferences()))
	v := vault.New(vault_repository.New(filestore.Desktop{}, filestore.Files{}))
	t.Cleanup(v.Lock)
	opener := access.New(v, pref, clipboard.NewDesktop(h.fa.Clipboard()))
	workingLoc := vault.Location(filestore.FileURI(working))
	if _, err := opener.OpenVault(ctx, workingLoc); err != nil {
		t.Fatal(err)
	}
	if err := opener.Unlock(ctx, []byte("wrong test password")); !apperror.Is(err, apperror.VaultWrongPasswordOrDamaged) {
		t.Fatalf("wrong password: %v", err)
	}
	if last, _ := pref.LastVault(); last != filestore.FileURI(original) {
		t.Fatalf("failed unlock changed last vault: %s", last)
	}
	damaged := append([]byte(nil), saved...)
	damaged[len(damaged)-1] ^= 1
	damagedPath := filepath.Join(directory, "Damaged.sandi")
	if err := os.WriteFile(damagedPath, damaged, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := opener.OpenVault(ctx, vault.Location(filestore.FileURI(damagedPath))); err != nil {
		t.Fatal(err)
	}
	if err := opener.Unlock(ctx, []byte(master)); !apperror.Is(err, apperror.VaultWrongPasswordOrDamaged) {
		t.Fatalf("damaged copy: %v", err)
	}
	if last, _ := pref.LastVault(); last != filestore.FileURI(original) {
		t.Fatalf("damaged file changed last vault: %s", last)
	}
	if _, err := opener.OpenVault(ctx, workingLoc); err != nil {
		t.Fatal(err)
	}
	if err := opener.Unlock(ctx, []byte(master)); err != nil {
		t.Fatal(err)
	}
	entries, err := rowsOf(v.ListItems("", nil))
	if err != nil || len(entries) != 1 || entries[0].Title != "Original snapshot entry" {
		t.Fatalf("archive entries: %v %v", entries, err)
	}
	if _, err := v.AddItem(ctx, vault.ItemInput{Title: "Working-only entry", Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, Name: "User password"}}}); err != nil {
		t.Fatal(err)
	}
	v.Lock()
	if !bytes.Equal(readFile(t, archive), saved) || !bytes.Equal(readFile(t, original), originalLater) {
		t.Fatal("opening or editing the working copy affected another file")
	}
	restarted := startIn(t, h.fa, h.home)
	restarted.unlock(master)
	restarted.waitShows("Working-only entry")
	restarted.tap("Settings")
	if restarted.entries()[0].Text != "11" || !restarted.shows("Working.sandi") {
		t.Fatal("restart did not retain the working copy and backup settings")
	}
	restarted.app.LockNow()
	if err := os.Rename(original, original+".offline"); err != nil {
		t.Fatal(err)
	}
	if _, err := opener.OpenVault(ctx, workingLoc); err != nil {
		t.Fatal(err)
	}
	if err := opener.Unlock(ctx, []byte(master)); err != nil {
		t.Fatal(err)
	}
	entries, err = rowsOf(v.ListItems("", nil))
	if err != nil || len(entries) != 2 {
		t.Fatalf("working copy without the original: %v %v", entries, err)
	}
	if !bytes.Equal(readFile(t, archive), saved) {
		t.Fatal("opening the working copy changed the archive")
	}
}
