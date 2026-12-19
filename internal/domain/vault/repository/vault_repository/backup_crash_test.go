//go:build !android

package vault_repository_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/herryg91/sandi/internal/pkg/filestore"
)

func TestCrash_BackupPublication(t *testing.T) {
	const rootEnv = "SANDI_BACKUP_CRASH_DIR"
	const phaseEnv = "SANDI_BACKUP_CRASH_PHASE"
	const name = "Sandi-2026-12-19-1504.sandi"
	if folder := os.Getenv(rootEnv); folder != "" {
		phase := os.Getenv(phaseEnv)
		_, err := (filestore.Desktop{}).SaveBackup(context.Background(), filestore.FileURI(folder),
			name, []byte("complete backup"), func() bool {
				if phase == "staged" {
					os.Exit(17)
				}
				return true
			})
		if err != nil {
			os.Exit(18)
		}
		os.Exit(17)
	}
	for _, phase := range []string{"staged", "published"} {
		t.Run(phase, func(t *testing.T) {
			folder := t.TempDir()
			sibling := filepath.Join(folder, "keep.sandi")
			if err := os.WriteFile(sibling, []byte("keep this"), 0600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(os.Args[0], "-test.run=^TestCrash_BackupPublication$")
			cmd.Env = append(os.Environ(), rootEnv+"="+folder, phaseEnv+"="+phase)
			if err, ok := cmd.Run().(*exec.ExitError); !ok || err.ExitCode() != 17 {
				t.Fatalf("unexpected subprocess outcome: %v", err)
			}
			file, err := os.ReadFile(filepath.Join(folder, name))
			if phase == "staged" && !os.IsNotExist(err) {
				t.Fatalf("staging exposed a final file: %v", err)
			}
			if phase == "published" && (err != nil || string(file) != "complete backup") {
				t.Fatalf("publish: %q %v", file, err)
			}
			if file, err := os.ReadFile(sibling); err != nil || string(file) != "keep this" {
				t.Fatalf("sibling: %q %v", file, err)
			}
		})
	}
}
