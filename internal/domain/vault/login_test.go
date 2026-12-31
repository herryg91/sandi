package vault_test

import (
	"bytes"
	"testing"

	"github.com/herryg91/sandi/internal/domain/vault"
)

// A login needs only a title, as before the other types existed; an empty field stays empty.
func TestLogin_OptionalFields(t *testing.T) {
	v, _ := unlocked(t)
	out, err := v.AddItem(ctx, vault.ItemInput{Title: " Router ", Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, Name: "User password"}}})
	if err != nil {
		t.Fatal(err)
	}
	e, _ := v.Item(out.Item.ID)
	if e.Title != "Router" || e.URL != "" || e.Credentials[0].Username != "" || e.Credentials[0].Password != nil || e.Notes != nil || e.Credentials[0].Text != nil || e.Credentials[0].File != nil || e.Credentials[0].FileName != nil {
		t.Errorf("an empty login holds %+v", e)
	}
	if e.CreatedAt.IsZero() || !e.UpdatedAt.Equal(e.CreatedAt) {
		t.Errorf("created %v, updated %v", e.CreatedAt, e.UpdatedAt)
	}
	if s := e.Summary(); s.Credentials[0].HasSecret || s.Credentials[0].Kind != vault.KindLogin {
		t.Errorf("summary %+v", s)
	}
}

// A change of one field leaves the others, the ID, the creation time and other entries as they were.
func TestLogin_EditTouchesOnlyWhatChanged(t *testing.T) {
	v, repo := unlocked(t)
	add := func(title string) vault.Item {
		t.Helper()
		out, err := v.AddItem(ctx, vault.ItemInput{
			Title:       title,
			URL:         "https://" + title + ".example",
			Notes:       []byte("notes-" + title),
			Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, Username: title + "-user", Password: []byte("pw-" + title), PasswordChanged: true, Name: "User password"}},
		})
		if err != nil {
			t.Fatal(err)
		}
		e, _ := v.Item(out.Item.ID)
		return e
	}
	one, two := add("one"), add("two")
	if _, err := v.UpdateItem(ctx, one.ID, vault.ItemEdit{Title: "renamed", URL: one.URL, Notes: []byte("notes-one"), Credential: &vault.CredentialInput{Kind: vault.KindLogin, Username: one.Credentials[0].Username, Name: "User password"}}); err != nil {
		t.Fatal(err)
	}
	got, _ := v.Item(one.ID)
	if got.Title != "renamed" || got.URL != one.URL || got.Credentials[0].Username != one.Credentials[0].Username || !bytes.Equal(got.Credentials[0].Password, one.Credentials[0].Password) || !got.CreatedAt.Equal(one.CreatedAt) {
		t.Errorf("after a new title: %+v", got)
	}
	if pw, err := v.Reveal(one.Credentials[0].ID, vault.SecretPassword); err != nil || string(pw) != "pw-one" {
		t.Errorf("password %q, %v", pw, err)
	}
	if other, _ := v.Item(two.ID); !bytes.Equal(other.Credentials[0].Password, two.Credentials[0].Password) || other.Title != "two" || !other.UpdatedAt.Equal(two.UpdatedAt) {
		t.Error("another entry changed")
	}
	// Each value opens for its own owner and field only.
	for _, owner := range []vault.SecretOwner{{ID: two.Credentials[0].ID, Field: vault.SecretPassword}, {ID: one.ID, Field: vault.SecretNotes}} {
		if b, err := repo.Reveal(owner, one.Credentials[0].Password); err == nil {
			t.Errorf("the password opened for %+v: %q", owner, b)
		}
	}
	if _, err := v.DeleteItem(ctx, one.ID); err != nil {
		t.Fatal(err)
	}
	if list, _ := rowsOf(v.ListItems("", nil)); len(list) != 1 || list[0].ID != two.ID {
		t.Errorf("after the deletion: %+v", list)
	}
}

// Search reads the title, website and username of every type, and nothing that is secret.
func TestLogin_SearchFields(t *testing.T) {
	v, repo := unlocked(t)
	repo.files = map[vault.Location][]byte{"filenameword.key": []byte("filebodyword")}
	if _, err := v.AddItem(ctx, vault.ItemInput{
		Title:       "titleword",
		URL:         "https://siteword.example",
		Notes:       []byte("notesword"),
		Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, Username: "userword", Password: []byte("passwordword"), PasswordChanged: true, Name: "User password"}},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := v.AddItem(ctx, vault.ItemInput{Title: "Codes", Notes: []byte("notesword"), Credentials: []vault.CredentialInput{{Kind: vault.KindText, Text: []byte("textword"), Name: "Secret"}}}); err != nil {
		t.Fatal(err)
	}
	_, _ = addFile(t, v, "filenameword.key")
	for word, want := range map[string]int{
		"TITLEWORD": 1, "siteword": 1, "userword": 1, "codes": 1, "key": 1,
		"passwordword": 0, "notesword": 0, "textword": 0, "filenameword": 0, "filebodyword": 0, "Secret Text": 0,
	} {
		if got, err := rowsOf(v.ListItems(word, nil)); err != nil || len(got) != want {
			t.Errorf("%q finds %d items, want %d (%v)", word, len(got), want, err)
		}
	}
}
