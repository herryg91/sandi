package vault_test

import (
	"bytes"
	"testing"

	"github.com/herryg91/sandi/internal/domain/vault"
)

// A login needs only a title, as before the other types existed; an empty field stays empty.
func TestLogin_OptionalFields(t *testing.T) {
	v, _ := unlocked(t)
	out, err := v.AddEntry(ctx, vault.EntryInput{Kind: vault.KindLogin, Title: " Router "})
	if err != nil {
		t.Fatal(err)
	}
	e, _ := v.Entry(out.Entry.ID)
	if e.Title != "Router" || e.URL != "" || e.Username != "" || e.Password != nil || e.Notes != nil || e.Text != nil || e.File != nil || e.FileName != nil {
		t.Errorf("an empty login holds %+v", e)
	}
	if e.CreatedAt.IsZero() || !e.UpdatedAt.Equal(e.CreatedAt) {
		t.Errorf("created %v, updated %v", e.CreatedAt, e.UpdatedAt)
	}
	if s := e.Summary(); s.HasSecret || s.Kind != vault.KindLogin {
		t.Errorf("summary %+v", s)
	}
}

// A change of one field leaves the others, the ID, the creation time and other entries as they were.
func TestLogin_EditTouchesOnlyWhatChanged(t *testing.T) {
	v, repo := unlocked(t)
	add := func(title string) vault.Entry {
		t.Helper()
		out, err := v.AddEntry(ctx, vault.EntryInput{
			Kind: vault.KindLogin, Title: title, URL: "https://" + title + ".example", Username: title + "-user",
			Password: []byte("pw-" + title), PasswordChanged: true, Notes: []byte("notes-" + title),
		})
		if err != nil {
			t.Fatal(err)
		}
		e, _ := v.Entry(out.Entry.ID)
		return e
	}
	one, two := add("one"), add("two")
	if _, err := v.UpdateEntry(ctx, one.ID, vault.EntryInput{Kind: vault.KindLogin, Title: "renamed", URL: one.URL, Username: one.Username, Notes: []byte("notes-one")}); err != nil {
		t.Fatal(err)
	}
	got, _ := v.Entry(one.ID)
	if got.Title != "renamed" || got.URL != one.URL || got.Username != one.Username || !bytes.Equal(got.Password, one.Password) || !got.CreatedAt.Equal(one.CreatedAt) {
		t.Errorf("after a new title: %+v", got)
	}
	if pw, err := v.Reveal(one.ID, vault.SecretPassword); err != nil || string(pw) != "pw-one" {
		t.Errorf("password %q, %v", pw, err)
	}
	if other, _ := v.Entry(two.ID); !bytes.Equal(other.Password, two.Password) || other.Title != "two" || !other.UpdatedAt.Equal(two.UpdatedAt) {
		t.Error("another entry changed")
	}
	// Each value opens for its own entry and field only.
	for _, owner := range []vault.SecretOwner{{Entry: two.ID, Field: vault.SecretPassword}, {Entry: one.ID, Field: vault.SecretNotes}} {
		if b, err := repo.Reveal(owner, one.Password); err == nil {
			t.Errorf("the password opened for %+v: %q", owner, b)
		}
	}
	if _, err := v.DeleteEntry(ctx, one.ID); err != nil {
		t.Fatal(err)
	}
	if list, _ := v.Summaries(""); len(list) != 1 || list[0].ID != two.ID {
		t.Errorf("after the deletion: %+v", list)
	}
}

// Search reads the title, website and username of every type, and nothing that is secret.
func TestLogin_SearchFields(t *testing.T) {
	v, repo := unlocked(t)
	repo.files = map[vault.Location][]byte{"filenameword.key": []byte("filebodyword")}
	if _, err := v.AddEntry(ctx, vault.EntryInput{
		Kind: vault.KindLogin, Title: "titleword", URL: "https://siteword.example", Username: "userword",
		Password: []byte("passwordword"), PasswordChanged: true, Notes: []byte("notesword"),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := v.AddEntry(ctx, vault.EntryInput{Kind: vault.KindText, Title: "Codes", Text: []byte("textword"), Notes: []byte("notesword")}); err != nil {
		t.Fatal(err)
	}
	addFile(t, v, "filenameword.key")
	for word, want := range map[string]int{
		"TITLEWORD": 1, "siteword": 1, "userword": 1, "codes": 1, "key": 1,
		"passwordword": 0, "notesword": 0, "textword": 0, "filenameword": 0, "filebodyword": 0, "Secret Text": 0,
	} {
		if got, err := v.Summaries(word); err != nil || len(got) != want {
			t.Errorf("%q finds %d entries, want %d (%v)", word, len(got), want, err)
		}
	}
}
