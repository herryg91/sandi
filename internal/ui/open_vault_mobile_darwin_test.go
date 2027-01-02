//go:build !ios

package ui

import (
	"context"
	"testing"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/usecase/access"
)

// slowAccess answers OpenVault when the test says so; any other call panics.
type slowAccess struct {
	access.IUsecase
	answer chan error
}

func (s *slowAccess) OpenVault(_ context.Context, loc vault.Location) (access.LockView, error) {
	return access.LockView{Location: loc, Name: "Work.sandi"}, <-s.answer
}

func (s *slowAccess) Start(context.Context) (access.StartView, error) {
	last := vault.Location("content://drive/last")
	return access.StartView{LastVault: &last}, apperror.New(apperror.VaultUnreadable, "")
}

// On the phone a vault is read off the UI thread, behind a dialog that can be left.
func TestMobileOpenVault(t *testing.T) {
	o := newOpenVaultTest(t)
	slow := &slowAccess{answer: make(chan error, 1)}
	o.app.mobile, o.app.ctx, o.app.toast = true, context.Background(), NewClipboardToast()
	o.app.cases.Access = slow

	o.app.openVault("content://drive/first")
	if !o.says("Opening the vault…") {
		t.Fatal("no progress while the vault is read")
	}
	o.button("Cancel").OnTapped()
	slow.answer <- nil
	o.step()
	if o.app.loc != "" || o.app.dialog != nil {
		t.Fatalf("a cancelled read opened %q", o.app.loc)
	}

	o.app.openVault("content://drive/second")
	slow.answer <- apperror.New(apperror.VaultUnreadable, "")
	o.step()
	if !o.says("Could not open the vault") || o.app.loc != "" {
		t.Fatal("a failed read was not reported")
	}
	o.app.closeDialog()

	// A last vault that cannot be read at launch can be tried again from Welcome.
	o.app.Start()
	var retry *Button
	for _, x := range everything(o.app.Win.Content()) {
		if b, ok := x.(*Button); ok && b.Text == "Try the last vault again" {
			retry = b
		}
	}
	if retry == nil {
		t.Fatal("no way to try the last vault again")
	}
	retry.OnTapped()
	slow.answer <- nil
	o.step()
	if o.app.loc != "content://drive/last" || o.app.dialog != nil {
		t.Fatalf("opened %q", o.app.loc)
	}
}
