package hardening_test

import (
	"errors"
	"os"
	"strconv"
	"testing"

	"golang.org/x/sys/unix"

	"github.com/herryg91/onepass/internal/pkg/hardening"
)

// T70: after Apply, another process of the same user can neither read /proc/<pid>/mem nor attach with ptrace.
func TestHarden_LinuxNoSameUserRead(t *testing.T) {
	plain := startChild(t, "plain")
	f, err := os.Open("/proc/" + strconv.Itoa(plain.Process.Pid) + "/mem")
	if err != nil {
		t.Skipf("this environment already forbids reading a child's memory (%v); the test cannot tell hardening apart", err)
	}
	_ = f.Close()

	child := startChild(t, "hardened")
	pid := child.Process.Pid
	f, err = os.Open("/proc/" + strconv.Itoa(pid) + "/mem")
	if err == nil {
		_ = f.Close()
		t.Fatal("read /proc/<pid>/mem of a hardened process")
	}
	if !errors.Is(err, unix.EACCES) && !errors.Is(err, unix.EPERM) {
		t.Errorf("open /proc/<pid>/mem: %v, want EACCES or EPERM", err)
	}
	err = unix.PtraceAttach(pid)
	if err == nil {
		_ = unix.PtraceDetach(pid)
		t.Fatal("ptrace attached to a hardened process")
	}
	if !errors.Is(err, unix.EPERM) && !errors.Is(err, unix.EACCES) {
		t.Errorf("ptrace attach: %v, want EPERM", err)
	}
}

// T35, Linux part: the process is not dumpable.
func TestSideLeak_NoCoreDumpNotDumpable(t *testing.T) {
	if err := hardening.Apply(); err != nil {
		t.Fatal(err)
	}
	v, err := unix.PrctlRetInt(unix.PR_GET_DUMPABLE, 0, 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if v != 0 {
		t.Errorf("PR_GET_DUMPABLE = %d, want 0", v)
	}
}
