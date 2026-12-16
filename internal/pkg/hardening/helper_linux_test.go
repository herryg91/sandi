package hardening_test

import (
	"bufio"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/herryg91/onepass/internal/pkg/hardening"
)

// TestHelperChild is not a test: it is the child process the hardening tests start and read from outside.
func TestHelperChild(t *testing.T) {
	mode := os.Getenv("ONEPASS_HARDENING_CHILD")
	if mode == "" {
		t.Skip("helper process only")
	}
	if mode == "hardened" {
		if err := hardening.Apply(); err != nil {
			os.Exit(3)
		}
	}
	_, _ = os.Stdout.WriteString("ready\n")
	time.Sleep(30 * time.Second)
	os.Exit(0)
}

// startChild starts this test binary as a child, hardened or not, and waits until it is ready.
func startChild(t *testing.T, mode string) *exec.Cmd {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestHelperChild$")
	cmd.Env = append(os.Environ(), "ONEPASS_HARDENING_CHILD="+mode)
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	line, err := bufio.NewReader(out).ReadString('\n')
	if err != nil || line != "ready\n" {
		t.Fatalf("child did not start: %q %v", line, err)
	}
	return cmd
}
