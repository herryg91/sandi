package hardening_test

import (
	"errors"
	"os"
	"os/exec"
	"strconv"
	"testing"

	"golang.org/x/sys/windows"

	"github.com/herryg91/onepass/internal/pkg/hardening"
)

// TestHelperOpener is not a test: it is the second process that tries to open the parent's memory.
func TestHelperOpener(t *testing.T) {
	target := os.Getenv("ONEPASS_OPEN_PID")
	if target == "" {
		t.Skip("helper process only")
	}
	pid, _ := strconv.Atoi(target)
	h, err := windows.OpenProcess(windows.PROCESS_VM_READ, false, uint32(pid))
	if err == nil {
		_ = windows.CloseHandle(h)
		os.Exit(10)
	}
	if errors.Is(err, windows.ERROR_ACCESS_DENIED) {
		os.Exit(0)
	}
	os.Exit(11)
}

// T71: after Apply, another process of the same user cannot open this one for PROCESS_VM_READ.
func TestHarden_WindowsDACL(t *testing.T) {
	if err := hardening.Apply(); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestHelperOpener$")
	cmd.Env = append(os.Environ(), "ONEPASS_OPEN_PID="+strconv.Itoa(os.Getpid()))
	err := cmd.Run()
	var exit *exec.ExitError
	switch {
	case err == nil:
	case errors.As(err, &exit) && exit.ExitCode() == 10:
		t.Fatal("a same-user process opened this process with PROCESS_VM_READ")
	default:
		t.Fatalf("opener failed in an unexpected way: %v", err)
	}
}
