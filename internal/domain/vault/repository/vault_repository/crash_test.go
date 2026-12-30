package vault_repository_test

import (
	"bufio"
	"bytes"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/domain/vault/repository/vault_repository"
	"github.com/herryg91/sandi/internal/pkg/filestore"
)

// TestHelperSaver is not a test: it is the child that saves in a loop until the crash test kills it.
func TestHelperSaver(t *testing.T) {
	path := os.Getenv("SANDI_SAVER_VAULT")
	if path == "" {
		t.Skip("helper process only")
	}
	repo := vault_repository.New(filestore.Desktop{}, filestore.Files{})
	loc := vault.Location(filestore.FileURI(path))
	v, err := repo.Open(ctx, loc, []byte(master))
	if err != nil {
		os.Exit(3)
	}
	_, _ = os.Stdout.WriteString("ready\n")
	if os.Getenv("SANDI_SAVER_UPGRADE") != "" {
		if err := save(repo, withText(t, repo, v)); err != nil {
			os.Exit(4)
		}
		return
	}
	for gen := 0; ; gen++ {
		v.Entries = []vault.Entry{{ID: vault.EntryID{1}, Kind: vault.KindLogin, Title: "gen-" + strconv.Itoa(gen), CreatedAt: time.Unix(0, 0), UpdatedAt: time.Unix(0, 0)}}
		if err := save(repo, v); err != nil {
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
	t.Parallel()
	repo, loc, dir := newVault(t)
	repo.Close()
	path := filepath.Join(dir, "pwd.sandi")
	for i := range 100 {
		cmd := exec.Command(os.Args[0], "-test.run=^TestHelperSaver$")
		cmd.Env = append(os.Environ(), "SANDI_SAVER_VAULT="+path)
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

		check := vault_repository.New(filestore.Desktop{}, filestore.Files{})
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
		case name == "pwd.sandi", name == "pwd.sandi.bak":
		case strings.HasPrefix(name, ".pwd.sandi.tmp-"):
			assertNoSecrets(t, name, readFile(t, filepath.Join(dir, name)))
		default:
			t.Errorf("unexpected file in the vault folder: %s", name)
		}
	}
}

// 60 upgrades killed at random moments: the vault opens as the whole old or the whole new version, and a
// copy of the old vault is exact once the vault is upgraded. Before that its name may be reserved by an empty file.
func TestCrash_InterruptedUpgrades(t *testing.T) {
	if testing.Short() {
		t.Skip("60 killed processes; run with make test-crash")
	}
	t.Parallel()
	old := readFile(t, fixturePath)
	upgraded := 0
	for i := range 60 {
		dir := t.TempDir()
		path := filepath.Join(dir, "old.sandi")
		if err := os.WriteFile(path, old, 0o600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(os.Args[0], "-test.run=^TestHelperSaver$")
		cmd.Env = append(os.Environ(), "SANDI_SAVER_VAULT="+path, "SANDI_SAVER_UPGRADE=1")
		out, _ := cmd.StdoutPipe()
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		if line, err := bufio.NewReader(out).ReadString('\n'); err != nil || line != "ready\n" {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			t.Fatalf("run %d: child did not start: %q %v", i, line, err)
		}
		time.Sleep(time.Duration(rand.IntN(400)) * time.Millisecond)
		_ = cmd.Process.Kill()
		_ = cmd.Wait()

		check := vault_repository.New(filestore.Desktop{}, filestore.Files{})
		v, err := check.Open(ctx, vault.Location(filestore.FileURI(path)), []byte(master))
		check.Close()
		if err != nil {
			t.Fatalf("run %d: the vault does not open after a kill: %v", i, err)
		}
		copies := kept(t, path)
		for _, c := range copies {
			got := readFile(t, c)
			if reserved := len(got) == 0 && len(v.Entries) == len(fixtureEntries); !reserved && !bytes.Equal(got, old) {
				t.Fatalf("run %d: the kept copy %s has %d bytes that are not the old vault", i, filepath.Base(c), len(got))
			}
		}
		switch len(v.Entries) {
		case len(fixtureEntries):
			if !bytes.Equal(readFile(t, path), old) {
				t.Fatalf("run %d: the old vault changed without an upgrade", i)
			}
		case len(fixtureEntries) + 1:
			upgraded++
			if len(copies) != 1 {
				t.Fatalf("run %d: upgraded with %d kept copies", i, len(copies))
			}
		default:
			t.Fatalf("run %d: %d entries", i, len(v.Entries))
		}
	}
	if upgraded == 0 || upgraded == 60 {
		t.Errorf("%d of 60 upgrades finished: the kills missed the write", upgraded)
	}
}
