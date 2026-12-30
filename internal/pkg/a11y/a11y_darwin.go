//go:build darwin && !ios

package a11y

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework AppKit

#include <stdint.h>
#include <stdlib.h>

void a11y_begin(uintptr_t window);
void a11y_node(uint64_t id, const char* name, int kind, int focused, int x, int y, int w, int h);
void a11y_end(void);
*/
import "C"

import (
	"sync/atomic"
	"unsafe"
)

var pressed atomic.Pointer[func(id uint64)]

// Tree is the window's list of nodes, as VoiceOver finds it.
type Tree struct{ window uintptr }

// Join starts the list of an NSWindow; press is called, on the main thread, when the screen reader presses a node.
func Join(_ string, window uintptr, press func(id uint64)) (*Tree, error) {
	if window == 0 {
		return nil, ErrOff
	}
	pressed.Store(&press)
	return &Tree{window}, nil
}

// Show replaces the nodes. It runs on the main thread.
func (t *Tree) Show(_ string, nodes []Node) {
	C.a11y_begin(C.uintptr_t(t.window))
	for _, n := range nodes {
		name, focused := C.CString(n.Name), C.int(0)
		if n.Focused {
			focused = 1
		}
		C.a11y_node(C.uint64_t(n.ID), name, C.int(n.Kind), focused, C.int(n.X), C.int(n.Y), C.int(n.W), C.int(n.H))
		C.free(unsafe.Pointer(name))
	}
	C.a11y_end()
}

// Activate has nothing to do: macOS knows which window is in front.
func (t *Tree) Activate(bool) {}

//export a11yPressed
func a11yPressed(id C.uint64_t) {
	if fn := pressed.Load(); fn != nil {
		(*fn)(uint64(id))
	}
}
