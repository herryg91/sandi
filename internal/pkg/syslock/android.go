//go:build android

package syslock

import "time"

// android has no screen-lock signal to poll: turning the screen off sends the app to the background,
// which the access usecase already locks on (research R11).
type android struct {
	clock Clock
}

func New() Watcher {
	return &android{}
}

func (w *android) Poll() Event {
	if w.clock.Slept(time.Now()) {
		return Sleep
	}
	return None
}
