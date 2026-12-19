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
	if rows != len(apperror.Messages) {
		t.Errorf("contract has %d codes, apperror has %d", rows, len(apperror.Messages))
	}
}

// T31: no message can carry a path, a title or a secret.
func TestSideLeak_ErrorMessages(t *testing.T) {
	for code, msg := range apperror.Messages {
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
