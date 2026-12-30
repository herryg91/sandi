// Package transfer is the business case of bringing a file into the vault and taking a copy of it out again.
package transfer

import (
	"context"

	"github.com/herryg91/sandi/internal/domain/vault"
)

type IUsecase interface {
	// BeginUpload opens a file selection; editor is 0 for a form's first one, and entry the file entry it edits, or nil.
	BeginUpload(ctx context.Context, editor uint64, entry *vault.EntryID) (vault.UploadRequest, error)
	// FinishUpload stages the chosen file for the form's Save. context.Canceled means that the answer came too late.
	FinishUpload(ctx context.Context, id uint64, source vault.Location) (vault.FileDraft, error)
	// BeginDownload checks the master password again, which it zeroes, and allows one download.
	BeginDownload(ctx context.Context, id vault.EntryID, master []byte) (vault.DownloadRequest, error)
	// FinishDownload uses the request up. An error means that nothing was written.
	FinishDownload(ctx context.Context, id uint64, folder vault.Location, name string) (DownloadOutcome, error)
	// Cancel drops a selection or a download that has not finished; an accepted file stays with its form.
	Cancel(id uint64)
	// CloseEditor drops everything a form has chosen.
	CloseEditor(editor uint64)
}

// DownloadOutcome is how a download ended.
type DownloadOutcome uint8

const (
	// DownloadStopped: it was cancelled or the vault locked, and no file is left.
	DownloadStopped DownloadOutcome = iota
	DownloadCompleted
	// DownloadUncertain: it did not finish and a file may remain.
	DownloadUncertain
)

type usecase struct {
	vault vault.IVault
}

func New(v vault.IVault) IUsecase { return &usecase{vault: v} }
