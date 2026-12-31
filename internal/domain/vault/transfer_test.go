package vault_test

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
)

// withFiles is an unlocked vault with files to choose from.
func withFiles(t *testing.T) (vault.IVault, *fakeRepo) {
	v, repo := unlocked(t)
	repo.files = map[vault.Location][]byte{"a.key": []byte("first"), "b.key": []byte("second!")}
	return v, repo
}

// upload chooses source for a form, as the picker does, and fails the test if it is refused.
func upload(t *testing.T, v vault.IVault, editor, slot uint64, saved *vault.ID, source vault.Location) (vault.UploadRequest, vault.FileDraft) {
	t.Helper()
	req, err := v.BeginUpload(editor, slot, saved)
	if err != nil {
		t.Fatal(err)
	}
	draft, err := v.FinishUpload(context.Background(), req.ID, source)
	if err != nil {
		t.Fatal(err)
	}
	return req, draft
}

// addFile saves a secret file and returns the item and its credential.
func addFile(t *testing.T, v vault.IVault, source vault.Location) (item, credential vault.ID) {
	t.Helper()
	_, draft := upload(t, v, 0, 0, nil, source)
	out, err := v.AddItem(context.Background(), vault.ItemInput{Title: "Key", Credentials: []vault.CredentialInput{{Kind: vault.KindFile, FileDraft: draft.ID, Name: "File"}}})
	if err != nil {
		t.Fatal(err)
	}
	return out.Item.ID, out.Item.Credentials[0].ID
}

func TestUpload_DraftIsSavedUnderItsReservedID(t *testing.T) {
	v, repo := withFiles(t)
	form, first := upload(t, v, 0, 0, nil, "a.key")
	_, second := upload(t, v, form.Editor, form.Slot, nil, "b.key")
	if first.ID == second.ID || second.Name != "b.key" || second.Size != 7 {
		t.Fatalf("drafts %+v and %+v", first, second)
	}
	if _, err := v.AddItem(ctx, vault.ItemInput{Title: "Key", Credentials: []vault.CredentialInput{{Kind: vault.KindFile, FileDraft: first.ID, Name: "File"}}}); !apperror.Is(err, apperror.ItemFileUnreadable) {
		t.Errorf("a replaced draft was accepted: %v", err)
	}
	// A failed check keeps the draft for the next try.
	if _, err := v.AddItem(ctx, vault.ItemInput{Credentials: []vault.CredentialInput{{Kind: vault.KindFile, FileDraft: second.ID, Name: "File"}}}); !apperror.Is(err, apperror.ItemTitleRequired) {
		t.Errorf("no title: %v", err)
	}
	out, err := v.AddItem(ctx, vault.ItemInput{Title: "Key", Credentials: []vault.CredentialInput{{Kind: vault.KindFile, FileDraft: second.ID, Name: "File"}}})
	if err != nil {
		t.Fatal(err)
	}
	e, _ := v.Item(out.Item.ID)
	// The fake refuses to open a value under another owner, so this proves the ID it was sealed for.
	body, err := repo.Reveal(vault.SecretOwner{ID: e.Credentials[0].ID, Field: vault.SecretFile}, e.Credentials[0].File)
	if err != nil || string(body) != "second!" || e.Credentials[0].FileSize != 7 {
		t.Errorf("stored %q, %d bytes, %v", body, e.Credentials[0].FileSize, err)
	}
	if _, err := v.AddItem(ctx, vault.ItemInput{Title: "Again", Credentials: []vault.CredentialInput{{Kind: vault.KindFile, FileDraft: second.ID, Name: "File"}}}); !apperror.Is(err, apperror.ItemFileUnreadable) {
		t.Errorf("a saved draft was used again: %v", err)
	}
}

