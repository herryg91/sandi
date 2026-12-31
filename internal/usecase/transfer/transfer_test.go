package transfer

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
)

// fakeVault keeps the calls that reach the domain.
type fakeVault struct {
	vault.IVault
	uploads, downloads []string
	cancelled, closed  []uint64
	slots              [][2]uint64
	master             string
	downloadCredential vault.ID
	err                error
}

func (v *fakeVault) BeginUpload(editor, slot uint64, _ *vault.ID) (vault.UploadRequest, error) {
	return vault.UploadRequest{ID: 2, Editor: max(editor, 1), Slot: max(slot, 3)}, v.err
}

func (v *fakeVault) FinishUpload(_ context.Context, _ uint64, source vault.Location) (vault.FileDraft, error) {
	v.uploads = append(v.uploads, string(source))
	return vault.FileDraft{ID: 3, Name: "id.key", Size: 4}, v.err
}

func (v *fakeVault) BeginDownload(_ context.Context, id vault.ID, master []byte) (vault.DownloadRequest, error) {
	v.downloadCredential = id
	v.master = string(master)
	return vault.DownloadRequest{ID: 4, Name: "id.key"}, v.err
}

func (v *fakeVault) FinishDownload(_ context.Context, _ uint64, folder vault.Location, name string) error {
	v.downloads = append(v.downloads, string(folder)+"/"+name)
	return v.err
}
func (v *fakeVault) CancelTransfer(id uint64) { v.cancelled = append(v.cancelled, id) }
func (v *fakeVault) CloseSlot(editor, slot uint64) {
	v.slots = append(v.slots, [2]uint64{editor, slot})
}
func (v *fakeVault) CloseEditor(editor uint64) { v.closed = append(v.closed, editor) }

func TestUpload(t *testing.T) {
	ctx := context.Background()
	v := &fakeVault{}
	u := New(v)
	req, err := u.BeginUpload(ctx, 0, 0, nil)
	if err != nil || req != (vault.UploadRequest{ID: 2, Editor: 1, Slot: 3}) {
		t.Fatalf("%+v, %v", req, err)
	}
	if draft, err := u.FinishUpload(ctx, req.ID, "file:///a"); err != nil || draft != (vault.FileDraft{ID: 3, Name: "id.key", Size: 4}) {
		t.Errorf("%+v, %v", draft, err)
	}
	if _, err := u.FinishUpload(ctx, 9, ""); !apperror.Is(err, apperror.ItemFileUnreadable) || len(v.uploads) != 1 || len(v.cancelled) != 1 {
		t.Errorf("no source: %v, read %v, cancelled %v", err, v.uploads, v.cancelled)
	}
	u.Cancel(7)
	u.CloseEditor(req.Editor)
	if len(v.cancelled) != 2 || v.cancelled[1] != 7 || len(v.closed) != 1 || v.closed[0] != 1 {
		t.Errorf("cancelled %v, closed %v", v.cancelled, v.closed)
	}
	if u.CloseSlot(1, 3); len(v.slots) != 1 || v.slots[0] != [2]uint64{1, 3} {
		t.Errorf("closed files %v", v.slots)
	}
	stopped, stop := context.WithCancel(ctx)
	stop()
	if _, err := u.BeginUpload(stopped, 0, 0, nil); !errors.Is(err, context.Canceled) {
		t.Errorf("stopped: %v", err)
	}
}

func TestDownload_PasswordIsZeroed(t *testing.T) {
	for _, refused := range []error{nil, apperror.New(apperror.DownloadPasswordInvalid, ""), context.Canceled} {
		v := &fakeVault{err: refused}
		master := []byte("test-only-not-a-real-password")
		_, err := New(v).BeginDownload(context.Background(), vault.ID{1}, master)
		if !errors.Is(err, refused) || v.master != "test-only-not-a-real-password" || v.downloadCredential != (vault.ID{1}) {
			t.Errorf("%v: %v", refused, err)
		}
		if !bytes.Equal(master, make([]byte, len(master))) {
			t.Errorf("%v: the password is still there", refused)
		}
	}
}

func TestDownload_Outcomes(t *testing.T) {
	ctx := context.Background()
	for name, tc := range map[string]struct {
		err  error
		want DownloadOutcome
		code apperror.Code
	}{
		"done":      {nil, DownloadCompleted, ""},
		"stopped":   {context.Canceled, DownloadStopped, ""},
		"uncertain": {apperror.New(apperror.DownloadUncertain, ""), DownloadUncertain, ""},
		"taken":     {apperror.New(apperror.DownloadExists, ""), DownloadStopped, apperror.DownloadExists},
		"failed":    {apperror.New(apperror.DownloadFailed, ""), DownloadStopped, apperror.DownloadFailed},
	} {
		got, err := New(&fakeVault{err: tc.err}).FinishDownload(ctx, 4, "folder", "id.key")
		if got != tc.want || (tc.code == "") != (err == nil) || tc.code != "" && !apperror.Is(err, tc.code) {
			t.Errorf("%s: %v, %v", name, got, err)
		}
	}
	v := &fakeVault{}
	for _, target := range [][2]string{{"", "id.key"}, {"folder", ""}} {
		if _, err := New(v).FinishDownload(ctx, 4, vault.Location(target[0]), target[1]); !apperror.Is(err, apperror.DownloadTargetInvalid) {
			t.Errorf("%v: %v", target, err)
		}
	}
	if len(v.downloads) != 0 || len(v.cancelled) != 2 {
		t.Errorf("without a target: downloads %v, cancelled %v", v.downloads, v.cancelled)
	}
}
