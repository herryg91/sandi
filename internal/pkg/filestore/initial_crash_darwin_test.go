//go:build !ios

package filestore

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestCrash_InitialPublication(t *testing.T) {
	data, err := os.ReadFile("../../../testdata/vault-v3.sandi")
	if err != nil {
		t.Fatal(err)
	}
	const key = "SANDI_TEST_INITIAL_CRASH"
	if phase := os.Getenv(key); phase != "" {
		ops := realInitialOperations()
		ops.move = func(dir *os.File, from, to string) error {
			if phase == "before" {
				os.Exit(31)
			}
			if err := publishBackup(dir, from, to); err != nil {
				return err
			}
			os.Exit(32)
			return nil
		}
		err := writeInitial(FileURI(filepath.Join(os.Getenv("HOME"), "vault.sandi")), data, ".sandi", ops)
		t.Fatalf("returned instead of exiting: %v", err)
	}
	for _, phase := range []string{"before", "after"} {
		t.Run(phase, func(t *testing.T) {
			dir := t.TempDir()
			sibling := filepath.Join(dir, "sibling")
			if err := os.WriteFile(sibling, []byte("keep"), 0o600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(os.Args[0], "-test.run=^TestCrash_InitialPublication$")
			cmd.Env = append(os.Environ(), key+"="+phase, "HOME="+dir)
			log, err := cmd.CombinedOutput()
			want := 31
			if phase == "after" {
				want = 32
			}
			if e, ok := err.(*exec.ExitError); !ok || e.ExitCode() != want {
				t.Fatalf("unexpected exit: %v %s", err, log)
			}
			got, err := os.ReadFile(filepath.Join(dir, "vault.sandi"))
			if phase == "before" && !os.IsNotExist(err) || phase == "after" && (err != nil || !bytes.Equal(got, data)) {
				t.Fatalf("unexpected final file: %v", err)
			}
			if got, err := os.ReadFile(sibling); err != nil || string(got) != "keep" {
				t.Fatalf("sibling changed: %v", err)
			}
		})
	}
}
