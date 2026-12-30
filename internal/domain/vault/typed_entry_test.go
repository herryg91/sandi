package vault_test

import (
	"bytes"
	"testing"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
)

// An input that fills a field of another kind, or lacks its own, is refused before anything is sealed or saved.
func TestTypedEntry_InputMatchesKind(t *testing.T) {
	text := []byte("fake text")
	for name, c := range map[string]struct {
		in   vault.EntryInput
		want apperror.Code
	}{
		"no kind":            {vault.EntryInput{Title: "x"}, apperror.EntryKindInvalid},
		"unknown kind":       {vault.EntryInput{Kind: 9, Title: "x"}, apperror.EntryKindInvalid},
		"login with text":    {vault.EntryInput{Kind: vault.KindLogin, Title: "x", Text: text}, apperror.EntryKindInvalid},
		"login with file":    {vault.EntryInput{Kind: vault.KindLogin, Title: "x", FileDraft: 1}, apperror.EntryKindInvalid},
		"text with password": {vault.EntryInput{Kind: vault.KindText, Title: "x", Text: text, Password: text}, apperror.EntryKindInvalid},
		"text with URL":      {vault.EntryInput{Kind: vault.KindText, Title: "x", Text: text, URL: "u"}, apperror.EntryKindInvalid},
		"text with file":     {vault.EntryInput{Kind: vault.KindText, Title: "x", Text: text, FileDraft: 1}, apperror.EntryKindInvalid},
		"file with text":     {vault.EntryInput{Kind: vault.KindFile, Title: "x", FileDraft: 1, Text: text}, apperror.EntryKindInvalid},
		"file with username": {vault.EntryInput{Kind: vault.KindFile, Title: "x", FileDraft: 1, Username: "u"}, apperror.EntryKindInvalid},
		"text missing":       {vault.EntryInput{Kind: vault.KindText, Title: "x"}, apperror.EntrySecretRequired},
		"file missing":       {vault.EntryInput{Kind: vault.KindFile, Title: "x"}, apperror.EntrySecretRequired},
		"unknown selection":  {vault.EntryInput{Kind: vault.KindFile, Title: "x", FileDraft: 77}, apperror.EntryFileUnreadable},
		"text 65537":         {vault.EntryInput{Kind: vault.KindText, Title: "x", Text: bytes.Repeat([]byte("x"), 65537)}, apperror.EntrySecretTooLarge},
		"text not UTF-8":     {vault.EntryInput{Kind: vault.KindText, Title: "x", Text: []byte{0xff}}, apperror.EntryKindInvalid},
		"notes not UTF-8":    {vault.EntryInput{Kind: vault.KindLogin, Title: "x", Notes: []byte{0xff}}, apperror.EntryKindInvalid},
		"title not UTF-8":    {vault.EntryInput{Kind: vault.KindLogin, Title: "x\xff"}, apperror.EntryKindInvalid},
	} {
		v, repo := unlocked(t)
		if _, err := v.AddEntry(ctx, c.in); !apperror.Is(err, c.want) {
			t.Errorf("%s: %v, want %s", name, err, c.want)
		}
		if repo.checks != 0 || len(repo.saved) != 0 {
			t.Errorf("%s: a refused entry reached the file", name)
		}
	}
}

func TestTypedEntry_IdentityAndIntent(t *testing.T) {
	v, repo := unlocked(t)
	out, err := v.AddEntry(ctx, vault.EntryInput{Kind: vault.KindText, Title: "T", Text: []byte("one"), Notes: []byte("n")})
	if err != nil || out.Upgrade != nil || out.Entry.Kind != vault.KindText {
		t.Fatalf("add: %+v %v", out, err)
	}
	was := repo.disk.Entries[0]
	if _, err := v.UpdateEntry(ctx, was.ID, vault.EntryInput{Kind: vault.KindLogin, Title: "T"}); !apperror.Is(err, apperror.EntryKindInvalid) {
		t.Errorf("a change of kind: %v", err)
	}
	if _, err := v.UpdateEntry(ctx, was.ID, vault.EntryInput{Kind: vault.KindText, Title: "T2"}); err != nil {
		t.Fatal(err)
	}
	kept := repo.disk.Entries[0]
	if kept.ID != was.ID || kept.Kind != was.Kind || !kept.CreatedAt.Equal(was.CreatedAt) || kept.Title != "T2" || !bytes.Equal(kept.Text, was.Text) {
		t.Errorf("an empty text did not keep the stored one: %+v", kept)
	}
	if _, err := v.UpdateEntry(ctx, was.ID, vault.EntryInput{Kind: vault.KindText, Title: "T2", Text: []byte(" two ")}); err != nil {
		t.Fatal(err)
	}
	if got, err := v.Reveal(was.ID, vault.SecretText); err != nil || string(got) != " two " {
		t.Errorf("replaced text: %q %v", got, err)
	}
}

// Only the fields a kind has can be revealed, a file's bytes never, and a refusal does not reach the repository.
func TestTypedEntry_RevealAllowlist(t *testing.T) {
	repo := &fakeRepo{disk: vault.Vault{Settings: vault.DefaultSettings}}
	allowed := map[vault.EntryKind][]vault.SecretField{
		vault.KindLogin: {vault.SecretPassword, vault.SecretNotes},
		vault.KindText:  {vault.SecretText, vault.SecretNotes},
		vault.KindFile:  {vault.SecretFilename, vault.SecretNotes},
	}
	for kind := range allowed {
		repo.disk.Entries = append(repo.disk.Entries, vault.Entry{ID: vault.EntryID{byte(kind)}, Kind: kind, Title: "x"})
	}
	v := vault.New(repo)
	if err := v.Open(ctx, "file:///tmp/pwd.sandi", []byte(master)); err != nil {
		t.Fatal(err)
	}
	for kind, fields := range allowed {
		for _, field := range []vault.SecretField{vault.SecretPassword, vault.SecretNotes, vault.SecretText, vault.SecretFilename, vault.SecretFile, "master", "username", ""} {
			repo.reveals = nil
			_, err := v.Reveal(vault.EntryID{byte(kind)}, field)
			ok := field == fields[0] || field == fields[1]
			if ok != (err == nil) || !ok && (!apperror.Is(err, apperror.EntryKindInvalid) || len(repo.reveals) != 0) {
				t.Errorf("kind %d field %q: %v, repository calls %v", kind, field, err, repo.reveals)
			}
		}
	}
}

func TestTypedEntry_SummariesShowOnlyDisplayFields(t *testing.T) {
	v, _ := unlocked(t)
	if _, err := v.AddEntry(ctx, vault.EntryInput{Kind: vault.KindText, Title: "Recovery codes", Text: []byte("needle"), Notes: []byte("needle")}); err != nil {
		t.Fatal(err)
	}
	for query, want := range map[string]int{"": 1, "recovery": 1, "needle": 0, "text": 0} {
		got, err := v.Summaries(query)
		if err != nil || len(got) != want {
			t.Errorf("query %q: %d results, %v", query, len(got), err)
		}
		for _, s := range got {
			if s.Kind != vault.KindText || s.URL != "" || s.Username != "" {
				t.Errorf("summary %+v", s)
			}
		}
	}
}
