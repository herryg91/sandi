package safekeeping_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/usecase/safekeeping"
)

// Every pair of kind and field that is not listed is refused before the clipboard is touched.
func TestText_CopyAllowlist(t *testing.T) {
	kinds := map[vault.CredentialKind]vault.Item{
		vault.KindLogin: {ID: item.ID, Credentials: []vault.Credential{{ID: item.ID, Kind: vault.KindLogin, Username: "sam", Password: vault.Secret("sealed")}}},
		vault.KindText:  {ID: item.ID, Credentials: []vault.Credential{{ID: item.ID, Kind: vault.KindText, Text: vault.Secret("sealed")}}},
		vault.KindFile:  {ID: item.ID, Credentials: []vault.Credential{{ID: item.ID, Kind: vault.KindFile, File: vault.Secret("sealed"), FileName: vault.Secret("sealed")}}},
	}
	allowed := map[vault.CredentialKind]map[safekeeping.CopyField]string{
		vault.KindLogin: {safekeeping.CopyFieldUsername: "Username", safekeeping.CopyFieldPassword: "Password"},
		vault.KindText:  {safekeeping.CopyFieldText: "Secret text"},
	}
	for kind, e := range kinds {
		for _, field := range []safekeeping.CopyField{safekeeping.CopyFieldUsername, safekeeping.CopyFieldPassword, safekeeping.CopyFieldText, "file", "filename", "notes", ""} {
			fv, clip := &fakeVault{clipClear: 10 * time.Second, other: &e}, &fakeClip{}
			n, err := safekeeping.New(fv, &fakePref{}, clip).Copy(ctx, item.ID, field)
			if want := allowed[kind][field]; want != "" {
				if err != nil || n.What != want || len(clip.value) == 0 || time.Until(n.ClearsAt) > 10*time.Second {
					t.Errorf("kind %d, %q: %+v %v", kind, field, n, err)
				}
				continue
			}
			if !apperror.Is(err, apperror.ItemKindInvalid) || clip.value != nil || len(fv.revealed) != 0 {
				t.Errorf("kind %d, %q: %v, clipboard %q, %d fields opened", kind, field, err, clip.value, len(fv.revealed))
			}
		}
	}
}

func TestText_CopyFailures(t *testing.T) {
	text := vault.Item{ID: item.ID, Credentials: []vault.Credential{{ID: item.ID, Kind: vault.KindText, Text: vault.Secret("sealed")}}}
	denied := apperror.New(apperror.ClipboardUnavailable, "")
	fv := &fakeVault{other: &text}
	u := safekeeping.New(fv, &fakePref{}, &fakeClip{err: denied})
	if n, err := u.Copy(ctx, item.ID, safekeeping.CopyFieldText); !apperror.Is(err, apperror.ClipboardUnavailable) || !n.ClearsAt.IsZero() {
		t.Errorf("a refused clipboard: %+v %v", n, err)
	}
	if !bytes.Equal(fv.revealed[0], make([]byte, len(fv.revealed[0]))) {
		t.Error("the opened text was not zeroed after a failed copy")
	}
	// Where a copy cannot be cleared safely, text is not copied and the views offer no Copy.
	fv, clip := &fakeVault{other: &text}, &fakeClip{unguarded: true}
	u = safekeeping.New(fv, &fakePref{}, clip)
	if _, err := u.Copy(ctx, item.ID, safekeeping.CopyFieldText); !apperror.Is(err, apperror.ClipboardUnavailable) || clip.value != nil || len(fv.revealed) != 0 {
		t.Errorf("text copied to an unguarded clipboard: %v", err)
	}
	if v, err := u.Credential(ctx, item.ID); err != nil || v.CanCopy || !v.CanReveal || u.CanCopy(text.Credentials[0].Summary()) {
		t.Errorf("view on an unguarded clipboard: %+v %v", v, err)
	}
}

// Each view offers the actions of its kind; a file shows its name and size and nothing of its bytes.
func TestText_ViewActions(t *testing.T) {
	for name, c := range map[string]struct {
		e                        vault.Item
		reveal, copyIt, download bool
		file                     string
	}{
		"login":              {vault.Item{Credentials: []vault.Credential{{Kind: vault.KindLogin, Password: vault.Secret("sealed")}}}, true, true, false, ""},
		"login, no password": {vault.Item{Credentials: []vault.Credential{{Kind: vault.KindLogin}}}, false, false, false, ""},
		"text":               {vault.Item{Credentials: []vault.Credential{{Kind: vault.KindText, Text: vault.Secret("sealed")}}}, true, true, false, ""},
		"file":               {vault.Item{Credentials: []vault.Credential{{Kind: vault.KindFile, FileName: vault.Secret("sealed"), File: vault.Secret("sealed"), FileSize: 7}}}, false, false, true, "fake-filename"},
	} {
		c.e.ID = item.ID
		c.e.Credentials[0].ID = item.ID
		fv := &fakeVault{other: &c.e}
		v, err := safekeeping.New(fv, &fakePref{}, &fakeClip{}).Credential(ctx, item.ID)
		if err != nil || v.CanReveal != c.reveal || v.CanCopy != c.copyIt || v.CanDownload != c.download || v.FileName != c.file || v.FileSize != c.e.Credentials[0].FileSize {
			t.Errorf("%s: %+v %v", name, v, err)
		}
		for _, b := range fv.revealed {
			if string(b) == "fake-file" {
				t.Errorf("%s: the view opened the file's bytes", name)
			}
		}
	}
}

func TestText_ShortCredentialCanCopyOnAndroid(t *testing.T) {
	parent := item
	pin := vault.Credential{ID: vault.ID{2}, Kind: vault.KindText, Name: "PIN", Text: vault.Secret("sealed"), Short: true}
	codes := vault.Credential{ID: vault.ID{3}, Kind: vault.KindText, Name: "Recovery codes", Text: vault.Secret("sealed")}
	parent.Credentials = append(append([]vault.Credential{}, item.Credentials...), pin, codes)
	for _, guarded := range []bool{true, false} {
		fv, clip := &fakeVault{other: &parent}, &fakeClip{unguarded: !guarded}
		u := safekeeping.New(fv, &fakePref{}, clip)
		view, err := u.Credential(ctx, pin.ID)
		if err != nil || view.Username != "" || !view.CanCopy || !u.CanCopy(pin.Summary()) {
			t.Fatalf("PIN view: %+v, %v", view, err)
		}
		if n, err := u.Copy(ctx, pin.ID, safekeeping.CopyFieldText); err != nil || n.What != "PIN" || string(clip.value) != "fake-text" {
			t.Fatalf("PIN copy: %+v, %v", n, err)
		}
		if u.CanCopy(codes.Summary()) != guarded {
			t.Errorf("multiline text copying did not respect the clipboard")
		}
	}
}
