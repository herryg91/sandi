//go:build linux && !android

package syslock

import (
	"os"
	"time"

	"github.com/godbus/dbus/v5"
)

// linux listens to logind on the local system bus: PrepareForSleep, the session's Lock signal,
// and LockedHint, which desktop lockers set (research R11). Without a system bus only the clock works.
type linux struct {
	clock  Clock
	events chan Event
}

func New() Watcher {
	w := &linux{events: make(chan Event, 4)}
	conn, err := dbus.ConnectSystemBus()
	if err != nil {
		return w
	}
	var session dbus.ObjectPath
	manager := conn.Object("org.freedesktop.login1", "/org/freedesktop/login1")
	if err := manager.Call("org.freedesktop.login1.Manager.GetSessionByPID", 0, uint32(os.Getpid())).Store(&session); err != nil { // #nosec G115 -- a PID fits in 32 bits
		session = "/org/freedesktop/login1/session/auto"
	}
	rules := []string{
		"type='signal',interface='org.freedesktop.login1.Manager',member='PrepareForSleep'",
		"type='signal',interface='org.freedesktop.login1.Session',member='Lock',path='" + string(session) + "'",
		"type='signal',interface='org.freedesktop.DBus.Properties',member='PropertiesChanged',path='" + string(session) + "'",
	}
	for _, rule := range rules {
		if err := conn.BusObject().Call("org.freedesktop.DBus.AddMatch", 0, rule).Err; err != nil {
			_ = conn.Close()
			return w
		}
	}
	signals := make(chan *dbus.Signal, 8)
	conn.Signal(signals)
	// The listener runs for the life of the app and turns logind signals into events.
	go func() {
		for s := range signals {
			ev := None
			switch s.Name {
			case "org.freedesktop.login1.Manager.PrepareForSleep":
				if len(s.Body) == 1 && s.Body[0] == true {
					ev = Sleep
				}
			case "org.freedesktop.login1.Session.Lock":
				ev = ScreenLocked
			case "org.freedesktop.DBus.Properties.PropertiesChanged":
				if len(s.Body) >= 2 {
					changed, _ := s.Body[1].(map[string]dbus.Variant)
					if v, ok := changed["LockedHint"]; ok && v.Value() == true {
						ev = ScreenLocked
					}
				}
			}
			if ev == None {
				continue
			}
			select {
			case w.events <- ev:
			default:
			}
		}
	}()
	return w
}

func (w *linux) Poll() Event {
	if w.clock.Slept(time.Now()) {
		return Sleep
	}
	select {
	case ev := <-w.events:
		return ev
	default:
		return None
	}
}
