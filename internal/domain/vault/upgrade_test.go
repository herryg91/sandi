package vault_test

import (
	"context"
	"errors"
	"testing"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
)

var textInput = vault.EntryInput{Kind: vault.KindText, Title: "Codes", Text: []byte("fake text")}

// onV1 is an unlocked vault whose file has the older format.
func onV1(t *testing.T) (vault.IVault, *fakeRepo) {
	t.Helper()
	v, repo := unlocked(t)
	repo.format = vault.FormatLogin
	return v, repo
}

func TestUpgrade_AsksOnceThenSaves(t *testing.T) {
	v, repo := onV1(t)
	if out, err := v.AddEntry(ctx, vault.EntryInput{Kind: vault.KindLogin, Title: "L"}); err != nil || out.Upgrade != nil || repo.format != vault.FormatLogin {
		t.Fatalf("a login on v1: %+v %v", out, err)
	}
	out, err := v.AddEntry(ctx, textInput)
	if err != nil || out.Upgrade == nil || out.Upgrade.Reason != vault.ReasonFormat || out.Upgrade.From != vault.FormatLogin || out.Upgrade.To != vault.FormatTyped {
		t.Fatalf("a text on v1: %+v %v", out, err)
	}
	if got, _ := v.Summaries(""); len(repo.saved) != 1 || len(got) != 1 || v.State() != vault.StateUnlocked {
		t.Fatalf("before the decision: %d saves, %d entries, %s", len(repo.saved), len(got), v.State())
	}
	id := out.Upgrade.ID
	out, err = v.DecideUpgrade(ctx, id, true)
	if err != nil || out.Kept == "" || out.Entry.Title != "Codes" || out.Entry.ID == (vault.EntryID{}) {
		t.Fatalf("approve: %+v %v", out, err)
	}
	if got, _ := v.Summaries(""); len(repo.saved) != 2 || len(got) != 2 {
		t.Errorf("after the approval: %d saves, %d entries", len(repo.saved), len(got))
	}
	if _, err := v.DecideUpgrade(ctx, id, true); !errors.Is(err, context.Canceled) || len(repo.saved) != 2 {
		t.Errorf("a second approval: %v, %d saves", err, len(repo.saved))
	}
	if out, err := v.AddEntry(ctx, textInput); err != nil || out.Upgrade != nil {
		t.Errorf("the next text asks again: %+v %v", out, err)
	}
}

// Declining, or anything that makes the approval stale, writes nothing.
func TestUpgrade_StaleOrDeclined(t *testing.T) {
	for name, between := range map[string]func(t *testing.T, v vault.IVault, id uint64){
		"declined": func(t *testing.T, v vault.IVault, id uint64) {
			if out, err := v.DecideUpgrade(ctx, id, false); err != nil || out.Upgrade != nil {
				t.Errorf("decline: %+v %v", out, err)
			}
		},
		"locked": func(_ *testing.T, v vault.IVault, _ uint64) { v.Lock() },
		"locked and reopened": func(t *testing.T, v vault.IVault, _ uint64) {
			loc := v.Location()
			v.Lock()
			if err := v.Open(ctx, loc, []byte(master)); err != nil {
				t.Fatal(err)
			}
		},
		"replaced by a newer request": func(t *testing.T, v vault.IVault, _ uint64) {
			if out, err := v.AddEntry(ctx, textInput); err != nil || out.Upgrade == nil {
				t.Fatalf("%+v %v", out, err)
			}
		},
		"answered as a copy": func(t *testing.T, v vault.IVault, id uint64) {
			if _, err := v.SaveAsCopy(ctx, id, "file:///tmp/other.sandi"); !errors.Is(err, context.Canceled) {
				t.Errorf("a format request became a copy: %v", err)
			}
			v.Lock()
		},
	} {
		v, repo := onV1(t)
		out, err := v.AddEntry(ctx, textInput)
		if err != nil || out.Upgrade == nil {
			t.Fatal(err)
		}
		between(t, v, out.Upgrade.ID)
		if _, err := v.DecideUpgrade(ctx, out.Upgrade.ID, true); !errors.Is(err, context.Canceled) || len(repo.saved) != 0 || len(repo.copies) != 0 {
			t.Errorf("%s: %v, %d saves, copies %v", name, err, len(repo.saved), repo.copies)
		}
	}
}

