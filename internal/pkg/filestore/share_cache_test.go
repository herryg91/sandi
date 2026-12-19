package filestore

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/herryg91/sandi/internal/pkg/apperror"
)

func TestShareCacheUsesBootScopedElapsedTime(t *testing.T) {
	const started, boot = 321, 8
	for _, tc := range []struct {
		name  string
		clock backupClock
		want  bool
	}{
		{"created", backupClock{boot, started}, true},
		{"delay across background grace", backupClock{boot, started + 35_000}, true},
		{"sleep included and last millisecond", backupClock{boot, started + backupAccessMillis - 1}, true},
		{"expired", backupClock{boot, started + backupAccessMillis}, false},
		{"reboot with higher elapsed", backupClock{boot + 1, started + 2_000}, false},
		{"unavailable boot count", backupClock{-1, started + 2_000}, false},
		{"decreasing elapsed", backupClock{boot, started - 1}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.clock.allows(boot, started); got != tc.want {
				t.Fatalf("allowed=%v want=%v", got, tc.want)
			}
		})
	}
}

func TestShareCacheStageLaunchAndSweep(t *testing.T) {
	const name = "Sandi-2026-12-19-1504.sandi"
	fixture := []byte("synthetic encrypted fixture")
	cache := t.TempDir()
	clock := backupClock{1, 840000}
	authorized := true
	var snapshot string
	launch := func(uri, title string, guard func() bool) error {
		token := strings.TrimPrefix(uri, backupAuthority)
		if !shareTokenPattern.MatchString(token) || title != name {
			t.Fatalf("handoff: %q %q", uri, title)
		}
		snapshot = filepath.Join(cache, "vault-shares", token)
		if data, err := os.ReadFile(filepath.Join(snapshot, "snapshot")); err != nil || string(data) != string(fixture) {
			t.Fatalf("staging: %q %v", data, err)
		}
		if !guard() {
			return context.Canceled
		}
		return nil
	}
	if err := stageBackupShare(context.Background(), cache, clock, name, fixture, func() bool { return authorized }, launch); err != nil {
		t.Fatal(err)
	}

	// Reopening ignores wall-clock file timestamps and relies on the boot clock.
	for _, at := range []time.Time{time.Unix(1, 0), time.Unix(3_000_000_000, 0)} {
		if err := os.Chtimes(filepath.Join(snapshot, "ready"), at, at); err != nil {
			t.Fatal(err)
		}
		sweepBackupCache(cache, backupClock{clock.boot, clock.elapsed + 35000}, func(string) { t.Fatal("live grant revoked") })
	}
	if _, err := os.Stat(snapshot); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(snapshot, "snapshot")); err != nil {
		t.Fatal(err)
	}
	var revoked []string
	sweepBackupCache(cache, clock, func(uri string) { revoked = append(revoked, uri) })
	if len(revoked) != 1 {
		t.Fatalf("evicted copy grant: %v", revoked)
	}

	for _, tc := range []struct {
		label  string
		cancel bool
	}{
		{"lock during staging", true}, {"chooser failure", false},
	} {
		t.Run(tc.label, func(t *testing.T) {
			authorized = true
			err := stageBackupShare(context.Background(), cache, clock, name, fixture, func() bool { return authorized }, func(uri, title string, guard func() bool) error {
				authorized = !tc.cancel
				if !guard() {
					return context.Canceled
				}
				return errors.New("receiver unavailable")
			})
			if tc.cancel && !errors.Is(err, context.Canceled) || !tc.cancel && !apperror.Is(err, apperror.BackupShareUnavailable) {
				t.Fatalf("handoff failure: %v", err)
			}
			items, readErr := os.ReadDir(filepath.Join(cache, "vault-shares"))
			if readErr != nil || len(items) != 0 {
				t.Fatalf("cache cleanup: %v %v", items, readErr)
			}
		})
	}
}

func TestShareCacheRevokesExpiredAndPreviousBootSnapshots(t *testing.T) {
	const name = "Sandi-2026-12-19-1504.sandi"
	start := backupClock{boot: 7, elapsed: 1000}
	for _, tc := range []struct {
		label string
		clock backupClock
	}{
		{"expired", backupClock{boot: 7, elapsed: start.elapsed + backupAccessMillis}},
		{"previous boot", backupClock{boot: 8, elapsed: start.elapsed + 100}},
	} {
		t.Run(tc.label, func(t *testing.T) {
			cache := t.TempDir()
			var uri string
			if err := stageBackupShare(context.Background(), cache, start, name, []byte("fixture"), func() bool { return true },
				func(stagedURI, _ string, _ func() bool) error {
					uri = stagedURI
					return nil
				}); err != nil {
				t.Fatal(err)
			}
			var revoked []string
			sweepBackupCache(cache, tc.clock, func(value string) { revoked = append(revoked, value) })
			files, err := os.ReadDir(filepath.Join(cache, "vault-shares"))
			if len(revoked) != 1 || revoked[0] != uri || err != nil || len(files) != 0 {
				t.Fatalf("sweep: revoked %v, remaining %v, error %v", revoked, files, err)
			}
		})
	}
}
