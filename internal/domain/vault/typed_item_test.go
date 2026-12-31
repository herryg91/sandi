package vault_test

import (
	"bytes"
	"testing"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
)

// An input that fills a field of another kind, or lacks its own, is refused before anything is sealed or saved.
func TestTypedItem_InputMatchesKind(t *testing.T) {
	text := []byte("fake text")
	for name, c := range map[string]struct {
		in   vault.ItemInput
		want apperror.Code
	}{
		"no kind":            {vault.ItemInput{Title: "x", Credentials: []vault.CredentialInput{{Kind: 0, Name: "Example"}}}, apperror.ItemKindInvalid},
		"unknown kind":       {vault.ItemInput{Title: "x", Credentials: []vault.CredentialInput{{Kind: 9, Name: "Example"}}}, apperror.ItemKindInvalid},
		"login with text":    {vault.ItemInput{Title: "x", Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, Text: text, Name: "User password"}}}, apperror.ItemKindInvalid},
		"login with file":    {vault.ItemInput{Title: "x", Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, FileDraft: 1, Name: "User password"}}}, apperror.ItemKindInvalid},
		"text with password": {vault.ItemInput{Title: "x", Credentials: []vault.CredentialInput{{Kind: vault.KindText, Text: text, Password: text, Name: "Secret"}}}, apperror.ItemKindInvalid},
		"text with file":     {vault.ItemInput{Title: "x", Credentials: []vault.CredentialInput{{Kind: vault.KindText, Text: text, FileDraft: 1, Name: "Secret"}}}, apperror.ItemKindInvalid},
		"file with text":     {vault.ItemInput{Title: "x", Credentials: []vault.CredentialInput{{Kind: vault.KindFile, FileDraft: 1, Text: text, Name: "File"}}}, apperror.ItemKindInvalid},
		"file with username": {vault.ItemInput{Title: "x", Credentials: []vault.CredentialInput{{Kind: vault.KindFile, FileDraft: 1, Username: "u", Name: "File"}}}, apperror.ItemKindInvalid},
		"text missing":       {vault.ItemInput{Title: "x", Credentials: []vault.CredentialInput{{Kind: vault.KindText, Name: "Secret"}}}, apperror.ItemSecretRequired},
		"file missing":       {vault.ItemInput{Title: "x", Credentials: []vault.CredentialInput{{Kind: vault.KindFile, Name: "File"}}}, apperror.ItemSecretRequired},
		"unknown selection":  {vault.ItemInput{Title: "x", Credentials: []vault.CredentialInput{{Kind: vault.KindFile, FileDraft: 77, Name: "File"}}}, apperror.ItemFileUnreadable},
		"text 65537":         {vault.ItemInput{Title: "x", Credentials: []vault.CredentialInput{{Kind: vault.KindText, Text: bytes.Repeat([]byte("x"), 65537), Name: "Secret"}}}, apperror.ItemSecretTooLarge},
		"text not UTF-8":     {vault.ItemInput{Title: "x", Credentials: []vault.CredentialInput{{Kind: vault.KindText, Text: []byte{0xff}, Name: "Secret"}}}, apperror.ItemKindInvalid},
		"notes not UTF-8":    {vault.ItemInput{Title: "x", Notes: []byte{0xff}, Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, Name: "User password"}}}, apperror.ItemKindInvalid},
		"title not UTF-8":    {vault.ItemInput{Title: "x\xff", Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, Name: "User password"}}}, apperror.ItemKindInvalid},
	} {
		v, repo := unlocked(t)
		if _, err := v.AddItem(ctx, c.in); !apperror.Is(err, c.want) {
			t.Errorf("%s: %v, want %s", name, err, c.want)
		}
		if repo.checks != 0 || len(repo.saved) != 0 {
			t.Errorf("%s: a refused entry reached the file", name)
		}
	}
}

