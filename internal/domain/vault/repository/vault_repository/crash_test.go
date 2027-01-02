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
	stage := os.Getenv("SANDI_SAVER_STAGE")
	store := &faultyStore{before: map[string]func(string) error{}}
	if stage == "new" || stage == "atomic" {
		store.before[stage] = func(string) error {
			os.Exit(91)
			return nil
		}
	}
	repo := vault_repository.New(store, filestore.Files{})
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
		if stage == "published" {
			os.Exit(91)
		}
		return
	}
	for gen := 0; ; gen++ {
		v.Items = []vault.Item{{ID: vault.ID{1}, Title: "gen-" + strconv.Itoa(gen), CreatedAt: time.Unix(0, 0), UpdatedAt: time.Unix(0, 0), Credentials: []vault.Credential{{ID: vault.ID{1}, Kind: vault.KindLogin}}}}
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
		if len(v.Items) != 1 || (v.Items[0].Title != fixtureSecrets[0] && !strings.HasPrefix(v.Items[0].Title, "gen-")) {
			t.Fatalf("run %d: the vault holds a mix: %+v", i, v.Items)
		}
	}

	items, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range items {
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

// Interrupted upgrades leave one whole vault and keep an exact copy of the old file after publication.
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
		// Give the timing trials one control on either side of publication, even under -race.
		if i == 1 {
			cmd.Env = append(cmd.Env, "SANDI_SAVER_STAGE=new")
		}
		out, _ := cmd.StdoutPipe()
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		if line, err := bufio.NewReader(out).ReadString('\n'); err != nil || line != "ready\n" {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			t.Fatalf("run %d: child did not start: %q %v", i, line, err)
		}
		switch i {
		case 0:
			if err := cmd.Wait(); err != nil {
				t.Fatalf("uninterrupted upgrade: %v", err)
			}
		case 1:
			if err, ok := cmd.Wait().(*exec.ExitError); !ok || err.ExitCode() != 91 {
				t.Fatalf("pre-publication exit: %v", err)
			}
		default:
			time.Sleep(time.Duration(rand.IntN(400)) * time.Millisecond)
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}

		check := vault_repository.New(filestore.Desktop{}, filestore.Files{})
		v, err := check.Open(ctx, vault.Location(filestore.FileURI(path)), []byte(master))
		check.Close()
		if err != nil {
			t.Fatalf("run %d: the vault does not open after a kill: %v", i, err)
		}
		copies := kept(t, path)
		for _, c := range copies {
			got := readFile(t, c)
			if reserved := len(got) == 0 && len(v.Items) == len(fixtureItems); !reserved && !bytes.Equal(got, old) {
				t.Fatalf("run %d: the kept copy %s has %d bytes that are not the old vault", i, filepath.Base(c), len(got))
			}
		}
		switch len(v.Items) {
		case len(fixtureItems):
			if i == 0 {
				t.Fatal("uninterrupted upgrade did not finish")
			}
			if !bytes.Equal(readFile(t, path), old) {
				t.Fatalf("run %d: the old vault changed without an upgrade", i)
			}
		case len(fixtureItems) + 1:
			if i == 1 {
				t.Fatal("interruption before keeping the old copy published the upgrade")
			}
			upgraded++
			if len(copies) != 1 {
				t.Fatalf("run %d: upgraded with %d kept copies", i, len(copies))
			}
		default:
			t.Fatalf("run %d: %d entries", i, len(v.Items))
		}
	}
	if upgraded == 0 || upgraded == 60 {
		t.Errorf("expected complete and interrupted upgrades, got %d of 60 complete", upgraded)
	}
}

func TestCrash_UpgradePublicationBoundaries(t *testing.T) {
	old := readFile(t, fixtureV2Path)
	for _, c := range []struct {
		stage   string
		version uint16
		copies  int
	}{{"new", 2, 0}, {"atomic", 2, 1}, {"published", 3, 1}} {
		t.Run(c.stage, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "old.sandi")
			if err := os.WriteFile(path, old, 0600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(os.Args[0], "-test.run=^TestHelperSaver$")
			cmd.Env = append(os.Environ(), "SANDI_SAVER_VAULT="+path, "SANDI_SAVER_UPGRADE=1", "SANDI_SAVER_STAGE="+c.stage)
			if out, err := cmd.CombinedOutput(); cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 91 {
				t.Fatalf("helper: %v, %s", err, out)
			}
			repo := vault_repository.New(filestore.Desktop{}, filestore.Files{})
			t.Cleanup(repo.Close)
			v, err := repo.Open(ctx, vault.Location(filestore.FileURI(path)), []byte(master))
			want := len(fixtureV2Items)
			if c.version == 3 {
				want++
			}
			if err != nil || version(t, path) != c.version || len(v.Items) != want {
				t.Fatalf("interrupted vault: %d items, %v", len(v.Items), err)
			}
			copies := kept(t, path)
			if len(copies) != c.copies || c.copies == 1 && !bytes.Equal(readFile(t, copies[0]), old) {
				t.Errorf("kept files: %v", copies)
			}
		})
	}
}
