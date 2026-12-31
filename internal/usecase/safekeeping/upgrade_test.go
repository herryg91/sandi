package safekeeping_test

import (
	"testing"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/usecase/safekeeping"
)

// The remembered vault moves only after a copy is written: not on a decline, a failure or a renewed prompt.
func TestUpgrade_LastVaultMovesOnlyOnSuccess(t *testing.T) {
	const old, next = "file:///tmp/pwd.sandi", "file:///tmp/new.sandi"
	fv := &fakeVault{copyErr: apperror.New(apperror.VaultExists, "")}
	pref := &fakePref{last: old}
	u := safekeeping.New(fv, pref, &fakeClip{})
	if _, err := u.SaveAsCopy(ctx, 1, next); !apperror.Is(err, apperror.VaultExists) || pref.last != old {
		t.Errorf("failed copy: %v, last %q", err, pref.last)
	}
	fv.copyErr = nil
	if _, err := u.SaveAsCopy(ctx, 1, ""); err != nil || pref.last != old {
		t.Errorf("declined: %v, last %q", err, pref.last)
	}
	if out, err := u.SaveAsCopy(ctx, 1, next); err != nil || out.Moved != next || pref.last != next {
		t.Errorf("copy: %+v %v, last %q", out, err, pref.last)
	}
	for _, approve := range []bool{true, false} {
		if out, err := u.DecideUpgrade(ctx, 1, approve); err != nil || out.Kept != "kept" || fv.decided[len(fv.decided)-1] != approve {
			t.Errorf("decide %v: %+v %v", approve, out, err)
		}
	}
	pref.last = old
	fv.upgrade = &vault.UpgradeRequest{ID: 7}
	for _, choice := range []safekeeping.ConflictChoice{safekeeping.ConflictKeepMine, safekeeping.ConflictSaveCopy} {
		if r, err := u.ResolveConflict(ctx, choice); err != nil || r.Upgrade != fv.upgrade || pref.last != old {
			t.Errorf("%s with a prompt: %+v %v, last %q", choice, r, err, pref.last)
		}
	}
}

func TestUpgrade_ApprovedConflictCopyIsRemembered(t *testing.T) {
	const original, copy = "file:///tmp/old.sandi", "file:///tmp/copy.sandi"
	fv := &fakeVault{approvedCopy: copy, upgrade: &vault.UpgradeRequest{ID: 1}}
	pref := &fakePref{last: original}
	u := safekeeping.New(fv, pref, &fakeClip{})
	result, err := u.ResolveConflict(ctx, safekeeping.ConflictSaveCopy)
	if err != nil || result.Upgrade == nil || pref.last != original {
		t.Fatalf("asking changed the last vault: %+v %v %q", result, err, pref.last)
	}
	if out, err := u.DecideUpgrade(ctx, result.Upgrade.ID, true); err != nil || out.Moved != copy || pref.last != copy {
		t.Errorf("approved copy: %+v %v %q", out, err, pref.last)
	}
}
