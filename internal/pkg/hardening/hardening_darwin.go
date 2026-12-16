// Package hardening keeps other processes out of OnePass's memory and turns core dumps off (research R21).
package hardening

import "golang.org/x/sys/unix"

// Apply turns core dumps off; debugger attach is blocked by the hardened-runtime signature of release builds.
func Apply() error {
	return unix.Setrlimit(unix.RLIMIT_CORE, &unix.Rlimit{Cur: 0, Max: 0})
}
