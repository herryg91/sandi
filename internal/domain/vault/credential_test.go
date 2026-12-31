package vault_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
)

func TestCredentials_ChangeOrderAndDelete(t *testing.T) {
	v, repo := unlocked(t)
	login := vault.CredentialInput{Kind: vault.KindLogin, Name: "User password", Username: "demo", Password: []byte("sample")}
	out, err := v.AddItem(ctx, vault.ItemInput{Title: "Demo bank", Credentials: []vault.CredentialInput{login}})
	if err != nil {
		t.Fatal(err)
	}
	id, loginID := out.Item.ID, out.Item.Credentials[0].ID
	if _, err := v.DeleteCredential(ctx, loginID); !apperror.Is(err, apperror.ItemCredentialRequired) {
		t.Fatalf("deleting the only credential: %v", err)
	}
	pin := vault.CredentialInput{Kind: vault.KindText, Name: "PIN", Text: []byte("1234")}
	out, err = v.AddCredential(ctx, id, pin)
	if err != nil {
		t.Fatal(err)
	}
	pinID := out.Item.Credentials[1].ID
	before := repo.disk.Items[0]
	for _, order := range [][]vault.ID{{loginID}, {pinID, pinID}, {pinID, {255}}} {
		if _, err := v.UpdateItem(ctx, id, vault.ItemEdit{Title: before.Title, Order: order}); err == nil {
			t.Fatalf("accepted invalid order %v", order)
		}
	}
	out, err = v.UpdateItem(ctx, id, vault.ItemEdit{Title: before.Title, Order: []vault.ID{pinID, loginID}})
	if err != nil || out.Item.Credentials[0].ID != pinID || len(repo.reveals) != 0 {
		t.Fatalf("ordering: %+v, %v, opened %v", out, err, repo.reveals)
	}
	pin.Name, pin.Text = "Backup PIN", nil
	if _, err := v.UpdateCredential(ctx, pinID, pin); err != nil {
		t.Fatal(err)
	}
	after := repo.disk.Items[0]
	if !reflect.DeepEqual(after.Credentials[1], before.Credentials[0]) ||
		!reflect.DeepEqual(after.Credentials[0].Text, before.Credentials[1].Text) {
		t.Fatal("editing the PIN changed a different value")
	}
	if _, err := v.DeleteCredential(ctx, pinID); err != nil {
		t.Fatal(err)
	}
	if got := repo.disk.Items[0].Credentials; len(got) != 1 || !reflect.DeepEqual(got[0], before.Credentials[0]) {
		t.Fatal("deleting one credential changed the other")
	}
}

func TestCredentials_LimitAndUnsuccessfulSaves(t *testing.T) {
	v, repo := unlocked(t)
	creds := make([]vault.CredentialInput, vault.MaxCredentials-1)
	for i := range creds {
		creds[i] = vault.CredentialInput{Kind: vault.KindLogin, Name: "User password"}
	}
	out, err := v.AddItem(ctx, vault.ItemInput{Title: "Demo", Credentials: creds})
	if err != nil {
		t.Fatal(err)
	}
	before := repo.disk
	for _, fail := range []error{errors.New("write failed"), apperror.New(apperror.VaultChangedOnDisk, "")} {
		repo.saveErr = fail
		if _, err := v.AddCredential(ctx, out.Item.ID, creds[0]); !errors.Is(err, fail) {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(repo.disk, before) {
			t.Fatal("unsuccessful save changed the persisted item")
		}
	}
	repo.saveErr = nil
	if _, err := v.ReloadTheirs(ctx); err != nil {
		t.Fatal(err)
	}
	repo.format = vault.FormatTyped
	waiting, err := v.AddCredential(ctx, out.Item.ID, creds[0])
	if err != nil || waiting.Upgrade == nil {
		t.Fatalf("upgrade: %+v, %v", waiting, err)
	}
	if _, err := v.DecideUpgrade(ctx, waiting.Upgrade.ID, false); err != nil || !reflect.DeepEqual(repo.disk, before) {
		t.Fatal("declining changed the persisted item")
	}
	waiting, err = v.AddCredential(ctx, out.Item.ID, creds[0])
	if err != nil || waiting.Upgrade == nil {
		t.Fatal("retry did not ask again")
	}
	v.Lock()
	if _, err := v.DecideUpgrade(ctx, waiting.Upgrade.ID, true); err == nil || !reflect.DeepEqual(repo.disk, before) {
		t.Fatal("locking let a pending edit change the persisted item")
	}
	if err := v.Open(ctx, "file:///tmp/pwd.sandi", []byte(master)); err != nil {
		t.Fatal(err)
	}
	repo.format = vault.FormatItems
	if _, err := v.AddCredential(ctx, out.Item.ID, creds[0]); err != nil {
		t.Fatal(err)
	}
	if _, err := v.AddCredential(ctx, out.Item.ID, creds[0]); !apperror.Is(err, apperror.ItemCredentialsFull) {
		t.Fatalf("credential limit: %v", err)
	}
}
