// Package hardening keeps other processes out of OnePass's memory and turns core dumps off (research R21).
package hardening

import "golang.org/x/sys/unix"

// Apply makes the process not dumpable, which also stops same-user ptrace and /proc/<pid>/mem; Android included.
func Apply() error {
	if err := unix.Prctl(unix.PR_SET_DUMPABLE, 0, 0, 0, 0); err != nil {
		return err
	}
	return unix.Setrlimit(unix.RLIMIT_CORE, &unix.Rlimit{Cur: 0, Max: 0})
}
