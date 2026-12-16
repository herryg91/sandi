package vault_repository_test

import (
	"bufio"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/herryg91/onepass/internal/domain/vault"
	"github.com/herryg91/onepass/internal/domain/vault/repository/vault_repository"
	"github.com/herryg91/onepass/internal/pkg/filestore"
)

// TestHelperSaver is not a test: it is the child that saves in a loop until the crash test kills it.
func TestHelperSaver(t *testing.T) {
	path := os.Getenv("ONEPASS_SAVER_VAULT")
	if path == "" {
		t.Skip("helper process only")
	}
	repo := vault_repository.New(filestore.Desktop{})
	loc := vault.Location(filestore.FileURI(path))
	v, err := repo.Open(ctx, loc, []byte(master))
	if err != nil {
		os.Exit(3)
	}
	_, _ = os.Stdout.WriteString("ready\n")
	for gen := 0; ; gen++ {
		v.Entries = []vault.Entry{{ID: vault.EntryID{1}, Title: "gen-" + strconv.Itoa(gen), CreatedAt: time.Unix(0, 0), UpdatedAt: time.Unix(0, 0)}}
		if err := repo.Save(ctx, v); err != nil {
			os.Exit(4)
		}
	}
}

// SC-006 and T33: 100 saves killed at random moments; the vault always opens with one whole version, and the
// folder holds only the vault, its .bak and encrypted temp files.
func TestCrash_InterruptedSaves(t *testing.T) {
	if testing.Short() {
		t.Skip("100 killed processes; run with make test-crash")
	}
	repo, loc, dir := newVault(t)
	repo.Close()
	path := filepath.Join(dir, "pwd.onepass")
	for i := range 100 {
		cmd := exec.Command(os.Args[0], "-test.run=^TestHelperSaver$")
		cmd.Env = append(os.Environ(), "ONEPASS_SAVER_VAULT="+path)
		out, _ := cmd.StdoutPipe()
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		if line, err := bufio.NewReader(out).ReadString('\n'); err != nil || line != "ready\n" {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			t.Fatalf("run %d: child did not start: %q %v", i, line, err)
		}
		time.Sleep(time.Duration(rand.IntN(300)) * time.Millisecond)
		_ = cmd.Process.Kill()
		_ = cmd.Wait()

		check := vault_repository.New(filestore.Desktop{})
		v, err := check.Open(ctx, loc, []byte(master))
		check.Close()
		if err != nil {
			t.Fatalf("run %d: the vault does not open after a kill: %v", i, err)
		}
		if len(v.Entries) != 1 || (v.Entries[0].Title != fixtureSecrets[0] && !strings.HasPrefix(v.Entries[0].Title, "gen-")) {
			t.Fatalf("run %d: the vault holds a mix: %+v", i, v.Entries)
		}
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		name := e.Name()
		switch {
		case name == "pwd.onepass", name == "pwd.onepass.bak":
		case strings.HasPrefix(name, ".pwd.onepass.tmp-"):
			assertNoSecrets(t, name, readFile(t, filepath.Join(dir, name)))
		default:
			t.Errorf("unexpected file in the vault folder: %s", name)
		}
	}
}
