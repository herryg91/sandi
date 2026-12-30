//go:build android

package filestore

import (
	"context"
	"os"
	"strings"

	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/saf"
)

// AndroidFiles transfers through the Storage Access Framework, on the device's own storage only.
type AndroidFiles struct{}

func (AndroidFiles) ReadSource(ctx context.Context, loc string, limit int) (string, []byte, error) {
	name, f, err := saf.OpenPicked(loc)
	if err != nil {
		return "", nil, apperror.New(apperror.EntryFileUnreadable, "")
	}
	data, err := readFile(ctx, f, limit)
	if err != nil {
		return "", nil, err
	}
	return name, data, nil
}

func (AndroidFiles) CreateOutput(ctx context.Context, folder, name, vaultLoc string) (Output, error) {
	invalid := apperror.New(apperror.DownloadTargetInvalid, "")
	if !saf.PickedFolder(folder) || !SafeName(name) || ofVault(name, saf.Name(vaultLoc)) {
		return nil, invalid
	}
	docs, err := saf.List(folder)
	if err != nil {
		return nil, apperror.New(apperror.DownloadFailed, "")
	}
	for _, d := range docs {
		// Shared storage does not tell letter cases apart.
		if strings.EqualFold(d.Name, name) {
			return nil, apperror.New(apperror.DownloadExists, "")
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	// The provider makes a new document each time, never one that exists; it renames it if name is taken by now.
	d, exact, err := saf.CreateExact(folder, name)
	if err != nil && d.Loc == "" {
		return nil, apperror.New(apperror.DownloadFailed, "")
	}
	if err != nil || !exact {
		if removeDocument(folder, d.Loc) != nil {
			return nil, apperror.New(apperror.DownloadUncertain, "")
		}
		return nil, invalid
	}
	out := &document{folder: folder, doc: d}
	if out.file, err = saf.OpenDocument(d.Loc, "w"); err == nil {
		out.made, err = out.file.Stat()
	}
	if err == nil && out.made.Mode().IsRegular() && out.made.Size() == 0 {
		return out, nil
	}
	if out.Discard() != nil {
		return nil, apperror.New(apperror.DownloadUncertain, "")
	}
	return nil, apperror.New(apperror.DownloadFailed, "")
}

// document is a new document in a picked folder.
type document struct {
	folder string
	doc    saf.Doc
	file   *os.File
	made   os.FileInfo
}

func (d *document) Write(p []byte) (int, error) { return d.file.Write(p) }

func (d *document) Commit() error {
	if err := d.file.Sync(); err != nil {
		return err
	}
	return d.file.Close()
}

func (d *document) Discard() error {
	if d.file == nil || d.made == nil {
		return errLost
	}
	// Compared while the new file is still open: shared storage may use its number again after that.
	now, err := saf.OpenDocument(d.doc.Loc, "r")
	if err != nil {
		_ = d.file.Close()
		return errLost
	}
	info, err := now.Stat()
	_ = now.Close()
	_ = d.file.Close()
	if err != nil || !os.SameFile(info, d.made) {
		return errLost
	}
	return removeDocument(d.folder, d.doc.Loc)
}
