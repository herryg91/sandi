// Package a11y tells the system's screen reader what a window shows: Orca over the accessibility bus,
// VoiceOver through AppKit and TalkBack through views. Fyne's own bridge does it on Windows; on the
// other systems it is missing, keeps what has left the screen, or cannot be pressed (spec 003 research R6).
package a11y

import "errors"

// Kind is what a node is.
type Kind int

const (
	Label Kind = iota
	Button
	Field
	SecretField // a screen reader does not say the characters typed in it
)

// Node is one thing on screen. A node keeps its ID for as long as it says the same.
type Node struct {
	ID         uint64
	Name       string
	Kind       Kind
	Focused    bool
	X, Y, W, H int32 // pixels from the window's corner
}

// ErrOff means that there is no screen reader to tell, or no window yet.
var ErrOff = errors.New("a11y: no screen reader or no window")
