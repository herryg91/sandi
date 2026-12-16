//go:build windows

package syslock

import (
	"time"

	"golang.org/x/sys/windows"
)

const desktopSwitchDesktop = 0x0100

var (
	user32           = windows.NewLazySystemDLL("user32.dll")
	openInputDesktop = user32.NewProc("OpenInputDesktop")
	closeDesktop     = user32.NewProc("CloseDesktop")
)

type win struct {
	clock Clock
}

func New() Watcher {
	return &win{}
}

// Poll reports a locked screen when the input desktop cannot be opened, as on the lock screen (research R11).
func (w *win) Poll() Event {
	if w.clock.Slept(time.Now()) {
		return Sleep
	}
	h, _, _ := openInputDesktop.Call(0, 0, desktopSwitchDesktop)
	if h == 0 {
		return ScreenLocked
	}
	_, _, _ = closeDesktop.Call(h)
	return None
}
