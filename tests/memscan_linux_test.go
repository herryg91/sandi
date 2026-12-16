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

	"github.com/herryg91/onepass/internal/domain/vault"
	"github.com/herryg91/onepass/internal/domain/vault/repository/vault_repository"
	"github.com/herryg91/onepass/internal/pkg/filestore"
)

// TestHelperMemscan is not a test: it is the child TestSideLeak_ProcessMemory reads from outside.
// It opens the v1 fixture through the real domain and repository, without process hardening,
// and stops after each phase until the parent has scanned it.
func TestHelperMemscan(t *testing.T) {
	if os.Getenv("ONEPASS_MEMSCAN_CHILD") == "" {
		t.Skip("helper process only")
	}
	in := bufio.NewReader(os.Stdin)
	path, _ := filepath.Abs("../testdata/vault-v1.onepass")
	ctx := context.Background()
	v := vault.New(vault_repository.New(filestore.Desktop{}))
	m := []byte(master)
	err := v.Open(ctx, vault.Location(filestore.FileURI(path)), m)
	clear(m)
	if err != nil {
		os.Exit(3)
	}
	_, _ = os.Stdout.WriteString("unlocked\n")
	_, _ = in.ReadString('\n')

	summaries, _ := v.Summaries("")
	for _, s := range summaries {
		for _, f := range []vault.SecretField{vault.SecretPassword, vault.SecretNotes} {
			b, err := v.Reveal(s.ID, f)
			if err == nil {
				clear(b)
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
// memory; after lock, neither are they. Titles are reported after lock, not failed: see the
// threat model.
func TestSideLeak_ProcessMemory(t *testing.T) {
	cmd := exec.Command(os.Args[0], "-test.run=^TestHelperMemscan$")
	cmd.Env = append(os.Environ(), "ONEPASS_MEMSCAN_CHILD=1")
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

	// Built here, in the parent only, so the child's heap never holds them.
	secrets := map[string][]byte{
		"password 1": []byte("fake-pw-" + "1-not-real"),
		"password 2": []byte("fake-pw-" + "2-not-real"),
		"note":       []byte("fake recovery" + " note"),
	}
	titles := map[string][]byte{
		"title 1": []byte("Example " + "Mail"),
		"title 2": []byte("Example " + "Bank"),
	}
	for _, phase := range []string{"unlocked", "revealed", "locked"} {
		line, err := out.ReadString('\n')
		if err != nil || line != phase+"\n" {
			t.Fatalf("child at %q: %q %v", phase, line, err)
		}
		if hits := scan(t, cmd.Process.Pid, secrets); len(hits) > 0 {
			t.Errorf("%s: process memory holds %v", phase, hits)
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