func TestUpload_RejectedReplacementKeepsTheDraft(t *testing.T) {
	v, repo := withFiles(t)
	form, draft := upload(t, v, 0, 0, nil, "a.key")
	req, err := v.BeginUpload(form.Editor, form.Slot, nil)
	if err != nil {
		t.Fatal(err)
	}
	repo.stageErr = apperror.New(apperror.ItemSecretTooLarge, "")
	if _, err := v.FinishUpload(ctx, req.ID, "b.key"); !apperror.Is(err, apperror.ItemSecretTooLarge) {
		t.Fatalf("an oversized file: %v", err)
	}
	repo.stageErr = nil
	// Cancelling another selection keeps it, too.
	req, _ = v.BeginUpload(form.Editor, form.Slot, nil)
	v.CancelTransfer(req.ID)
	if _, err := v.FinishUpload(ctx, req.ID, "b.key"); !errors.Is(err, context.Canceled) {
		t.Errorf("a cancelled selection answered: %v", err)
	}
	out, err := v.AddItem(ctx, vault.ItemInput{Title: "Key", Credentials: []vault.CredentialInput{{Kind: vault.KindFile, FileDraft: draft.ID, Name: "File"}}})
	if err != nil {
		t.Fatalf("the earlier draft is gone: %v", err)
	}

	// On an edit without a draft the stored file stays.
	id := out.Item.ID
	before, _ := v.Item(id)
	saved := before.Credentials[0].ID
	req, err = v.BeginUpload(0, 0, &saved)
	if err != nil {
		t.Fatal(err)
	}
	repo.stageErr = apperror.New(apperror.ItemSecretTooLarge, "")
	_, _ = v.FinishUpload(ctx, req.ID, "b.key")
	if _, err := v.UpdateItem(ctx, id, vault.ItemEdit{Title: "Renamed", Credential: &vault.CredentialInput{Kind: vault.KindFile, Name: "File"}}); err != nil {
		t.Fatal(err)
	}
	after, _ := v.Item(id)
	if after.Title != "Renamed" || !bytes.Equal(after.Credentials[0].File, before.Credentials[0].File) || !bytes.Equal(after.Credentials[0].FileName, before.Credentials[0].FileName) || after.Credentials[0].FileSize != before.Credentials[0].FileSize {
		t.Error("a title edit after a refused file changed the stored file")
	}
	repo.stageErr = nil
	_, draft = upload(t, v, 0, 0, &saved, "b.key")
	if _, err := v.UpdateItem(ctx, id, vault.ItemEdit{Title: "Renamed", Credential: &vault.CredentialInput{Kind: vault.KindFile, FileDraft: draft.ID, Name: "File"}}); err != nil {
		t.Fatal(err)
	}
	if after, _ = v.Item(id); after.Credentials[0].FileSize != 7 || bytes.Equal(after.Credentials[0].FileName, before.Credentials[0].FileName) {
		t.Error("the replacement is not both the name and the bytes")
	}
}

