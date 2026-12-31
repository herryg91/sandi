package vault_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
)

func TestText_ExactValuesAndLimits(t *testing.T) {
	for name, c := range map[string]struct {
		text string
		want apperror.Code
	}{
		"empty":            {"", apperror.ItemSecretRequired},
		"one space":        {" ", ""},
		"only line breaks": {"\n\r\n\n", ""},
		"mixed whitespace": {"\t  first\r\n\n  second 🗝 \n", ""},
		"65536 bytes":      {strings.Repeat("x", 65536), ""},
		"65537 bytes":      {strings.Repeat("x", 65537), apperror.ItemSecretTooLarge},
		"65536 in runes":   {strings.Repeat("é", 32768), ""},
		"65538 in runes":   {strings.Repeat("é", 32769), apperror.ItemSecretTooLarge},
		"cut character":    {"ok \xe6\xbc", apperror.ItemKindInvalid},
	} {
		v, repo := unlocked(t)
		out, err := v.AddItem(ctx, vault.ItemInput{Title: "T", Credentials: []vault.CredentialInput{{Kind: vault.KindText, Text: []byte(c.text), Name: "Secret"}}})
		if c.want != "" {
			if !apperror.Is(err, c.want) || len(repo.saved) != 0 {
				t.Errorf("%s: %v with %d saves, want %s", name, err, len(repo.saved), c.want)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if got, err := v.Reveal(out.Item.Credentials[0].ID, vault.SecretText); err != nil || string(got) != c.text {
			t.Errorf("%s: %d bytes came back as %d: %v", name, len(c.text), len(got), err)
		}
	}
}

func TestText_EditKeepsUnlessReplaced(t *testing.T) {
	v, repo := unlocked(t)
	out, err := v.AddItem(ctx, vault.ItemInput{Title: "T", Credentials: []vault.CredentialInput{{Kind: vault.KindText, Text: []byte("first\n"), Name: "Secret"}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name string
		text []byte
		want string
		code apperror.Code
	}{
		{"title only", nil, "first\n", ""},
		{"too large", bytes.Repeat([]byte("x"), 65537), "first\n", apperror.ItemSecretTooLarge},
		{"not UTF-8", []byte{0xc3}, "first\n", apperror.ItemKindInvalid},
		{"one space", []byte(" "), " ", ""},
	} {
		saves := len(repo.saved)
		_, err := v.UpdateItem(ctx, out.Item.ID, vault.ItemEdit{Title: "T " + c.name, Credential: &vault.CredentialInput{Kind: vault.KindText, Text: c.text, Name: "Secret"}})
		if c.code == "" && err != nil || c.code != "" && (!apperror.Is(err, c.code) || len(repo.saved) != saves) {
			t.Errorf("%s: %v", c.name, err)
		}
		if got, err := v.Reveal(out.Item.Credentials[0].ID, vault.SecretText); err != nil || string(got) != c.want {
			t.Errorf("%s: the text is %q, want %q (%v)", c.name, got, c.want, err)
		}
	}
}
