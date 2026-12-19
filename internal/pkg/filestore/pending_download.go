package filestore

import (
	"bytes"
	"context"
	"crypto/sha256"
	"io"
	"strings"

	"github.com/herryg91/sandi/internal/pkg/apperror"
)

type downloadFile interface {
	io.ReadWriteCloser
	Sync() error
}

type pendingDownloadStore struct {
	create  func(folder, name string) (string, error)
	open    func(row, mode string) (downloadFile, error)
	remove  func(row string)
	publish func(row, folder string, size int64) (string, error)
}

func savePendingDownload(ctx context.Context, store pendingDownloadStore, folder, name string, data []byte, authorize func() bool) (string, error) {
	if ctx.Err() != nil || !authorize() {
		return "", context.Canceled
	}
	row, err := store.create(folder, name)
	if err != nil {
		return "", apperror.New(apperror.BackupSaveFailed, "")
	}
	attempted := false
	defer func() {
		if !attempted {
			store.remove(row)
		}
	}()
	f, err := store.open(row, "w")
	if err != nil {
		return "", apperror.New(apperror.BackupSaveFailed, "")
	}
	written, writeErr := f.Write(data)
	syncErr := f.Sync()
	closeErr := f.Close()
	if written != len(data) || writeErr != nil || syncErr != nil || closeErr != nil {
		return "", apperror.New(apperror.BackupSaveFailed, "")
	}

	f, err = store.open(row, "r")
	if err != nil {
		return "", apperror.New(apperror.BackupSaveFailed, "")
	}
	hash := sha256.New()
	size, readErr := io.Copy(hash, io.LimitReader(f, int64(len(data))+1))
	closeErr = f.Close()
	expected := sha256.Sum256(data)
	if readErr != nil || closeErr != nil || size != int64(len(data)) || !bytes.Equal(expected[:], hash.Sum(nil)) {
		return "", apperror.New(apperror.BackupSaveFailed, "")
	}

	if ctx.Err() != nil || !authorize() {
		return "", context.Canceled
	}
	// A failed response can occur after publication. Leave reconciliation to the user.
	attempted = true
	actual, err := store.publish(row, folder, int64(len(data)))
	if err != nil || !strings.HasSuffix(actual, ".sandi") || strings.ContainsAny(actual, "/\\") {
		return "", apperror.New(apperror.BackupUnconfirmed, "")
	}
	return actual, nil
}
