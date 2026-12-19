package filestore

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/herryg91/sandi/internal/pkg/apperror"
)

const backupAuthority = "content://io.github.herryg91.sandi.backups/"
const backupAccessMillis = 3_600_000

var shareTokenPattern = regexp.MustCompile(`^[a-f0-9]{32}$`)

type backupClock struct {
	boot    int32
	elapsed int64
}

func (c backupClock) allows(boot int32, start int64) bool {
	return boot >= 0 && boot == c.boot && start >= 0 && c.elapsed >= start && c.elapsed-start < backupAccessMillis
}

func sweepBackupCache(cache string, clock backupClock, revoke func(string)) {
	if clock.boot < 0 || clock.elapsed < 0 {
		return
	}
	root := filepath.Join(cache, "vault-shares")
	items, err := os.ReadDir(root)
	if err != nil {
		return
	}
	for _, item := range items {
		if !item.IsDir() || !shareTokenPattern.MatchString(item.Name()) {
			continue
		}
		dir := filepath.Join(root, item.Name())
		meta, err := os.Open(filepath.Join(dir, "ready"))
		if err == nil {
			var storedBoot int32
			var start int64
			var name string
			_, err = fmt.Fscan(bufio.NewReader(meta), &storedBoot, &start, &name)
			_ = meta.Close()
			if err == nil && clock.allows(storedBoot, start) && backupName.MatchString(name) {
				if stat, err := os.Lstat(filepath.Join(dir, "snapshot")); err == nil && stat.Mode().IsRegular() {
					continue
				}
			}
		}
		revoke(backupAuthority + item.Name())
		_ = os.RemoveAll(dir)
	}
}

func stageBackupShare(ctx context.Context, cache string, clock backupClock, name string, data []byte, authorize func() bool, launch func(string, string, func() bool) error) error {
	if ctx.Err() != nil || !authorize() {
		return context.Canceled
	}
	if !backupName.MatchString(name) || !clock.allows(clock.boot, clock.elapsed) {
		return apperror.New(apperror.BackupShareUnavailable, "")
	}
	root := filepath.Join(cache, "vault-shares")
	if err := os.MkdirAll(root, 0700); err != nil {
		return apperror.New(apperror.BackupShareUnavailable, "")
	}
	token := randomBackupID()
	dir := filepath.Join(root, token)
	if err := os.Mkdir(dir, 0700); err != nil {
		return apperror.New(apperror.BackupShareUnavailable, "")
	}
	launched := false
	defer func() {
		if !launched {
			_ = os.RemoveAll(dir)
		}
	}()
	if err := os.WriteFile(filepath.Join(dir, "snapshot"), data, 0600); err != nil {
		return apperror.New(apperror.BackupShareUnavailable, "")
	}
	metadata := []byte(fmt.Sprintf("%d\n%d\n%s\n", clock.boot, clock.elapsed, name))
	staged := filepath.Join(dir, "metadata")
	if err := os.WriteFile(staged, metadata, 0600); err != nil {
		return apperror.New(apperror.BackupShareUnavailable, "")
	}
	if err := os.Rename(staged, filepath.Join(dir, "ready")); err != nil {
		return apperror.New(apperror.BackupShareUnavailable, "")
	}
	if err := launch(backupAuthority+token, name, authorize); err != nil {
		if ctx.Err() != nil || !authorize() {
			return context.Canceled
		}
		return apperror.New(apperror.BackupShareUnavailable, "")
	}
	launched = true
	return nil
}
