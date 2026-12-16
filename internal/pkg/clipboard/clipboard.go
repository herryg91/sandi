// Package clipboard copies a secret and clears it after a timeout (Principle VI, research R12).
package clipboard

import "time"

// Clipboard holds at most one value copied by OnePass at a time.
type Clipboard interface {
	// Copy puts value on the clipboard and clears it after clearAfter; it returns when that will be.
	Copy(value []byte, clearAfter time.Duration) (time.Time, error)
	// Clear removes the value OnePass copied, if the clipboard still holds it (always on Android).
	Clear()
}
