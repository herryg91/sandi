//go:build linux && !android

package tests

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/domain/vault/repository/vault_repository"
	"github.com/herryg91/sandi/internal/pkg/filestore"
)

// TestHelperMemscan is not a test: it is the child TestSideLeak_ProcessMemory reads from outside.
// It opens the vault it is given through the real domain and repository, without process hardening,
// and stops after each phase until the parent has scanned it.
func TestHelperMemscan(t *testing.T) {
	if os.Getenv("SANDI_MEMSCAN_CHILD") == "" {
		t.Skip("helper process only")
	}
	in := bufio.NewReader(os.Stdin)
	path := os.Getenv("SANDI_MEMSCAN_CHILD")
	ctx := context.Background()
	v := vault.New(vault_repository.New(filestore.Desktop{}, filestore.Files{}))
	m := []byte(master)
	err := v.Open(ctx, vault.Location(filestore.FileURI(path)), m)
	clear(m)
	if err != nil {
		os.Exit(3)
	}
	_, _ = os.Stdout.WriteString("unlocked\n")
	_, _ = in.ReadString('\n')

	summaries, _ := rowsOf(v.ListItems("", nil))
	for _, s := range summaries {
		if notes, err := v.Reveal(s.ID, vault.SecretNotes); err == nil {
			clear(notes)
		}
		first := s.Credentials[0]
		for _, field := range []vault.SecretField{vault.SecretPassword, vault.SecretText} {
			if plain, err := v.Reveal(first.ID, field); err == nil {
				clear(plain)
			}
		}
		if first.Kind == vault.KindFile {
			m := []byte(master)
			req, err := v.BeginDownload(ctx, first.ID, m)
			clear(m)
			if err != nil {
				os.Exit(4)
			}
			if err := v.FinishDownload(ctx, req.ID, vault.Location(filestore.FileURI(filepath.Dir(path))), "copy.bin"); err != nil {
				os.Exit(5)
			}
		}
	}
	_, _ = os.Stdout.WriteString("revealed\n")
	_, _ = in.ReadString('\n')

	v.Lock()
	runtime.GC()
	_, _ = os.Stdout.WriteString("locked\n")
	_, _ = in.ReadString('\n')
	os.Exit(0)
}

// scan reads every anonymous mapping of pid (heap, stacks, mmap'd memory; not the binary's own
// read-only data, which holds this test's string constants) and reports which needles it holds.
func scan(t *testing.T, pid int, needles map[string][]byte) []string {
	t.Helper()
	maps, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/maps")
	if err != nil {
		t.Fatal(err)
	}
	mem, err := os.Open("/proc/" + strconv.Itoa(pid) + "/mem")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = mem.Close() }()
	found := map[string]bool{}
	for _, line := range strings.Split(string(maps), "\n") {
		f := strings.Fields(line)
		if len(f) < 5 || f[1][0] != 'r' || f[4] != "0" || (len(f) > 5 && f[5] != "[heap]" && f[5] != "[stack]") {
			continue
		}
		var start, end uint64
		if _, err := fmt.Sscanf(f[0], "%x-%x", &start, &end); err != nil || end-start > 1<<30 {
			continue
		}
		buf := make([]byte, end-start)
		n, err := mem.ReadAt(buf, int64(start)) // #nosec G115 -- a user-space address
		if err != nil && err != io.EOF && n == 0 {
			continue
		}
		for name, needle := range needles {
			if bytes.Contains(buf[:n], needle) {
				found[name] = true
			}
		}
	}
	var out []string
	for name := range found {
		out = append(out, name)
	}
	return out
}

