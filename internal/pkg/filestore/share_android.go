//go:build android

package filestore

import (
	"context"
	"sync"

	"github.com/herryg91/sandi/internal/pkg/androidx"
	"github.com/herryg91/sandi/internal/pkg/apperror"
)

var backupCacheMu sync.Mutex

func CleanupShares() {
	backupCacheMu.Lock()
	defer backupCacheMu.Unlock()
	cache, boot, elapsed, err := androidx.BackupCacheInfo()
	if err == nil {
		sweepBackupCache(cache, backupClock{boot: boot, elapsed: elapsed}, androidx.RevokeBackupURI)
	}
}

func (Android) ShareBackup(ctx context.Context, name string, data []byte, authorize func() bool) error {
	backupCacheMu.Lock()
	defer backupCacheMu.Unlock()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	cache, boot, elapsed, err := androidx.BackupCacheInfo()
	if err != nil {
		return apperror.New(apperror.BackupShareUnavailable, "")
	}
	clock := backupClock{boot: boot, elapsed: elapsed}
	sweepBackupCache(cache, clock, androidx.RevokeBackupURI)
	return stageBackupShare(ctx, cache, clock, name, data, authorize, androidx.ShareBackupURI)
}
