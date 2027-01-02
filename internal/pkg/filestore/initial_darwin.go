//go:build !ios

package filestore

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/herryg91/sandi/internal/pkg/apperror"
	"golang.org/x/sys/unix"
)

var _ InitialWriter = Desktop{}

type initialOperations struct {
	write func(*os.File, []byte) (int, error)
	sync  func(*os.File) error
	close func(*os.File) error
	move  func(*os.File, string, string) error
	read  func(*os.File, int64) ([]byte, error)
}

func realInitialOperations() initialOperations {
	return initialOperations{
		write: (*os.File).Write,
		sync:  (*os.File).Sync,
		close: (*os.File).Close,
		move:  publishBackup,
		read: func(file *os.File, limit int64) ([]byte, error) {
			return io.ReadAll(io.LimitReader(file, limit))
		},
	}
}

func (Desktop) WriteInitial(loc string, data []byte, homeChild string) error {
	return writeInitial(loc, data, homeChild, realInitialOperations())
}

func writeInitial(loc string, data []byte, homeChild string, ops initialOperations) error {
	unavailable := apperror.New(apperror.VaultFolderUnavailable, "")
	failed := apperror.New(apperror.VaultCreateFailed, "")
	unconfirmed := apperror.New(apperror.VaultCreateUnconfirmed, "")
	u, err := url.Parse(loc)
	if err != nil || u.Scheme != "file" || u.Host != "" || u.User != nil || u.Opaque != "" ||
		u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || strings.Contains(loc, "#") ||
		!filepath.IsAbs(u.Path) || strings.Contains(strings.ToLower(u.EscapedPath()), "%2f") ||
		strings.IndexByte(u.Path, 0) >= 0 || strings.HasSuffix(u.Path, "/") || filepath.Clean(u.Path) != u.Path ||
		homeChild == "" || homeChild == "." || homeChild == ".." || strings.ContainsAny(homeChild, "/\x00") {
		return unavailable
	}
	parent, leaf := filepath.Dir(u.Path), filepath.Base(u.Path)
	homePath, homeErr := os.UserHomeDir()
	atDefault := homeErr == nil && filepath.IsAbs(homePath) && parent == filepath.Join(homePath, homeChild)

	var fd int
	flags := unix.O_RDONLY | unix.O_DIRECTORY | unix.O_CLOEXEC
	if atDefault {
		homeFD, err := unix.Open(homePath, flags, 0)
		if err != nil {
			return initialWriteError(err, unavailable)
		}
		defer func() { _ = unix.Close(homeFD) }()
		fd, err = unix.Openat(homeFD, homeChild, flags|unix.O_NOFOLLOW, 0)
		if errors.Is(err, fs.ErrNotExist) {
			if err := unix.Mkdirat(homeFD, homeChild, 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
				return initialWriteError(err, failed)
			}
			if err := unix.Fsync(homeFD); err != nil {
				return initialWriteError(err, failed)
			}
			fd, err = unix.Openat(homeFD, homeChild, flags|unix.O_NOFOLLOW, 0)
		}
		if err != nil {
			return initialWriteError(err, unavailable)
		}
	} else {
		fd, err = unix.Open(parent, flags, 0)
		if err != nil {
			return initialWriteError(err, unavailable)
		}
	}
	dir := os.NewFile(uintptr(fd), parent)
	defer func() { _ = dir.Close() }()
	parentInfo, err := dir.Stat()
	if err != nil {
		return unavailable
	}
	parentStillCurrent := func() bool {
		stat := os.Stat
		if atDefault {
			stat = os.Lstat
		}
		current, err := stat(parent)
		return err == nil && current.IsDir() && os.SameFile(parentInfo, current)
	}
	if !parentStillCurrent() {
		return unavailable
	}

	stage := ".sandi-create-" + randomBackupID() + ".tmp"
	stageFD, err := unix.Openat(fd, stage, unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_CLOEXEC, 0o600)
	if err != nil {
		return initialWriteError(err, failed)
	}
	stageFile := os.NewFile(uintptr(stageFD), filepath.Join(parent, stage))
	var identity unix.Stat_t
	if err := unix.Fstat(stageFD, &identity); err != nil {
		_ = stageFile.Close()
		return failed
	}
	sameEntry := func(name string) bool {
		var current unix.Stat_t
		return unix.Fstatat(fd, name, &current, unix.AT_SYMLINK_NOFOLLOW) == nil && current.Dev == identity.Dev && current.Ino == identity.Ino && current.Mode&unix.S_IFMT == unix.S_IFREG
	}
	published := false
	defer func() {
		if !published && sameEntry(stage) {
			_ = unix.Unlinkat(fd, stage, 0)
		}
	}()
	n, writeErr := ops.write(stageFile, data)
	syncErr := ops.sync(stageFile)
	closeErr := ops.close(stageFile)
	if err := errors.Join(writeErr, syncErr, closeErr); err != nil || n != len(data) {
		return initialWriteError(err, failed)
	}
	if !parentStillCurrent() || !sameEntry(stage) {
		return unavailable
	}
	if err := ops.move(dir, stage, leaf); err != nil {
		switch {
		case errors.Is(err, fs.ErrExist):
			return apperror.New(apperror.VaultExists, "")
		case errors.Is(err, errNoExclusiveMove):
			return apperror.New(apperror.VaultCreateUnsupported, "")
		default:
			return initialWriteError(err, failed)
		}
	}
	published = true
	if err := ops.sync(dir); err != nil {
		return unconfirmed
	}
	resultFD, err := unix.Openat(fd, leaf, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return unconfirmed
	}
	result := os.NewFile(uintptr(resultFD), leaf)
	defer func() { _ = result.Close() }()
	var current unix.Stat_t
	if err := unix.Fstat(resultFD, &current); err != nil || current.Dev != identity.Dev || current.Ino != identity.Ino || current.Mode&unix.S_IFMT != unix.S_IFREG {
		return unconfirmed
	}
	got, err := ops.read(result, int64(len(data))+1)
	if err != nil || !bytes.Equal(got, data) || !parentStillCurrent() || !sameEntry(leaf) {
		return unconfirmed
	}
	return nil
}

func initialWriteError(err, fallback error) error {
	if errors.Is(err, fs.ErrPermission) || errors.Is(err, unix.EROFS) {
		return apperror.New(apperror.VaultNoWritePermission, "")
	}
	return fallback
}