// T34: after unlock and after a reveal, no fixture password or note is anywhere in the app's
// memory; after lock, neither are they. Titles and shown file names are reported after lock, not failed: see the
// threat model.
func TestSideLeak_ProcessMemory(t *testing.T) {
	v1, _ := filepath.Abs("../testdata/vault-v1.sandi")
	typed := filepath.Join(t.TempDir(), "typed.sandi")
	source := filepath.Join(filepath.Dir(typed), "name-of-"+"the-key.bin")
	body := bytes.Repeat([]byte("body-of-"+"the-file\x00"), 200)
	if err := os.WriteFile(source, body, 0o600); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	v := vault.New(vault_repository.New(filestore.Desktop{}, filestore.Files{}))
	if err := v.Create(ctx, vault.Location(filestore.FileURI(typed)), []byte(master), []byte(master), true); err != nil {
		t.Fatal(err)
	}
	if _, err := v.AddItem(ctx, vault.ItemInput{Title: "Fake Codes", Folder: vault.FolderChoice{Name: "Folder name marker"}, Credentials: []vault.CredentialInput{
		{Kind: vault.KindText, Text: []byte("line-of-" + "the-text\n"), Name: "Credential name marker"},
		{Kind: vault.KindLogin, Name: "User password", Password: []byte("second-secret-" + "never-revealed")},
	}}); err != nil {
		t.Fatal(err)
	}
	upload, err := v.BeginUpload(0, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	draft, err := v.FinishUpload(ctx, upload.ID, vault.Location(filestore.FileURI(source)))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := v.AddItem(ctx, vault.ItemInput{Title: "Fake Key", Credentials: []vault.CredentialInput{{Kind: vault.KindFile, FileDraft: draft.ID, Name: "File"}}}); err != nil {
		t.Fatal(err)
	}
	v.Lock()

	// Built in the parent only, so the child's heap never holds them.
	t.Run("version 1", func(t *testing.T) {
		scanSession(t, v1, map[string][]byte{
			"password 1": []byte("fake-pw-" + "1-not-real"),
			"password 2": []byte("fake-pw-" + "2-not-real"),
			"note":       []byte("fake recovery" + " note"),
		}, map[string][]byte{"title 1": []byte("Example " + "Mail"), "title 2": []byte("Example " + "Bank")})
	})
	t.Run("typed", func(t *testing.T) {
		scanSession(t, typed, map[string][]byte{
			"text":           []byte("line-of-" + "the-text"),
			"file body":      []byte("body-of-" + "the-file"),
			"unopened login": []byte("second-secret-" + "never-revealed"),
		}, map[string][]byte{
			"title 1": []byte("Fake " + "Codes"), "title 2": []byte("Fake " + "Key"), "file name": []byte("name-of-" + "the-key"),
			"folder name": []byte("Folder name " + "marker"), "credential name": []byte("Credential name " + "marker"),
		})
	})
}

// scanSession reads the memory of a child that opens, reveals, downloads and locks the vault at path.
func scanSession(t *testing.T, path string, secrets, titles map[string][]byte) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestHelperMemscan$")
	cmd.Env = append(os.Environ(), "SANDI_MEMSCAN_CHILD="+path)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	out := bufio.NewReader(stdout)

	for _, phase := range []string{"unlocked", "revealed", "locked"} {
		line, err := out.ReadString('\n')
		if err != nil || line != phase+"\n" {
			t.Fatalf("child at %q: %q %v", phase, line, err)
		}
		if hits := scan(t, cmd.Process.Pid, secrets); len(hits) > 0 {
			t.Errorf("%s: process memory holds %v", phase, hits)
		}
		// A file name is sealed until the details or a download show it, and is a string from then on (S7).
		if name := titles["file name"]; phase == "unlocked" && name != nil && len(scan(t, cmd.Process.Pid, map[string][]byte{"": name})) > 0 {
			t.Error("unlocked: process memory holds a file name that nobody asked for")
		}
		if phase == "locked" {
			if hits := scan(t, cmd.Process.Pid, titles); len(hits) > 0 {
				t.Logf("locked: freed heap still holds %v (Go does not clear freed memory; threat model)", hits)
			}
		}
		if _, err := stdin.Write([]byte("next\n")); err != nil {
			t.Fatal(err)
		}
	}
}
