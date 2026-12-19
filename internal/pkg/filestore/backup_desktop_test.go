//go:build !android

package filestore

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/herryg91/sandi/internal/pkg/apperror"
)

func TestBackupDesktopNoReplace(t *testing.T) {
	for _, cancel := range []bool{false, true} {
		folder := t.TempDir()
		name := "Sandi-2026-12-19-1504.sandi"
		existing := filepath.Join(folder, name)
		calls := 0
		var competingWrite error
		loc, err := (Desktop{}).SaveBackup(context.Background(), FileURI(folder), name, []byte("snapshot"), func() bool {
			calls++
			if calls == 1 {
				competingWrite = os.WriteFile(existing, []byte("keep"), 0600)
			}
			return !cancel || calls == 1
		})
		if competingWrite != nil {
			t.Fatal(competingWrite)
		}
		b, readErr := os.ReadFile(existing)
		if readErr != nil || string(b) != "keep" {
			t.Fatalf("existing file changed: %q %v", b, readErr)
		}
		if cancel {
			if !errors.Is(err, context.Canceled) || loc != "" {
				t.Fatalf("cancel: %q %v", loc, err)
			}
		} else {
			want := filepath.Join(folder, "Sandi-2026-12-19-1504 (2).sandi")
			if err != nil || loc != FileURI(want) {
				t.Fatalf("save: %q %v", loc, err)
			}
			b, err := os.ReadFile(want)
			if err != nil || string(b) != "snapshot" {
				t.Fatalf("copy: %q %v", b, err)
			}
		}
		files, err := os.ReadDir(folder)
		if err != nil || len(files) != 1+btoi(!cancel) {
			t.Fatalf("unexpected staging files: %v %v", files, err)
		}
	}
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

func TestBackupDesktopBoundedSource(t *testing.T) {
	file := filepath.Join(t.TempDir(), "source.sandi")
	if err := os.WriteFile(file, []byte("12345"), 0600); err != nil {
		t.Fatal(err)
	}
	_, err := (Desktop{}).ReadBackupSource(context.Background(), FileURI(file), 4)
	if !apperror.Is(err, apperror.VaultUnreadable) {
		t.Fatalf("oversize: %v", err)
	}
}

func TestBackupDesktopPublishFailures(t *testing.T) {
	const name = "Sandi-2026-12-19-1504.sandi"
	for _, tc := range []struct {
		title    string
		occupied int
		last     error
		want     apperror.Code
		attempts int
	}{
		{"unsupported", 0, errNoExclusiveMove, apperror.BackupFolderUnsupported, 1},
		{"uncertain, after collision", 1, errors.New("lost volume response"), apperror.BackupUnconfirmed, 2},
		{"all names occupied", backupCandidates, nil, apperror.BackupSaveFailed, backupCandidates},
		{"third candidate", 2, nil, "", 3},
	} {
		t.Run(tc.title, func(t *testing.T) {
			attempts := 0
			got, err := publishBackupCandidates(context.Background(), name, func() bool { return true }, func(candidate string) error {
				if candidate != backupCandidate(name, attempts) {
					t.Fatalf("candidate %d: %q", attempts, candidate)
				}
				attempts++
				if attempts <= tc.occupied {
					return os.ErrExist
				}
				return tc.last
			})
			if attempts != tc.attempts {
				t.Fatalf("attempts %d, want %d", attempts, tc.attempts)
			}
			if tc.want == "" {
				if err != nil || got != "Sandi-2026-12-19-1504 (3).sandi" {
					t.Fatalf("result %q: %v", got, err)
				}
			} else if got != "" || !apperror.Is(err, tc.want) {
				t.Fatalf("result %q: %v, want %s", got, err, tc.want)
			}
		})
	}
}

func TestBackupDesktopUnavailableFolder(t *testing.T) {
	name := "Sandi-2026-12-19-1504.sandi"
	folder := filepath.Join(t.TempDir(), "gone")
	_, err := (Desktop{}).SaveBackup(context.Background(), FileURI(folder), name, []byte("fixture"), func() bool { return true })
	if !apperror.Is(err, apperror.BackupSaveFailed) {
		t.Fatalf("missing directory: %v", err)
	}
}

func TestBackupDesktopSymlinkAndReadOnly(t *testing.T) {
	const name = "Sandi-2026-12-19-1504.sandi"
	root := t.TempDir()
	target := filepath.Join(root, "keep")
	if err := os.WriteFile(target, []byte("preserve"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Run("existing symlink", func(t *testing.T) {
		dir := t.TempDir()
		link := filepath.Join(dir, name)
		if err := os.Symlink(target, link); err != nil {
			t.Skipf("cannot create symlink on this host: %v", err)
		}
		loc, err := (Desktop{}).SaveBackup(context.Background(), FileURI(dir), name, []byte("fixture"), func() bool { return true })
		if err != nil || loc == FileURI(link) {
			t.Fatalf("symlink collision: %q %v", loc, err)
		}
		if dst, err := os.Readlink(link); err != nil || dst != target {
			t.Fatalf("symlink changed: %q %v", dst, err)
		}
		if data, err := os.ReadFile(target); err != nil || string(data) != "preserve" {
			t.Fatalf("target changed: %q %v", data, err)
		}
	})
	t.Run("read-only directory", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.Chmod(dir, 0500); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0700) })
		testFile, err := os.Create(filepath.Join(dir, "probe"))
		if err == nil {
			_ = testFile.Close()
			t.Skip("host grants writes despite mode bits")
		}
		if !errors.Is(err, os.ErrPermission) {
			t.Fatal(err)
		}
		_, err = (Desktop{}).SaveBackup(context.Background(), FileURI(dir), name, []byte("fixture"), func() bool { return true })
		if !apperror.Is(err, apperror.BackupSaveFailed) {
			t.Fatalf("read-only directory: %v", err)
		}
	})
}
