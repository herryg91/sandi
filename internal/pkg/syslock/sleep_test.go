package syslock

import (
	"testing"
	"time"
)

func TestClock_Sleep(t *testing.T) {
	now := time.Now()
	var c Clock
	if c.Slept(now) {
		t.Error("the first poll reported a sleep")
	}
	if c.Slept(now.Add(time.Second)) {
		t.Error("a normal tick reported a sleep")
	}
	// Ten seconds passed on the wall clock, one on the monotonic clock.
	c = Clock{lastWall: now.Round(0).Add(-10 * time.Second), lastMono: now.Add(-time.Second)}
	if !c.Slept(now) {
		t.Error("a 9 s gap was not reported as a sleep")
	}
	c = Clock{lastWall: now.Round(0).Add(-4 * time.Second), lastMono: now.Add(-time.Second)}
	if c.Slept(now) {
		t.Error("a 3 s gap was reported as a sleep")
	}
}

func TestNew_Polls(t *testing.T) {
	w := New()
	if ev := w.Poll(); ev == Sleep {
		t.Errorf("first poll: %v", ev)
	}
}
