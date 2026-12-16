//go:build linux || darwin

package hardening_test

import (
	"testing"

	"golang.org/x/sys/unix"

	"github.com/herryg91/onepass/internal/pkg/hardening"
)

// T35: core dumps are off once Apply has run.
func TestSideLeak_NoCoreDump(t *testing.T) {
	if err := hardening.Apply(); err != nil {
		t.Fatal(err)
	}
	var lim unix.Rlimit
	if err := unix.Getrlimit(unix.RLIMIT_CORE, &lim); err != nil {
		t.Fatal(err)
	}
	if lim.Cur != 0 || lim.Max != 0 {
		t.Errorf("RLIMIT_CORE = %d/%d, want 0/0", lim.Cur, lim.Max)
	}
}