// Every answer that comes after something else happened is refused and stages nothing.
func TestUpload_LateAnswers(t *testing.T) {
	for name, tc := range map[string]struct {
		before, during func(v vault.IVault, req vault.UploadRequest)
	}{
		"twice":           {before: func(v vault.IVault, req vault.UploadRequest) { _, _ = v.FinishUpload(ctx, req.ID, "a.key") }},
		"newer selection": {before: func(v vault.IVault, req vault.UploadRequest) { _, _ = v.BeginUpload(req.Editor, req.Slot, nil) }},
		"other form":      {before: func(v vault.IVault, _ vault.UploadRequest) { _, _ = v.BeginUpload(0, 0, nil) }},
		"closed form":     {before: func(v vault.IVault, req vault.UploadRequest) { v.CloseEditor(req.Editor) }},
		"lock":            {before: func(v vault.IVault, _ vault.UploadRequest) { v.Lock() }},
		"new session": {before: func(v vault.IVault, _ vault.UploadRequest) {
			_ = v.Open(ctx, "file:///tmp/pwd.sandi", nil)
		}},
		"changed vault": {before: func(v vault.IVault, _ vault.UploadRequest) {
			_, _ = v.UpdateSettings(ctx, vault.DefaultSettings)
		}},
		"lock while reading":   {during: func(v vault.IVault, _ vault.UploadRequest) { v.Lock() }},
		"cancel while reading": {during: func(v vault.IVault, req vault.UploadRequest) { v.CancelTransfer(req.ID) }},
		"close while reading":  {during: func(v vault.IVault, req vault.UploadRequest) { v.CloseEditor(req.Editor) }},
	} {
		t.Run(name, func(t *testing.T) {
			v, repo := withFiles(t)
			req, err := v.BeginUpload(0, 0, nil)
			if err != nil {
				t.Fatal(err)
			}
			if tc.before != nil {
				tc.before(v, req)
			}
			repo.onStage = func() {
				if tc.during != nil {
					tc.during(v, req)
				}
			}
			if draft, err := v.FinishUpload(ctx, req.ID, "b.key"); !errors.Is(err, context.Canceled) || draft.ID != 0 {
				t.Errorf("accepted %+v, %v", draft, err)
			}
		})
	}
}

