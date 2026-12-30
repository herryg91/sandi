package filestore

import (
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/herryg91/sandi/internal/pkg/apperror"
)

// Transfer moves one ordinary file into or out of the app. It is separate from Store and BackupStore: what
// it touches is plaintext, so it leaves no temporary file, no backup and no copy to share.
type Transfer interface {
	// ReadSource returns the name and the bytes of a file, 1 to limit of them; the caller zeroes data.
	ReadSource(ctx context.Context, loc string, limit int) (name string, data []byte, err error)
	// CreateOutput makes a new empty file in folder. It never opens a file that exists, and refuses the
	// names that saves of the vault at vaultLoc use.
	CreateOutput(ctx context.Context, folder, name, vaultLoc string) (Output, error)
}

// Output is a new file that is still being written.
type Output interface {
	io.Writer
	// Commit flushes and closes the finished file.
	Commit() error
	// Discard closes and removes the file and checks that it is gone. An error means that something may remain.
	Discard() error
}

// errLost: the new file is not where it was made, so it cannot be removed.
var errLost = errors.New("filestore: the new file is gone or is another file")

// chunk is how much is written between two looks at live.
const chunk = 16 << 10

// Put writes data to out in parts while live says yes. Unless all of it is written, the file is removed:
// context.Canceled and DOWNLOAD_FAILED mean that no file is left, DOWNLOAD_UNCERTAIN that one may be.
func Put(out Output, data []byte, live func() bool) error {
	err := context.Canceled
	for live() {
		if len(data) == 0 {
			if out.Commit() == nil {
				return nil
			}
			err = apperror.New(apperror.DownloadFailed, "")
			break
		}
		n, werr := out.Write(data[:min(chunk, len(data))])
		if werr != nil || n <= 0 {
			err = apperror.New(apperror.DownloadFailed, "")
			break
		}
		data = data[n:]
	}
	if out.Discard() != nil {
		return apperror.New(apperror.DownloadUncertain, "")
	}
	return err
}

// SafeName reports whether every system Sandi runs on can use name as it is for one new file: no path, no
// device, no alternate stream, nothing that a system drops or shows as another name.
func SafeName(name string) bool {
	if name == "" || len(name) > 255 || !utf8.ValidString(name) || strings.ContainsAny(name, `/\:*?"<>|`) ||
		strings.HasPrefix(name, " ") || strings.HasSuffix(name, " ") || strings.HasSuffix(name, ".") {
		return false
	}
	for _, r := range name {
		switch {
		case r < 0x20, r >= 0x7f && r < 0xa0, r == 0x2028, r == 0x2029, r == 0xfeff:
			return false
		case r == 0x200e, r == 0x200f, r == 0x061c, r >= 0x202a && r <= 0x202e, r >= 0x2066 && r <= 0x2069:
			// Marks that turn the reading direction can show "exe.txt" for "txt.exe".
			return false
		}
	}
	base, _, _ := strings.Cut(strings.ToUpper(name), ".")
	switch base = strings.TrimRight(base, " "); base {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$", "CLOCK$":
		return false
	}
	if port, found := strings.CutPrefix(base, "COM"); found || strings.HasPrefix(base, "LPT") {
		if !found {
			port = base[3:]
		}
		return utf8.RuneCountInString(port) != 1 || !strings.ContainsAny(port, "0123456789¹²³")
	}
	return true
}

// ofVault reports whether name is the vault file's name or one that is made from it, in any letter case.
func ofVault(name, vaultName string) bool {
	name, vaultName = strings.ToLower(strings.TrimPrefix(name, ".")), strings.ToLower(vaultName)
	return vaultName != "" && (name == vaultName || strings.HasPrefix(name, vaultName+"."))
}

// readFile returns the content of a regular file, 1 to limit bytes that did not change while they were
// read, and closes it.
func readFile(ctx context.Context, f *os.File, limit int) ([]byte, error) {
	unreadable := apperror.New(apperror.EntryFileUnreadable, "")
	before, err := f.Stat()
	if err != nil || !before.Mode().IsRegular() {
		_ = f.Close()
		return nil, unreadable
	}
	data, err := readWhole(ctx, f, limit)
	after, serr := f.Stat()
	cerr := f.Close()
	if err != nil {
		return nil, err
	}
	// A size smaller than what was read is only a wrong hint; anything else means that the file changed or broke off.
	if serr != nil || cerr != nil || after.Size() != before.Size() || !after.ModTime().Equal(before.ModTime()) || int64(len(data)) < after.Size() {
		clear(data)
		return nil, unreadable
	}
	return data, nil
}

// readWhole reads r to its end into one buffer, which it zeroes unless it holds 1 to limit bytes.
func readWhole(ctx context.Context, r io.Reader, limit int) ([]byte, error) {
	buf := make([]byte, limit+1)
	n := 0
	var err error
	for idle := 0; err == nil && n < len(buf) && idle < 100; idle++ {
		if err = ctx.Err(); err != nil {
			break
		}
		var got int
		if got, err = r.Read(buf[n:]); got > 0 {
			idle = 0
		}
		n += got
	}
	switch {
	case ctx.Err() != nil:
		err = ctx.Err()
	case n > limit:
		err = apperror.New(apperror.EntrySecretTooLarge, "File exceeds the 256 KB limit")
	case err != io.EOF:
		err = apperror.New(apperror.EntryFileUnreadable, "")
	case n == 0:
		err = apperror.New(apperror.EntrySecretRequired, "An empty file cannot be saved")
	default:
		return buf[:n], nil
	}
	clear(buf)
	return nil, err
}