func TestTypedItem_IdentityAndIntent(t *testing.T) {
	v, repo := unlocked(t)
	out, err := v.AddItem(ctx, vault.ItemInput{Title: "T", Notes: []byte("n"), Credentials: []vault.CredentialInput{{Kind: vault.KindText, Text: []byte("one"), Name: "Secret"}}})
	if err != nil || out.Upgrade != nil || out.Item.Credentials[0].Kind != vault.KindText {
		t.Fatalf("add: %+v %v", out, err)
	}
	was := repo.disk.Items[0]
	if _, err := v.UpdateItem(ctx, was.ID, vault.ItemEdit{Title: "T", Credential: &vault.CredentialInput{Kind: vault.KindLogin, Name: "User password"}}); !apperror.Is(err, apperror.ItemKindInvalid) {
		t.Errorf("a change of kind: %v", err)
	}
	if _, err := v.UpdateItem(ctx, was.ID, vault.ItemEdit{Title: "T2", Credential: &vault.CredentialInput{Kind: vault.KindText, Name: "Secret"}}); err != nil {
		t.Fatal(err)
	}
	kept := repo.disk.Items[0]
	if kept.ID != was.ID || kept.Credentials[0].Kind != was.Credentials[0].Kind || !kept.CreatedAt.Equal(was.CreatedAt) || kept.Title != "T2" || !bytes.Equal(kept.Credentials[0].Text, was.Credentials[0].Text) {
		t.Errorf("an empty text did not keep the stored one: %+v", kept)
	}
	if _, err := v.UpdateItem(ctx, was.ID, vault.ItemEdit{Title: "T2", Credential: &vault.CredentialInput{Kind: vault.KindText, Text: []byte(" two "), Name: "Secret"}}); err != nil {
		t.Fatal(err)
	}
	if got, err := v.Reveal(was.Credentials[0].ID, vault.SecretText); err != nil || string(got) != " two " {
		t.Errorf("replaced text: %q %v", got, err)
	}
}

// Only the fields a kind has can be revealed, a file's bytes never, and a refusal does not reach the repository.
func TestTypedItem_RevealAllowlist(t *testing.T) {
	repo := &fakeRepo{disk: vault.Vault{Settings: vault.DefaultSettings}}
	allowed := map[vault.CredentialKind][]vault.SecretField{
		vault.KindLogin: {vault.SecretPassword, vault.SecretNotes},
		vault.KindText:  {vault.SecretText, vault.SecretNotes},
		vault.KindFile:  {vault.SecretFilename, vault.SecretNotes},
	}
	for kind := range allowed {
		repo.disk.Items = append(repo.disk.Items, vault.Item{ID: vault.ID{byte(kind)}, Title: "x", Credentials: []vault.Credential{{ID: vault.ID{byte(kind)}, Kind: kind}}})
	}
	v := vault.New(repo)
	if err := v.Open(ctx, "file:///tmp/pwd.sandi", []byte(master)); err != nil {
		t.Fatal(err)
	}
	for kind, fields := range allowed {
		for _, field := range []vault.SecretField{vault.SecretPassword, vault.SecretNotes, vault.SecretText, vault.SecretFilename, vault.SecretFile, "master", "username", ""} {
			repo.reveals = nil
			_, err := v.Reveal(vault.ID{byte(kind)}, field)
			ok := field == fields[0] || field == fields[1]
			if ok != (err == nil) || !ok && (!apperror.Is(err, apperror.ItemKindInvalid) || len(repo.reveals) != 0) {
				t.Errorf("kind %d field %q: %v, repository calls %v", kind, field, err, repo.reveals)
			}
		}
	}
}

func TestTypedItem_SummariesShowOnlyDisplayFields(t *testing.T) {
	v, _ := unlocked(t)
	if _, err := v.AddItem(ctx, vault.ItemInput{Title: "Recovery codes", Notes: []byte("needle"), Credentials: []vault.CredentialInput{{Kind: vault.KindText, Text: []byte("needle"), Name: "Secret"}}}); err != nil {
		t.Fatal(err)
	}
	for query, want := range map[string]int{"": 1, "recovery": 1, "needle": 0, "text": 0} {
		got, err := rowsOf(v.ListItems(query, nil))
		if err != nil || len(got) != want {
			t.Errorf("query %q: %d results, %v", query, len(got), err)
		}
		for _, s := range got {
			if s.Credentials[0].Kind != vault.KindText || s.URL != "" {
				t.Errorf("summary %+v", s)
			}
		}
	}
}
