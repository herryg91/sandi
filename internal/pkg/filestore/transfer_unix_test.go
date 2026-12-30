//go:build (linux && !android) || darwin

package filestore

import (
	"context"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/herryg91/sandi/internal/pkg/apperror"
)

// A pipe or a device is refused at once, without waiting for whoever is on the other side.
func TestFilesReadSource_NotAFile(t *testing.T) {
	pipe := filepath.Join(t.TempDir(), "pipe")
	if err := syscall.Mkfifo(pipe, 0o600); err != nil {
		t.Skip(err)
	}
	for _, p := range []string{pipe, "/dev/zero"} {
		done := make(chan error, 1)
		go func() {
			_, _, err := Files{}.ReadSource(context.Background(), FileURI(p), 8)
			done <- err
		}()
		select {
		case err := <-done:
			if !apperror.Is(err, apperror.EntryFileUnreadable) {
				t.Errorf("%s: %v", p, err)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("%s: still waiting", p)
		}
	}
}

// Without permission to write in the folder nothing is made, and the cleanup of a folder that turned read-only is uncertain.
func TestFilesCreateOutput_ReadOnlyFolder(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root writes anywhere")
	}
	dir := t.TempDir()
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	out, err := Files{}.CreateOutput(context.Background(), FileURI(dir), "key", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	if err := Put(out, []byte("key"), func() bool { return false }); !apperror.Is(err, apperror.DownloadUncertain) {
		t.Errorf("a file that cannot be removed: %v", err)
	}
	if _, err := (Files{}).CreateOutput(context.Background(), FileURI(dir), "other", ""); !apperror.Is(err, apperror.DownloadFailed) {
		t.Errorf("a read-only folder: %v", err)
	}
}