// A folder that cannot replace the vault safely offers a copy, also for a login on the same format and outside a conflict.
func TestUpgrade_UnsafeStorageOffersCopy(t *testing.T) {
	v, repo := onV1(t)
	repo.checkErr = apperror.New(apperror.VaultUnsafeStorage, "")
	out, err := v.AddEntry(ctx, vault.EntryInput{Kind: vault.KindLogin, Title: "L"})
	if err != nil || out.Upgrade == nil || out.Upgrade.Reason != vault.ReasonStorage || out.Upgrade.To != vault.FormatLogin {
		t.Fatalf("unsafe: %+v %v", out, err)
	}
	if _, err := v.DecideUpgrade(ctx, out.Upgrade.ID, true); !errors.Is(err, context.Canceled) {
		t.Errorf("a storage request was approved in place: %v", err)
	}
	was := v.Location()
	if _, err := v.SaveAsCopy(ctx, out.Upgrade.ID, ""); err != nil || v.Location() != was || len(repo.copies) != 0 {
		t.Errorf("cancelled copy: %v, location %q", err, v.Location())
	}
	if _, err := v.SaveAsCopy(ctx, out.Upgrade.ID, "file:///tmp/new.sandi"); !errors.Is(err, context.Canceled) {
		t.Errorf("a cancelled request worked again: %v", err)
	}
	// Nothing became a retained edit: a backup is still allowed.
	if _, err := v.BeginBackup(ctx, false, false); err != nil {
		t.Errorf("backup after a blocked save: %v", err)
	}

	out, _ = v.AddEntry(ctx, vault.EntryInput{Kind: vault.KindLogin, Title: "L"})
	repo.saveErr = apperror.New(apperror.VaultExists, "")
	if _, err := v.SaveAsCopy(ctx, out.Upgrade.ID, "file:///tmp/new.sandi"); !apperror.Is(err, apperror.VaultExists) || v.Location() != was || v.State() != vault.StateUnlocked {
		t.Errorf("failed copy: %v, location %q, %s", err, v.Location(), v.State())
	}
	repo.saveErr = nil
	out, _ = v.AddEntry(ctx, vault.EntryInput{Kind: vault.KindLogin, Title: "L"})
	done, err := v.SaveAsCopy(ctx, out.Upgrade.ID, "file:///tmp/new.sandi")
	if err != nil || done.Moved != "file:///tmp/new.sandi" || v.Location() != done.Moved || done.Entry.Title != "L" {
		t.Errorf("copy: %+v %v, location %q", done, err, v.Location())
	}
}

// Without its separate copy of the old vault the upgrade stops and offers a copy elsewhere instead.
func TestUpgrade_BackupFailedOffersCopy(t *testing.T) {
	v, repo := onV1(t)
	out, _ := v.AddEntry(ctx, textInput)
	repo.saveErr = apperror.New(apperror.VaultUpgradeBackupFailed, "")
	again, err := v.DecideUpgrade(ctx, out.Upgrade.ID, true)
	if err != nil || again.Upgrade == nil || again.Upgrade.Reason != vault.ReasonStorage || again.Upgrade.ID == out.Upgrade.ID {
		t.Fatalf("%+v %v", again, err)
	}
	if got, _ := v.Summaries(""); len(got) != 0 {
		t.Error("the change was kept although nothing was saved")
	}
}

// Keep mine asks again when it would replace an older-format file, and declining goes back to the conflict.
func TestUpgrade_ConflictKeepsAsking(t *testing.T) {
	v, repo := unlocked(t)
	repo.saveErr = apperror.New(apperror.VaultChangedOnDisk, "")
	if _, err := v.AddEntry(ctx, textInput); !apperror.Is(err, apperror.VaultChangedOnDisk) {
		t.Fatal(err)
	}
	repo.saveErr = nil
	repo.format = vault.FormatLogin
	out, err := v.KeepMine(ctx)
	if err != nil || out.Upgrade == nil || v.State() != vault.StateConflict {
		t.Fatalf("keep mine over v1: %+v %v %s", out, err, v.State())
	}
	if _, err := v.DecideUpgrade(ctx, out.Upgrade.ID, false); err != nil || v.State() != vault.StateConflict || v.PendingChange() != "Added Codes" {
		t.Errorf("declined: %v, %s, %q", err, v.State(), v.PendingChange())
	}
	out, _ = v.KeepMine(ctx)
	if _, err := v.DecideUpgrade(ctx, out.Upgrade.ID, true); err != nil || v.State() != vault.StateUnlocked || len(repo.savedOver) != 1 || v.PendingChange() != "" {
		t.Errorf("approved: %v, %s, %d saves over", err, v.State(), len(repo.savedOver))
	}
}
