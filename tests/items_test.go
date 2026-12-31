package tests

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/herryg91/sandi/internal/domain/vault"
)

func TestItems_AddEditAndDeleteCredential(t *testing.T) {
	h := start(t)
	path := h.create()
	h.add("Bank", "sample-user", "sample-password")
	h.tap("Add credential")
	h.tap("Secret Text")
	h.rawEntries()[1].SetText("PIN")
	h.rawEntries()[2].SetText("1234")
	h.tap("Save")
	h.waitShows("PIN")
	rows, err := rowsOf(openCopy(t, path).ListItems("", nil))
	if err != nil || len(rows) != 1 || len(rows[0].Credentials) != 2 || rows[0].Credentials[1].Name != "PIN" {
		t.Fatalf("saved credentials: %+v %v", rows, err)
	}
	h.tap("Edit credential")
	h.rawEntries()[1].SetText("Backup PIN")
	h.tap("Save")
	h.waitShows("Backup PIN")
	h.tap("Delete credential")
	h.waitShows("Delete “Backup PIN”?")
	h.tap("Delete credential")
	h.waitShows("sample-user")
	rows, err = rowsOf(openCopy(t, path).ListItems("", nil))
	if err != nil || len(rows) != 1 || len(rows[0].Credentials) != 1 || rows[0].Credentials[0].Kind != vault.KindLogin {
		t.Fatalf("deletion changed the remaining login: %+v %v", rows, err)
	}
}

func TestItems_AddItemWithThreeCredentials(t *testing.T) {
	h := start(t)
	path := h.create()
	h.tap("Add item")
	h.rawEntries()[1].SetText("Demo app")
	h.rawEntries()[5].SetText("example-user")
	h.rawEntries()[6].SetText("sample-password")
	h.tap("Add credential")
	test.Tap(h.buttons("Secret Text")[1])
	h.rawEntries()[7].SetText("PIN")
	h.rawEntries()[8].SetText("1234")
	h.tap("Add credential")
	test.Tap(h.buttons("Secret File")[2])
	h.upload("Upload file", writeSample(t, "sample.bin", []byte{0, 1, 255}), "sample.bin")
	h.tap("Save")
	h.waitShows("Demo app")
	rows, err := rowsOf(openCopy(t, path).ListItems("", nil))
	if err != nil || len(rows) != 1 || len(rows[0].Credentials) != 3 || h.list().Length() != 4 {
		t.Fatalf("atomic save, rows %+v, %v", rows, err)
	}
	h.tap("Edit item")
	h.tap("Move User password down")
	h.tap("Save")
	h.waitShows("Demo app")
	rows, err = rowsOf(openCopy(t, path).ListItems("", nil))
	if err != nil || rows[0].Credentials[0].Name != "PIN" || rows[0].Credentials[2].Kind != vault.KindFile {
		t.Fatalf("credential order: %+v %v", rows, err)
	}
}

func TestItems_AddCredentialHasALimitInForm(t *testing.T) {
	h := start(t)
	h.create()
	h.tap("Add item")
	for i := 1; i < vault.MaxCredentials; i++ {
		h.tap("Add credential")
	}
	h.waitShows("An item can hold at most 20 credentials")
	if !h.button("Add credential").Disabled() {
		t.Fatal("the form can add a 21st credential")
	}
}

// What belongs to the item comes first and in one order; the title of a credential's page leads to the whole item.
func TestItems_PageOrderAndTexts(t *testing.T) {
	h, _ := startWith(t, vault.ItemInput{Title: "Demo bank", URL: "https://bank.example.com", Notes: []byte("Branch in town"), Credentials: []vault.CredentialInput{
		{Kind: vault.KindLogin, Name: "User password", Username: "sam", Password: []byte("example")}, {Kind: vault.KindText, Name: "PIN", Text: []byte("1234")},
	}}, vault.ItemInput{Title: "Router", Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, Name: "User password", Password: []byte("example")}}})
	h.app.Win.Resize(fyne.NewSize(960, 1200))
	h.list().Select(0)
	h.tap("User password")
	at := -1
	said := h.spoken()
	for _, want := range []string{"Demo bank, show the whole item", "No folder", "URL", "Notes", "User password", "Username / ID", "Copy username", "Reveal User password", "Edit credential User password", "Delete credential User password"} {
		i := slices.Index(said[at+1:], want)
		if i < 0 {
			t.Fatalf("%q does not come next in %v", want, said[at+1:])
		}
		at += i + 1
	}
	if h.speaks("Reveal PIN") {
		t.Error("another credential is on the page")
	}
	h.tap("Delete credential")
	h.waitShows("Demo bank keeps its other credential. This cannot be undone.")
	h.tap("Cancel")
	h.tap("Demo bank")
	if len(h.buttons("Reveal")) != 0 || !h.speaks("PIN, Secret Text") {
		t.Error("the page of the item does not show only the names")
	}
	h.tap("Delete item")
	h.waitShows("All 2 credentials are removed with it. This cannot be undone.")
	h.tap("Cancel")
	h.list().Select(h.list().Length() - 1)
	for _, want := range []string{"Router", "Reveal password", "Copy password", "Edit Router", "Delete Router"} {
		if !h.speaks(want) {
			t.Errorf("an item with one credential does not say %q: %v", want, h.spoken())
		}
	}
}

// Every block has a number once there are two, and its buttons follow a new name.
func TestItems_BlocksNameTheirButtons(t *testing.T) {
	h := start(t)
	h.create()
	h.app.Win.Resize(fyne.NewSize(960, 2000))
	h.tap("Add item")
	if len(h.buttons("Remove")) != 0 || h.shows("Credential 1") {
		t.Error("the only credential can be removed or has a number")
	}
	h.tap("Add credential")
	h.rawEntries()[7].SetText("PIN")
	for _, want := range []string{"Credential 1", "Remove credential 1, User password", "Credential 2", "Remove credential 2, PIN", "Show what you typed for PIN"} {
		if !h.speaks(want) {
			t.Errorf("%q is missing: %v", want, h.spoken())
		}
	}
	test.Tap(h.buttons("Remove")[1])
	h.waitShows("Remove credential 2?")
	h.tap("Remove")
	if h.shows("Credential 1") || len(h.buttons("Remove")) != 0 {
		t.Error("the last credential kept its number")
	}
}

// The focus stays on the moved credential, on the other arrow once it is at the end.
func TestItems_OrderKeepsTheFocus(t *testing.T) {
	h, _ := startWith(t, vault.ItemInput{Title: "Demo", Credentials: []vault.CredentialInput{
		{Kind: vault.KindLogin, Name: "A"}, {Kind: vault.KindLogin, Name: "B"}, {Kind: vault.KindLogin, Name: "C"},
	}})
	h.list().Select(0)
	h.tap("Edit item")
	h.tap("Move A down")
	h.objects()
	if f := h.app.Win.Canvas().Focused(); f != fyne.Focusable(h.button("Move A down")) {
		t.Errorf("after one step the focus is on %v", f)
	}
	h.tap("Move A down")
	h.objects()
	if f := h.app.Win.Canvas().Focused(); f != fyne.Focusable(h.button("Move A up")) {
		t.Errorf("at the end the focus is on %v", f)
	}
}