func TestUpload_FormsAndKinds(t *testing.T) {
	v, _ := withFiles(t)
	login, err := v.AddItem(ctx, vault.ItemInput{Title: "Login", Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, Name: "User password"}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := v.BeginUpload(0, 0, &login.Item.Credentials[0].ID); !apperror.Is(err, apperror.ItemKindInvalid) {
		t.Errorf("a file for a login: %v", err)
	}
	if _, err := v.BeginUpload(99, 0, nil); !errors.Is(err, context.Canceled) {
		t.Errorf("an unknown form: %v", err)
	}
	id, _ := addFile(t, v, "a.key")
	// A draft made for a new credential cannot replace another credential's file.
	_, draft := upload(t, v, 0, 0, nil, "b.key")
	if _, err := v.UpdateItem(ctx, id, vault.ItemEdit{Title: "Key", Credential: &vault.CredentialInput{Kind: vault.KindFile, FileDraft: draft.ID, Name: "File"}}); !apperror.Is(err, apperror.ItemFileUnreadable) {
		t.Errorf("a draft of another form was accepted: %v", err)
	}
	v.Lock()
	if _, err := v.BeginUpload(0, 0, nil); !apperror.Is(err, apperror.VaultLocked) {
		t.Errorf("a selection on a locked vault: %v", err)
	}
}

// Declining an upgrade, or a write that is refused, gives the draft back to the form.
func TestUpload_DraftSurvivesADeclinedUpgrade(t *testing.T) {
	v, repo := withFiles(t)
	repo.format = vault.FormatLogin
	_, draft := upload(t, v, 0, 0, nil, "a.key")
	in := vault.ItemInput{Title: "Key", Credentials: []vault.CredentialInput{{Kind: vault.KindFile, FileDraft: draft.ID, Name: "File"}}}
	out, err := v.AddItem(ctx, in)
	if err != nil || out.Upgrade == nil {
		t.Fatalf("no upgrade question: %+v, %v", out, err)
	}
	if _, err := v.DecideUpgrade(ctx, out.Upgrade.ID, false); err != nil && !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if out, err = v.AddItem(ctx, in); err != nil || out.Upgrade == nil {
		t.Fatalf("the draft is gone after No: %+v, %v", out, err)
	}
	if out, err = v.DecideUpgrade(ctx, out.Upgrade.ID, true); err != nil {
		t.Fatal(err)
	}
	if e, err := v.Item(out.Item.ID); err != nil || e.Credentials[0].FileSize != 5 {
		t.Errorf("saved %d bytes, %v", e.Credentials[0].FileSize, err)
	}
}

func TestDownload_OneApprovalOneFile(t *testing.T) {
	v, repo := withFiles(t)
	id, file := addFile(t, v, "a.key")
	if _, err := v.BeginDownload(ctx, file, []byte("wrong")); !apperror.Is(err, apperror.DownloadPasswordInvalid) {
		t.Fatalf("a wrong password: %v", err)
	}
	req, err := v.BeginDownload(ctx, file, []byte(master))
	if err != nil || req.Name != "a.key" {
		t.Fatalf("%+v, %v", req, err)
	}
	if err := v.FinishDownload(ctx, req.ID, "folder", "b.key"); err != nil {
		t.Fatal(err)
	}
	item, _ := v.Item(id)
	if len(repo.downloads) != 1 || repo.downloads[0].Name != "b.key" || repo.downloads[0].Folder != "folder" || repo.downloads[0].Credential.ID != item.Credentials[0].ID {
		t.Fatalf("%+v", repo.downloads)
	}
	if err := v.FinishDownload(ctx, req.ID, "folder", "c.key"); !errors.Is(err, context.Canceled) {
		t.Errorf("the approval worked twice: %v", err)
	}
	// A failed try uses the approval up as well.
	req, _ = v.BeginDownload(ctx, file, []byte(master))
	repo.onDownload = func(vault.DownloadOperation) error { return apperror.New(apperror.DownloadExists, "") }
	if err := v.FinishDownload(ctx, req.ID, "folder", "b.key"); !apperror.Is(err, apperror.DownloadExists) {
		t.Fatal(err)
	}
	if err := v.FinishDownload(ctx, req.ID, "folder", "c.key"); !errors.Is(err, context.Canceled) || len(repo.downloads) != 2 {
		t.Errorf("a failed approval worked again: %v", err)
	}
}

func TestDownload_NeedsASavedFile(t *testing.T) {
	v, repo := withFiles(t)
	id, file := addFile(t, v, "a.key")
	login, _ := v.AddItem(ctx, vault.ItemInput{Title: "Login", Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, Name: "User password"}}})
	if _, err := v.BeginDownload(ctx, login.Item.Credentials[0].ID, []byte(master)); !apperror.Is(err, apperror.ItemKindInvalid) {
		t.Errorf("a login: %v", err)
	}
	if _, err := v.BeginDownload(ctx, vault.ID{99}, []byte(master)); !apperror.Is(err, apperror.CredentialNotFound) {
		t.Errorf("an unknown credential: %v", err)
	}
	repo.saveErr = apperror.New(apperror.VaultSaveFailed, "")
	if out, _ := v.UpdateItem(ctx, id, vault.ItemEdit{Title: "Renamed", Credential: &vault.CredentialInput{Kind: vault.KindFile, Name: "File"}}); !out.Retained {
		t.Fatal("the failed change is not retained")
	}
	if _, err := v.BeginDownload(ctx, file, []byte(master)); !apperror.Is(err, apperror.BackupUnsaved) {
		t.Errorf("with a change not saved: %v", err)
	}
	repo.saveErr = apperror.New(apperror.VaultChangedOnDisk, "")
	_, _ = v.UpdateItem(ctx, id, vault.ItemEdit{Title: "Renamed", Credential: &vault.CredentialInput{Kind: vault.KindFile, Name: "File"}})
	if _, err := v.BeginDownload(ctx, file, []byte(master)); !apperror.Is(err, apperror.VaultChangedOnDisk) {
		t.Errorf("in a conflict: %v", err)
	}
	v.Lock()
	if _, err := v.BeginDownload(ctx, file, []byte(master)); !apperror.Is(err, apperror.VaultLocked) {
		t.Errorf("on a locked vault: %v", err)
	}
}

