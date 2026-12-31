package vault_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
)

func TestItem_CredentialNamesAndKind(t *testing.T) {
	for _, c := range []struct {
		name   string
		in     vault.CredentialInput
		stored string
		want   apperror.Code
	}{
		{"empty", vault.CredentialInput{Kind: vault.KindLogin, Name: " \t "}, "", apperror.CredentialNameRequired},
		{"default", vault.CredentialInput{Kind: vault.KindLogin, Name: " User password "}, "", ""},
		{"chosen", vault.CredentialInput{Kind: vault.KindLogin, Name: " Banking PIN "}, "Banking PIN", ""},
		{"too long", vault.CredentialInput{Kind: vault.KindLogin, Name: strings.Repeat("é", 201)}, "", apperror.ItemFieldTooLong},
		{"mixed kinds", vault.CredentialInput{Kind: vault.KindLogin, Name: "PIN", Text: []byte("1234")}, "", apperror.ItemKindInvalid},
	} {
		t.Run(c.name, func(t *testing.T) {
			v, repo := unlocked(t)
			_, err := v.AddItem(ctx, vault.ItemInput{Title: "Sample", Credentials: []vault.CredentialInput{c.in}})
			if c.want != "" {
				if !apperror.Is(err, c.want) || len(repo.saved) != 0 {
					t.Fatalf("invalid input was accepted: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			saved := repo.disk.Items[0].Credentials[0]
			if saved.Name != c.stored {
				t.Errorf("stored name %q, want %q", saved.Name, c.stored)
			}
		})
	}
}

func TestItem_ShortText(t *testing.T) {
	for _, c := range []struct {
		name  string
		text  []byte
		short bool
	}{
		{"one byte", []byte("a"), true},
		{"1024 bytes", bytes.Repeat([]byte("é"), 512), true},
		{"1025 bytes", append(bytes.Repeat([]byte("é"), 512), 'a'), false},
		{"line feed", []byte("12\n34"), false},
		{"carriage return", []byte("12\r34"), false},
	} {
		t.Run(c.name, func(t *testing.T) {
			v, repo := unlocked(t)
			in := vault.CredentialInput{Kind: vault.KindText, Name: "Secret", Text: c.text}
			if _, err := v.AddItem(ctx, vault.ItemInput{Title: "Sample", Credentials: []vault.CredentialInput{in}}); err != nil {
				t.Fatal(err)
			}
			if got := repo.disk.Items[0].Credentials[0].Short; got != c.short {
				t.Errorf("Short = %v, want %v", got, c.short)
			}
		})
	}
}

func TestItem_EditKeepsOrReplacesCredentialSecret(t *testing.T) {
	v, repo := unlocked(t)
	input := vault.CredentialInput{Kind: vault.KindLogin, Name: "User password", Password: []byte("demo password"), PasswordChanged: true}
	out, err := v.AddItem(ctx, vault.ItemInput{Title: "Sample", Credentials: []vault.CredentialInput{input}})
	if err != nil {
		t.Fatal(err)
	}
	initial := repo.disk.Items[0].Credentials[0]
	edit := vault.ItemEdit{Title: "Renamed", Credential: &vault.CredentialInput{Kind: vault.KindLogin, Name: "Primary"}}
	if _, err := v.UpdateItem(ctx, out.Item.ID, edit); err != nil {
		t.Fatal(err)
	}
	after := repo.disk.Items[0].Credentials[0]
	if after.ID != initial.ID || !bytes.Equal(initial.Password, after.Password) {
		t.Fatal("edit changed the credential identity or sealed password")
	}
	edit.Credential.Password, edit.Credential.PasswordChanged = []byte("another demo password"), true
	if _, err := v.UpdateItem(ctx, out.Item.ID, edit); err != nil {
		t.Fatal(err)
	}
	after = repo.disk.Items[0].Credentials[0]
	if bytes.Equal(initial.Password, after.Password) || after.ID != initial.ID {
		t.Fatal("replacing the password failed or changed the ID")
	}
	owner := vault.SecretOwner{ID: after.ID, Field: vault.SecretPassword}
	plain, err := repo.Reveal(owner, after.Password)
	if err != nil || !bytes.Equal(plain, edit.Credential.Password) {
		t.Fatalf("replacement did not open: %v", err)
	}
	clear(plain)
	owner.ID[0] ^= 1
	if _, err := repo.Reveal(owner, after.Password); err == nil {
		t.Fatal("another credential could open the password")
	}
}
