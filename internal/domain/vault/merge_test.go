package vault_test

import (
	"reflect"
	"testing"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
)

func TestMerge_PlanMatchesSavedItem(t *testing.T) {
	v, repo := unlocked(t)
	add := func(title, url, notes string, credential vault.CredentialInput) vault.ID {
		t.Helper()
		out, err := v.AddItem(ctx, vault.ItemInput{Title: title, URL: url, Notes: []byte(notes), Credentials: []vault.CredentialInput{credential}})
		if err != nil {
			t.Fatal(err)
		}
		return out.Item.ID
	}
	keep := add("Keep", "https://keep.example", "First note", vault.CredentialInput{Kind: vault.KindLogin, Name: "User password", Password: []byte("sample")})
	z := add("Zebra", "", "Last note", vault.CredentialInput{Kind: vault.KindText, Name: "Secret", Text: []byte("last")})
	a := add("Alpha", "https://alpha.example", "", vault.CredentialInput{Kind: vault.KindText, Name: "Secret", Text: []byte("pin")})
	repo.disk.Items[1].URL = "Music app"
	ids := []vault.ID{z, a, keep}
	plan, err := v.PlanMerge(keep, ids)
	if err != nil || len(plan.Credentials) != 3 || plan.Credentials[1].Name != "Alpha" || plan.Credentials[2].Name != "Zebra" ||
		!reflect.DeepEqual(plan.MovedURLs, []string{"https://alpha.example", "Music app"}) {
		t.Fatalf("plan: %+v, %v", plan, err)
	}
	if len(repo.reveals) != 0 {
		t.Fatalf("preview opened fields: %v", repo.reveals)
	}
	out, err := v.MergeItems(ctx, keep, ids)
	if err != nil || !reflect.DeepEqual(out.Item.Credentials, plan.Credentials) || out.Item.URL != plan.URL || len(repo.disk.Items) != 1 {
		t.Fatalf("merged: %+v, %v", out, err)
	}
	for _, field := range repo.reveals {
		if field != vault.SecretNotes {
			t.Fatalf("merge opened %q", field)
		}
	}
	notes, err := v.Reveal(keep, vault.SecretNotes)
	if err != nil || string(notes) != "First note\n\nLast note\n\nhttps://alpha.example\nMusic app" {
		t.Fatalf("notes: %q (%v)", notes, err)
	}
}

func TestMerge_RefusesLimits(t *testing.T) {
	v, repo := unlocked(t)
	credential := vault.CredentialInput{Kind: vault.KindLogin, Name: "User password"}
	many := make([]vault.CredentialInput, vault.MaxCredentials)
	for i := range many {
		many[i] = credential
	}
	add := func(title string, notes []byte, in []vault.CredentialInput) vault.ID {
		t.Helper()
		out, err := v.AddItem(ctx, vault.ItemInput{Title: title, Notes: notes, Credentials: in})
		if err != nil {
			t.Fatal(err)
		}
		return out.Item.ID
	}
	first := add("First", make([]byte, vault.MaxNotes), []vault.CredentialInput{credential})
	second := add("Second", []byte("Extra note"), []vault.CredentialInput{credential})
	tooMany := add("Many", nil, many)
	before := repo.disk
	if _, err := v.MergeItems(ctx, first, []vault.ID{first, second}); !apperror.Is(err, apperror.MergeNotesTooLong) {
		t.Fatalf("note limit: %v", err)
	}
	if _, err := v.PlanMerge(first, []vault.ID{first, tooMany}); !apperror.Is(err, apperror.ItemCredentialsFull) {
		t.Fatalf("credential limit: %v", err)
	}
	if !reflect.DeepEqual(before, repo.disk) {
		t.Fatal("a refused merge changed the vault")
	}
}
