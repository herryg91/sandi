//go:build darwin

package syslock

/*
#cgo LDFLAGS: -framework CoreGraphics -framework CoreFoundation
#include <CoreGraphics/CoreGraphics.h>

static int onepassScreenLocked(void) {
	CFDictionaryRef d = CGSessionCopyCurrentDictionary();
	if (d == NULL) {
		return 0;
	}
	int locked = 0;
	CFTypeRef v = CFDictionaryGetValue(d, CFSTR("CGSSessionScreenIsLocked"));
	if (v != NULL && CFGetTypeID(v) == CFBooleanGetTypeID()) {
		locked = CFBooleanGetValue((CFBooleanRef)v);
	}
	CFRelease(d);
	return locked;
}
*/
import "C"

import "time"

// screenCheckEvery is how often the session dictionary is read (research R11).
const screenCheckEvery = 2 * time.Second

type darwin struct {
	clock     Clock
	lastCheck time.Time
}

func New() Watcher {
	return &darwin{}
}

func (w *darwin) Poll() Event {
	now := time.Now()
	if w.clock.Slept(now) {
		return Sleep
	}
	if now.Sub(w.lastCheck) < screenCheckEvery {
		return None
	}
	w.lastCheck = now
	if C.onepassScreenLocked() != 0 {
		return ScreenLocked
	}
	return None
}
