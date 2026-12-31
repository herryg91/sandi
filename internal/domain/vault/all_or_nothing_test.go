package vault_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
)

// changes is every operation on items, credentials and folders, for the vault that filled makes.
var changes = map[string]func(vault.IVault, vault.Vault) (vault.SaveOutcome, error){
	"add an item to a new folder": func(v vault.IVault, d vault.Vault) (vault.SaveOutcome, error) {
		return v.AddItem(ctx, vault.ItemInput{Title: "New", Folder: vault.FolderChoice{Name: "New"}, Credentials: textInput.Credentials})
	},
	"edit and order an item": func(v vault.IVault, d vault.Vault) (vault.SaveOutcome, error) {
		bank := d.Items[0]
		return v.UpdateItem(ctx, bank.ID, vault.ItemEdit{Title: "Changed", Order: []vault.ID{bank.Credentials[1].ID, bank.Credentials[0].ID}})
	},
	"delete an item": func(v vault.IVault, d vault.Vault) (vault.SaveOutcome, error) {
		return v.DeleteItem(ctx, d.Items[0].ID)
	},
	"add a credential": func(v vault.IVault, d vault.Vault) (vault.SaveOutcome, error) {
		return v.AddCredential(ctx, d.Items[0].ID, textInput.Credentials[0])
	},
	"edit a credential": func(v vault.IVault, d vault.Vault) (vault.SaveOutcome, error) {
		return v.UpdateCredential(ctx, d.Items[0].Credentials[1].ID, vault.CredentialInput{Kind: vault.KindText, Name: "Changed", Text: []byte("9999")})
	},
	"delete a credential": func(v vault.IVault, d vault.Vault) (vault.SaveOutcome, error) {
		return v.DeleteCredential(ctx, d.Items[0].Credentials[0].ID)
	},
	"add a folder": func(v vault.IVault, _ vault.Vault) (vault.SaveOutcome, error) { return v.AddFolder(ctx, "New") },
	"rename a folder": func(v vault.IVault, d vault.Vault) (vault.SaveOutcome, error) {
		return v.RenameFolder(ctx, d.Folders[0].ID, "Changed")
	},
	"delete a folder and keep its items": func(v vault.IVault, d vault.Vault) (vault.SaveOutcome, error) {
		return v.DeleteFolder(ctx, d.Folders[0].ID, false)
	},
	"delete a folder with its items": func(v vault.IVault, d vault.Vault) (vault.SaveOutcome, error) {
		return v.DeleteFolder(ctx, d.Folders[0].ID, true)
	},
	"move items to a new folder": func(v vault.IVault, d vault.Vault) (vault.SaveOutcome, error) {
		return v.MoveItems(ctx, []vault.ID{d.Items[0].ID, d.Items[1].ID}, vault.FolderChoice{Name: "New"})
	},
	"merge items": func(v vault.IVault, d vault.Vault) (vault.SaveOutcome, error) {
		return v.MergeItems(ctx, d.Items[0].ID, []vault.ID{d.Items[0].ID, d.Items[1].ID})
	},
}

// filled is an unlocked vault with an item of two credentials in a folder and an item of one outside.
func filled(t *testing.T) (vault.IVault, *fakeRepo) {
	t.Helper()
	v, repo := unlocked(t)
	for _, in := range []vault.ItemInput{
		{Title: "Demo bank", Notes: []byte("first note"), Folder: vault.FolderChoice{Name: "Work"}, Credentials: []vault.CredentialInput{
			{Kind: vault.KindLogin, Name: "User password", Password: []byte("sample")}, {Kind: vault.KindText, Name: "PIN", Text: []byte("1234")},
		}},
		{Title: "Demo shop", Notes: []byte("second note"), Credentials: textInput.Credentials},
	} {
		if _, err := v.AddItem(ctx, in); err != nil {
			t.Fatal(err)
		}
	}
	return v, repo
}

// An operation that does not finish leaves the file, and what the app shows of it, as they were.
func TestChange_AllOrNothing(t *testing.T) {
	stops := map[string]func(*testing.T, vault.IVault, *fakeRepo, func() (vault.SaveOutcome, error)){
		"failed write": func(t *testing.T, v vault.IVault, repo *fakeRepo, change func() (vault.SaveOutcome, error)) {
			repo.saveErr = errors.New("write failed")
			if _, err := change(); !errors.Is(err, repo.saveErr) {
				t.Fatal(err)
			}
			v.Lock()
			if err := v.Open(ctx, "file:///tmp/pwd.sandi", []byte(master)); err != nil {
				t.Fatal(err)
			}
		},
		"conflict": func(t *testing.T, v vault.IVault, repo *fakeRepo, change func() (vault.SaveOutcome, error)) {
			repo.saveErr = apperror.New(apperror.VaultChangedOnDisk, "")
			if _, err := change(); !apperror.Is(err, apperror.VaultChangedOnDisk) || v.PendingChange() == "" {
				t.Fatalf("%v, pending %q", err, v.PendingChange())
			}
			if _, err := v.ReloadTheirs(ctx); err != nil {
				t.Fatal(err)
			}
		},
		"lock": func(t *testing.T, v vault.IVault, repo *fakeRepo, change func() (vault.SaveOutcome, error)) {
			locked := make(chan struct{})
			repo.onSave = func(op vault.SaveOperation) {
				go func() { v.Lock(); close(locked) }()
				for op.Authorize() {
				}
			}
			if _, err := change(); !errors.Is(err, context.Canceled) && !apperror.Is(err, apperror.VaultLocked) {
				t.Fatal(err)
			}
			<-locked
			if err := v.Open(ctx, "file:///tmp/pwd.sandi", []byte(master)); err != nil {
				t.Fatal(err)
			}
		},
		"declined upgrade": func(t *testing.T, v vault.IVault, repo *fakeRepo, change func() (vault.SaveOutcome, error)) {
			repo.format = vault.FormatTyped
			out, err := change()
			if err != nil || out.Upgrade == nil {
				t.Fatalf("%+v, %v", out, err)
			}
			if _, err := v.DecideUpgrade(ctx, out.Upgrade.ID, false); err != nil {
				t.Fatal(err)
			}
		},
	}
	for name, change := range changes {
		t.Run(name, func(t *testing.T) {
			for stop, run := range stops {
				t.Run(stop, func(t *testing.T) {
					v, repo := filled(t)
					disk, saves := repo.disk, len(repo.saved)
					shown, _ := v.ListItems("", nil)
					run(t, v, repo, func() (vault.SaveOutcome, error) { return change(v, disk) })
					if got, err := v.ListItems("", nil); err != nil || !reflect.DeepEqual(got, shown) {
						t.Errorf("shows %+v, %v; want %+v", got, err, shown)
					}
					if !reflect.DeepEqual(repo.disk, disk) || len(repo.saved) != saves {
						t.Error("the file changed")
					}
				})
			}
			v, repo := filled(t)
			disk, saves := repo.disk, len(repo.saved)
			if _, err := change(v, disk); err != nil || len(repo.saved) != saves+1 || reflect.DeepEqual(repo.disk, disk) {
				t.Errorf("undisturbed: %v, %d saves", err, len(repo.saved)-saves)
			}
			for _, field := range repo.reveals {
				if field != vault.SecretNotes {
					t.Errorf("%q was opened", field)
				}
			}
		})
	}
}
