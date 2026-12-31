package tests

import (
	"context"
	"testing"

	"fyne.io/fyne/v2/test"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/ui"
)

func TestReadable_OneCredentialFieldOrGenerator(t *testing.T) {
	h := start(t)
	h.create()
	h.tap("Add item")
	h.rawEntries()[1].SetText("Example")
	h.rawEntries()[6].SetText("example-password")
	h.tap("Add credential")
	test.Tap(h.buttons("Secret Text")[1])
	h.rawEntries()[8].SetText("example-code")
	password, text := h.rawEntries()[6], h.rawEntries()[8]
	test.Tap(h.buttons("Show")[0])
	if password.Password {
		t.Fatal("password stayed hidden")
	}
	test.Tap(h.buttons("Show")[0])
	if !password.Password || text.Password {
		t.Fatal("showing text left a password readable")
	}
	h.tap("Generate")
	if !text.Password {
		t.Fatal("the generator left the text readable")
	}
	test.Tap(h.buttons("Show")[0])
	if !h.button("Use password").Disabled() {
		t.Fatal("showing the password left the generator readable")
	}
	test.Tap(h.buttons("Show")[0])
	if !password.Password || text.Password {
		t.Fatal("switching back to text left the password readable")
	}
	test.Tap(h.buttons("Show")[0])
	if password.Password || !text.Password {
		t.Fatal("switching back to password left the text readable")
	}
	h.app.LockNow()
	if len(h.buttons("Hide")) != 0 || len(h.buttons("Use password")) != 0 {
		t.Fatal("locking left reveal controls active")
	}
}

func TestReadable_CredentialPagesAndLock(t *testing.T) {
	h := start(t)
	path := h.create()
	h.app.LockNow()
	v := openCopy(t, path)
	_, err := v.AddItem(context.Background(), vault.ItemInput{Title: "Example", Credentials: []vault.CredentialInput{
		{Kind: vault.KindLogin, Name: "Login", Password: []byte("page-password-example")},
		{Kind: vault.KindText, Name: "PIN", Text: []byte("page-pin-example")},
	}})
	if err != nil {
		t.Fatal(err)
	}
	v.Lock()
	h.unlock(master)
	h.waitShows("Example")
	h.list().Select(0)
	for _, target := range []struct{ name, readable, hidden string }{
		{"Login", "page-password-example", "page-pin-example"},
		{"PIN", "page-pin-example", "page-password-example"},
		{"Login", "page-password-example", "page-pin-example"},
	} {
		h.tap(target.name)
		if h.shows(target.readable) || h.shows(target.hidden) {
			t.Fatal("navigation left a credential visible")
		}
		h.tap("Reveal")
		if !h.shows(target.readable) || h.shows(target.hidden) {
			t.Fatal("revealing did not isolate the current credential")
		}
		h.tap("Hide")
		if h.shows(target.readable) {
			t.Fatal("Hide left the credential visible")
		}
		h.tap("Reveal")
		h.tap("Example")
	}
	h.tap("PIN")
	h.tap("Reveal")
	h.app.LockNow()
	h.unlock(master)
	h.waitShows("Example")
	h.list().Select(0)
	h.tap("PIN")
	if h.shows("page-pin-example") {
		t.Fatal("unlock restored a reveal")
	}
}

// In Add item, showing one credential hides the other, for every pair of types in both directions.
func TestReadable_EveryPairInTheForm(t *testing.T) {
	for _, kinds := range [][2]string{{"Login", "Login"}, {"Login", "Secret Text"}, {"Secret Text", "Login"}, {"Secret Text", "Secret Text"}} {
		h := start(t)
		h.create()
		h.tap("Add item")
		if kinds[0] != "Login" {
			h.tap(kinds[0])
		}
		h.tap("Add credential")
		if kinds[1] != "Login" {
			test.Tap(h.buttons(kinds[1])[1])
		}
		var secrets []*ui.Entry
		for _, e := range h.rawEntries() {
			if e.Password {
				secrets = append(secrets, e)
			}
		}
		if len(secrets) != 2 {
			t.Fatalf("%v: %d secret fields", kinds, len(secrets))
		}
		for i, e := range secrets {
			e.SetText([]string{"sample-one", "sample-two"}[i])
		}
		shows := h.buttons("Show")
		for _, i := range []int{0, 1, 0} {
			test.Tap(shows[i])
			if secrets[i].Password || !secrets[1-i].Password {
				t.Errorf("%v: after Show on number %d the fields are hidden %v, %v", kinds, i+1, secrets[0].Password, secrets[1].Password)
			}
		}
		h.tap("Hide")
		if !secrets[0].Password || !secrets[1].Password {
			t.Errorf("%v: Hide left a field readable", kinds)
		}
	}
}