func TestDownload_StopsWhenTheSessionChanges(t *testing.T) {
	for name, stop := range map[string]func(v vault.IVault, id uint64){
		"cancel":        func(v vault.IVault, id uint64) { v.CancelTransfer(id) },
		"lock":          func(v vault.IVault, _ uint64) { v.Lock() },
		"new session":   func(v vault.IVault, _ uint64) { _ = v.Open(ctx, "file:///tmp/pwd.sandi", nil) },
		"changed vault": func(v vault.IVault, _ uint64) { _, _ = v.UpdateSettings(ctx, vault.DefaultSettings) },
	} {
		t.Run(name, func(t *testing.T) {
			v, repo := withFiles(t)
			_, file := addFile(t, v, "a.key")
			req, err := v.BeginDownload(ctx, file, []byte(master))
			if err != nil {
				t.Fatal(err)
			}
			stop(v, req.ID)
			if err := v.FinishDownload(ctx, req.ID, "folder", "a.key"); !errors.Is(err, context.Canceled) || len(repo.downloads) != 0 {
				t.Errorf("before the write: %v, %d downloads", err, len(repo.downloads))
			}
			if name == "lock" {
				if err := v.Open(ctx, "file:///tmp/pwd.sandi", nil); err != nil {
					t.Fatal(err)
				}
			}
			req, err = v.BeginDownload(ctx, file, []byte(master))
			if err != nil {
				t.Fatal(err)
			}
			repo.onDownload = func(op vault.DownloadOperation) error {
				if !op.Authorize() {
					t.Error("a live download is not authorized")
				}
				stop(v, req.ID)
				if op.Authorize() {
					t.Error("still authorized while writing")
				}
				return context.Canceled
			}
			_ = v.FinishDownload(ctx, req.ID, "folder", "a.key")
			if len(repo.downloads) != 1 {
				t.Errorf("%d downloads", len(repo.downloads))
			}
		})
	}
}

func TestUpload_IndependentSlots(t *testing.T) {
	v, repo := withFiles(t)
	credentials := make([]vault.CredentialInput, 0, vault.MaxCredentials)
	var editor, firstSlot uint64
	for i := range vault.MaxCredentials {
		req, err := v.BeginUpload(editor, 0, nil)
		if err != nil {
			t.Fatal(err)
		}
		editor = req.Editor
		if i == 0 {
			firstSlot = req.Slot
		}
		draft, err := v.FinishUpload(ctx, req.ID, "a.key")
		if err != nil {
			t.Fatal(err)
		}
		credentials = append(credentials, vault.CredentialInput{Kind: vault.KindFile, Name: "File", FileDraft: draft.ID})
	}
	req, err := v.BeginUpload(editor, firstSlot, nil)
	if err != nil {
		t.Fatal(err)
	}
	replaced, err := v.FinishUpload(ctx, req.ID, "b.key")
	if err != nil {
		t.Fatal(err)
	}
	credentials[0].FileDraft = replaced.ID
	last, err := v.BeginUpload(editor, firstSlot, nil)
	if err != nil {
		t.Fatal(err)
	}
	repo.onStage = func() { v.CloseSlot(editor, firstSlot) }
	if _, err = v.FinishUpload(ctx, last.ID, "b.key"); !errors.Is(err, context.Canceled) {
		t.Fatalf("a read survived closing its slot: %v", err)
	}
	repo.onStage = nil
	if _, err := v.FinishUpload(ctx, last.ID, "b.key"); !errors.Is(err, context.Canceled) {
		t.Fatalf("a late result reopened a slot: %v", err)
	}
	out, err := v.AddItem(ctx, vault.ItemInput{Title: "Files", Credentials: credentials[1:]})
	if err != nil || len(out.Item.Credentials) != 19 {
		t.Fatalf("closing one slot spoiled other files: %+v %v", out, err)
	}
	req, err = v.BeginUpload(0, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	v.CloseEditor(req.Editor)
	if _, err := v.FinishUpload(ctx, req.ID, "a.key"); !errors.Is(err, context.Canceled) {
		t.Fatalf("editor closed with a live request: %v", err)
	}
}
