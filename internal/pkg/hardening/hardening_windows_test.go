package hardening_test

import (
	"errors"
	"os"
	"os/exec"
	"strconv"
	"testing"

	"golang.org/x/sys/windows"

	"github.com/herryg91/sandi/internal/pkg/hardening"
)

// TestHelperOpener is not a test: it is the second process that tries to open the parent's memory.
func TestHelperOpener(t *testing.T) {
	target := os.Getenv("SANDI_OPEN_PID")
	if target == "" {
		t.Skip("helper process only")
	}
	pid, _ := strconv.Atoi(target)
	// SeDebugPrivilege opens any process whatever its DACL. CI runs as an elevated admin, which the
	// threat model leaves out of scope; drop it so the helper acts as an ordinary same-user process.
	if dropDebugPrivilege() != nil {
		os.Exit(12)
	}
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

// dropDebugPrivilege removes SeDebugPrivilege from this process's token, if the token has it.
func dropDebugPrivilege() error {
	var tok windows.Token
	if err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_ADJUST_PRIVILEGES|windows.TOKEN_QUERY, &tok); err != nil {
		return err
	}
	defer func() { _ = tok.Close() }()
	var luid windows.LUID
	if err := windows.LookupPrivilegeValue(nil, windows.StringToUTF16Ptr("SeDebugPrivilege"), &luid); err != nil {
		return err
	}
	tp := windows.Tokenprivileges{PrivilegeCount: 1}
	tp.Privileges[0] = windows.LUIDAndAttributes{Luid: luid, Attributes: windows.SE_PRIVILEGE_REMOVED}
	err := windows.AdjustTokenPrivileges(tok, false, &tp, 0, nil, nil)
	if errors.Is(err, windows.ERROR_NOT_ALL_ASSIGNED) {
		return nil // the token never had it
	}
	return err
}

// T71: after Apply, another process of the same user cannot open this one for PROCESS_VM_READ.
func TestHarden_WindowsDACL(t *testing.T) {
	if err := hardening.Apply(); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestHelperOpener$")
	cmd.Env = append(os.Environ(), "SANDI_OPEN_PID="+strconv.Itoa(os.Getpid()))
	err := cmd.Run()
	var exit *exec.ExitError
	switch {
	case err == nil:
	case errors.As(err, &exit) && exit.ExitCode() == 10:
		t.Fatal("a same-user process opened this process with PROCESS_VM_READ")
	case errors.As(err, &exit) && exit.ExitCode() == 12:
		t.Fatal("the opener could not drop SeDebugPrivilege")
	default:
		t.Fatalf("opener failed in an unexpected way: %v", err)
	}
}
