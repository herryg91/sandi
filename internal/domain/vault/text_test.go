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
		"empty":            {"", apperror.EntrySecretRequired},
		"one space":        {" ", ""},
		"only line breaks": {"\n\r\n\n", ""},
		"mixed whitespace": {"\t  first\r\n\n  second 🗝 \n", ""},
		"65536 bytes":      {strings.Repeat("x", 65536), ""},
		"65537 bytes":      {strings.Repeat("x", 65537), apperror.EntrySecretTooLarge},
		"65536 in runes":   {strings.Repeat("é", 32768), ""},
		"65538 in runes":   {strings.Repeat("é", 32769), apperror.EntrySecretTooLarge},
		"cut character":    {"ok \xe6\xbc", apperror.EntryKindInvalid},
	} {
		v, repo := unlocked(t)
		out, err := v.AddEntry(ctx, vault.EntryInput{Kind: vault.KindText, Title: "T", Text: []byte(c.text)})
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
		if got, err := v.Reveal(out.Entry.ID, vault.SecretText); err != nil || string(got) != c.text {
			t.Errorf("%s: %d bytes came back as %d: %v", name, len(c.text), len(got), err)
		}
	}
}

func TestText_EditKeepsUnlessReplaced(t *testing.T) {
	v, repo := unlocked(t)
	out, err := v.AddEntry(ctx, vault.EntryInput{Kind: vault.KindText, Title: "T", Text: []byte("first\n")})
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
		{"too large", bytes.Repeat([]byte("x"), 65537), "first\n", apperror.EntrySecretTooLarge},
		{"not UTF-8", []byte{0xc3}, "first\n", apperror.EntryKindInvalid},
		{"one space", []byte(" "), " ", ""},
	} {
		saves := len(repo.saved)
		_, err := v.UpdateEntry(ctx, out.Entry.ID, vault.EntryInput{Kind: vault.KindText, Title: "T " + c.name, Text: c.text})
		if c.code == "" && err != nil || c.code != "" && (!apperror.Is(err, c.code) || len(repo.saved) != saves) {
			t.Errorf("%s: %v", c.name, err)
		}
		if got, err := v.Reveal(out.Entry.ID, vault.SecretText); err != nil || string(got) != c.want {
			t.Errorf("%s: the text is %q, want %q (%v)", c.name, got, c.want, err)
		}
	}
}
