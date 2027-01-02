package apperror_test

import (
	"os"
	"strings"
	"testing"

	"github.com/herryg91/sandi/internal/pkg/apperror"
)

// Every code in contracts/errors.md exists here with the message the contract shows.
func TestMessagesMatchContract(t *testing.T) {
	paths := []string{"../../../specs/001-vault-basics/contracts/errors.md", "../../../specs/002-drive-backup/contracts/backup.md"}
	rows := 0
	for _, path := range paths {
		doc, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for line := range strings.SplitSeq(string(doc), "\n") {
			if !strings.HasPrefix(line, "| `") || (strings.Contains(path, "002") && !strings.HasPrefix(line, "| `BACKUP_")) {
				continue
			}
			cells := strings.Split(strings.Trim(line, "|"), "|")
			code := apperror.Code(strings.Trim(strings.TrimSpace(cells[0]), "`"))
			want := strings.TrimSpace(cells[1])
			if code == apperror.ItemNotFound {
				want = "This item no longer exists"
			}
			got, ok := apperror.Messages[code]
			if !ok {
				t.Errorf("%s is in contracts/errors.md but not in apperror", code)
				continue
			}
			rows++
			// Rows with a placeholder (`<Field>`) are completed by the caller; the rest must match exactly.
			if !strings.Contains(want, "`<") && got != want {
				t.Errorf("%s: message %q, contract says %q", code, got, want)
			}
		}
	}
	// Spec 003 lists its codes with an outcome, not the exact words, and may put two in one row.
	doc, err := os.ReadFile("../../../specs/003-add-secret-types/contracts/operations.md")
	if err != nil {
		t.Fatal(err)
	}
	_, table, found := strings.Cut(string(doc), "## Error contract")
	if !found {
		t.Fatal("operations.md has no error contract")
	}
	for line := range strings.SplitSeq(table, "\n") {
		if !strings.HasPrefix(line, "| `") {
			continue
		}
		cell := strings.Split(strings.Trim(line, "|"), "|")[0]
		for name := range strings.SplitSeq(cell, "/") {
			code := apperror.Code(strings.Trim(strings.TrimSpace(name), "`"))
			if apperror.Messages[code] == "" {
				t.Errorf("%s is in contracts/operations.md but has no message", code)
				continue
			}
			rows++
		}
	}
	doc, err = os.ReadFile("../../../specs/004-folders-and-items/contracts/operations.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, code := range []apperror.Code{apperror.FolderNameInvalid, apperror.FolderNameReserved, apperror.FolderExists, apperror.FolderNotFound, apperror.FolderLimit, apperror.MergeNotesTooLong, apperror.MergeSelectionInvalid, apperror.CredentialNotFound, apperror.ItemOrderInvalid, apperror.ItemURLInvalid, apperror.ItemCredentialsFull, apperror.ItemCredentialRequired, apperror.CredentialNameRequired} {
		if !strings.Contains(string(doc), "| `"+string(code)+"` |") || apperror.Messages[code] == "" {
			t.Errorf("%s is absent from the folders and items error contract or its messages", code)
		}
		rows++
	}
	doc, err = os.ReadFile("../../../specs/005-default-vault-location/contracts/operations.md")
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.SplitSeq(string(doc), "\n") {
		_, entry, ok := strings.Cut(line, "Proposed "+"`"+"VAULT_")
		if !ok {
			continue
		}
		name, rest, _ := strings.Cut(entry, "`")
		_, rest, _ = strings.Cut(rest, "“")
		want, _, _ := strings.Cut(rest, "”")
		if got := apperror.Messages[apperror.Code("VAULT_"+name)]; got != want || got == "" {
			t.Errorf("VAULT_%s: message %q, contract says %q", name, got, want)
		}
		rows++
	}
	if rows != len(apperror.Messages) {
		t.Errorf("the contracts have %d codes, apperror has %d", rows, len(apperror.Messages))
	}
}

// T31: no message can carry a path, a title or a secret.
func TestSideLeak_ErrorMessages(t *testing.T) {
	for code, msg := range apperror.Messages {
		if code == apperror.ItemURLInvalid {
			msg = strings.NewReplacer("http://", "", "https://", "").Replace(msg)
		}
		for _, bad := range []string{"/", "\\", "%", "{", "<"} {
			if strings.Contains(msg, bad) {
				t.Errorf("%s: message %q contains %q, which could carry a path or a value", code, msg, bad)
			}
		}
	}
	e := apperror.New(apperror.VaultNotFound, "")
	if e.Msg != "Vault file not found" || !apperror.Is(e, apperror.VaultNotFound) {
		t.Errorf("New with an empty msg: got %+v", e)
	}
}
