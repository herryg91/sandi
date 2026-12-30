// Package clipboard copies a secret and clears it after a timeout (Principle VI, research R12).
package clipboard

import "time"

// Clipboard holds at most one value copied by Sandi at a time.
type Clipboard interface {
	// Copy puts value on the clipboard and clears it after clearAfter; it returns when that will be.
	Copy(value []byte, clearAfter time.Duration) (time.Time, error)
	// Guarded reports whether a timed clear can first check that the clipboard still holds Sandi's value,
	// also while another app is in front (spec 003 validation/platforms.md).
	Guarded() bool
	// Clear removes the value Sandi copied, if the clipboard still holds it (always on Android).
	Clear()
}
