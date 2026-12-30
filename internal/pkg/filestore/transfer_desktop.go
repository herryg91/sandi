//go:build !android

package filestore

import (
	"context"
	"errors"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"syscall"

	"github.com/herryg91/sandi/internal/pkg/apperror"
)

// Files transfers through the os package.
type Files struct{}

// localPath is the path of a file:// location on this computer; a location with a host is another computer's.
func localPath(loc string) (string, bool) {
	u, err := url.Parse(loc)
	if err != nil || u.Host != "" && u.Host != "localhost" {
		return "", false
	}
	p, err := path(loc)
	return p, err == nil && filepath.IsAbs(p)
}

func (Files) ReadSource(ctx context.Context, loc string, limit int) (string, []byte, error) {
	unreadable := apperror.New(apperror.EntryFileUnreadable, "")
	p, ok := localPath(loc)
	if !ok {
		return "", nil, unreadable
	}
	// Looked at before it is opened: opening a pipe waits, and opening a device can do anything.
	if info, err := os.Stat(p); err != nil || !info.Mode().IsRegular() {
		return "", nil, unreadable
	}
	f, err := os.OpenFile(p, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return "", nil, unreadable
	}
	data, err := readFile(ctx, f, limit)
	if err != nil {
		return "", nil, err
	}
	return filepath.Base(p), data, nil
}

func (Files) CreateOutput(ctx context.Context, folder, name, vaultLoc string) (Output, error) {
	invalid := apperror.New(apperror.DownloadTargetInvalid, "")
	dir, ok := localPath(folder)
	vaultName := Desktop{}.Name(vaultLoc)
	if !ok || !SafeName(name) || ofVault(name, vaultName) {
		return nil, invalid
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, invalid
	}
	if err := ctx.Err(); err != nil {
		_ = root.Close()
		return nil, err
	}
	f, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		_ = root.Close()
		// Windows has an error of its own for a name that a folder has.
		if errors.Is(err, fs.ErrExist) || errors.Is(err, syscall.EISDIR) {
			return nil, apperror.New(apperror.DownloadExists, "")
		}
		return nil, apperror.New(apperror.DownloadFailed, "")
	}
	out := &output{root: root, name: name, file: f}
	out.made, err = f.Stat()
	if err != nil {
		if out.Discard() != nil {
			return nil, apperror.New(apperror.DownloadUncertain, "")
		}
		return nil, apperror.New(apperror.DownloadFailed, "")
	}
	// The system may read name as another spelling of a name the vault uses; then both are this new file.
	for _, n := range []string{vaultName, vaultName + ".bak", vaultName + ".tmp"} {
		if other, err := root.Lstat(n); err == nil && os.SameFile(other, out.made) {
			if out.Discard() != nil {
				return nil, apperror.New(apperror.DownloadUncertain, "")
			}
			return nil, invalid
		}
	}
	return out, nil
}

// output is a new file in a folder that stays open, so a folder moved or replaced meanwhile changes nothing.
type output struct {
	root *os.Root
	name string
	file *os.File
	made fs.FileInfo
}

func (o *output) Write(p []byte) (int, error) { return o.file.Write(p) }

func (o *output) Commit() error {
	if err := o.file.Sync(); err != nil {
		return err
	}
	if err := o.file.Close(); err != nil {
		return err
	}
	// Windows cannot open a folder to sync it; the file itself is already on disk.
	if d, err := o.root.Open("."); err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
	_ = o.root.Close()
	return nil
}

func (o *output) Discard() error {
	defer func() { _ = o.root.Close() }()
	_ = o.file.Close()
	now, err := o.root.Lstat(o.name)
	if errors.Is(err, fs.ErrNotExist) {
		// Someone moved or removed it: what was written may live on under another name.
		return errLost
	}
	if err != nil || o.made == nil || !os.SameFile(now, o.made) {
		return errLost
	}
	if err := o.root.Remove(o.name); err != nil {
		return err
	}
	if _, err := o.root.Lstat(o.name); !errors.Is(err, fs.ErrNotExist) {
		return errLost
	}
	return nil
}
