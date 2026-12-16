// Package syslock reports that the computer slept or its screen locked, so the vault can lock (research R11).
package syslock

import "time"

type Event int

const (
	None Event = iota
	Sleep
	ScreenLocked
)

// Watcher is polled about once a second by the UI.
type Watcher interface {
	Poll() Event
}

// SleepGap is how far wall-clock time may run ahead of monotonic time between polls before it counts as a sleep.
const SleepGap = 5 * time.Second

// Clock spots a sleep: the monotonic clock stops while macOS and Linux sleep, the wall clock does not.
// On Windows both keep running, so there a sleep shows up as a locked screen or as idle time instead.
type Clock struct {
	lastWall time.Time
	lastMono time.Time
}

// Slept reports whether the machine slept since the previous call.
func (c *Clock) Slept(now time.Time) bool {
	slept := false
	if !c.lastMono.IsZero() {
		wall := now.Round(0).Sub(c.lastWall)
		mono := now.Sub(c.lastMono)
		slept = wall-mono > SleepGap
	}
	c.lastWall, c.lastMono = now.Round(0), now
	return slept
}
