//go:build android

package a11y

import (
	"fmt"
	"strings"

	"github.com/herryg91/sandi/internal/pkg/androidx"
)

// Tree is the window's list of nodes, as TalkBack finds it.
type Tree struct{ press func(id uint64) }

// Join starts the list; press is called, on another goroutine, when the screen reader presses a node.
func Join(_ string, _ uintptr, press func(id uint64)) (*Tree, error) {
	return &Tree{press}, nil
}

// Show replaces the nodes.
func (t *Tree) Show(_ string, nodes []Node) {
	names, numbers := make([]string, len(nodes)), make([]string, len(nodes))
	for i, n := range nodes {
		focused := 0
		if n.Focused {
			focused = 1
		}
		names[i], numbers[i] = n.Name, fmt.Sprint(n.ID, int(n.Kind), focused, n.X, n.Y, n.W, n.H)
	}
	_ = androidx.ShowNodes(names, strings.Join(numbers, " "), t.press)
}

// Activate has nothing to do: Android knows which window is in front.
func (t *Tree) Activate(bool) {}
