package safekeeping_test

import (
	"testing"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/usecase/safekeeping"
)

// A login offers what it has: no Reveal or Copy without a password, never a download, and no other type's field.
func TestLogin_ViewActions(t *testing.T) {
	empty := vault.Item{ID: item.ID, Title: "Router", Credentials: []vault.Credential{{ID: item.ID, Kind: vault.KindLogin}}}
	for name, tc := range map[string]struct {
		item vault.Item
		can  bool
	}{"with a password": {item, true}, "without": {empty, false}} {
		u := safekeeping.New(&fakeVault{other: &tc.item}, &fakePref{}, &fakeClip{})
		v, err := u.Credential(ctx, item.ID)
		if err != nil || v.CanReveal != tc.can || v.CanCopy != tc.can || v.CanDownload || v.FileName != "" || v.FileSize != 0 {
			t.Errorf("%s: %+v, %v", name, v, err)
		}
	}
	// A password can be copied where a secret text cannot, as in the released app.
	clip := &fakeClip{unguarded: true}
	u := safekeeping.New(&fakeVault{}, &fakePref{}, clip)
	if _, err := u.Copy(ctx, item.ID, safekeeping.CopyFieldPassword); err != nil || string(clip.value) != "fake-password" {
		t.Errorf("copy without a guarded clipboard: %q, %v", clip.value, err)
	}
	clip.value = nil
	if _, err := u.Copy(ctx, item.ID, safekeeping.CopyFieldText); err == nil || clip.value != nil {
		t.Errorf("a login gave its text: %q, %v", clip.value, err)
	}
}
