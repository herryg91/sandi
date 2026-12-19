package filestore

import (
	"bytes"
	"context"
	"errors"
	"syscall"
	"testing"

	"github.com/herryg91/sandi/internal/pkg/apperror"
)

type testDownload struct {
	*bytes.Buffer
	short bool
	flush error
}

func (f testDownload) Write(p []byte) (int, error) {
	if f.short {
		p = p[:len(p)-1]
	}
	return f.Buffer.Write(p)
}

func (f testDownload) Sync() error  { return f.flush }
func (f testDownload) Close() error { return nil }

func TestPendingDownloadPublication(t *testing.T) {
	interrupted := errors.New("interrupted")
	for _, tc := range []struct {
		label                     string
		short, corrupt, cancelled bool
		flush, publishErr         error
		actual                    string
		code                      apperror.Code
		publish, remove           bool
	}{
		{label: "name collision", actual: "fixture (1).sandi", publish: true},
		{label: "short write", short: true, code: apperror.BackupSaveFailed, remove: true},
		{label: "interrupted flush", flush: interrupted, code: apperror.BackupSaveFailed, remove: true},
		{label: "storage full", flush: syscall.ENOSPC, code: apperror.BackupSaveFailed, remove: true},
		{label: "changed staged bytes", corrupt: true, code: apperror.BackupSaveFailed, remove: true},
		{label: "cancel before publication", cancelled: true, remove: true},
		{label: "ambiguous publication", publishErr: interrupted, code: apperror.BackupUnconfirmed, publish: true},
		{label: "unverifiable name", actual: "unexpected", code: apperror.BackupUnconfirmed, publish: true},
	} {
		t.Run(tc.label, func(t *testing.T) {
			const row, folder, name = "new-pending-row", "Download/Sandi/", "fixture.sandi"
			data := []byte("encrypted fixture bytes")
			w := new(bytes.Buffer)
			published, removed, checks := false, false, 0
			store := pendingDownloadStore{
				create: func(dir, proposed string) (string, error) {
					if dir != folder || proposed != name {
						t.Fatalf("unexpected destination %q %q", dir, proposed)
					}
					return row, nil
				},
				open: func(id, mode string) (downloadFile, error) {
					if id != row {
						t.Fatalf("opened unrelated row %q", id)
					}
					if mode == "w" {
						return testDownload{Buffer: w, short: tc.short, flush: tc.flush}, nil
					}
					b := bytes.Clone(w.Bytes())
					if tc.corrupt {
						b[0] ^= 1
					}
					return testDownload{Buffer: bytes.NewBuffer(b)}, nil
				},
				remove: func(id string) {
					if id != row {
						t.Fatalf("removed unrelated row %q", id)
					}
					removed = true
				},
				publish: func(id, dir string, size int64) (string, error) {
					if id != row || dir != folder || size != int64(len(data)) || !bytes.Equal(w.Bytes(), data) {
						t.Fatal("publication did not receive the verified row")
					}
					published = true
					return tc.actual, tc.publishErr
				},
			}
			actual, err := savePendingDownload(context.Background(), store, folder, name, data, func() bool {
				checks++
				return checks == 1 || !tc.cancelled
			})
			switch {
			case tc.cancelled && (!errors.Is(err, context.Canceled) || actual != ""):
				t.Fatalf("cancellation %q: %v", actual, err)
			case tc.code != "" && (!apperror.Is(err, tc.code) || actual != ""):
				t.Fatalf("failure %q: %v", actual, err)
			case !tc.cancelled && tc.code == "" && (err != nil || actual != tc.actual):
				t.Fatalf("success %q: %v", actual, err)
			}
			if published != tc.publish || removed != tc.remove {
				t.Fatalf("publish=%v remove=%v", published, removed)
			}
		})
	}
}
