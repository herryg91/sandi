//go:build !android

package clipboard_test

import (
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/herryg91/sandi/internal/pkg/clipboard"
)

// systemClipboard is the toolkit's in-memory clipboard with a lock: the test app runs a due timer on the timer's goroutine.
type systemClipboard struct {
	mu  sync.Mutex
	sys fyne.Clipboard
}

func newClipboard() *systemClipboard { return &systemClipboard{sys: test.NewClipboard()} }

func (c *systemClipboard) Content() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.sys.Content()
}

func (c *systemClipboard) SetContent(s string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.sys.SetContent(s)
}

const short = 50 * time.Millisecond

func waitPast(d time.Duration) { time.Sleep(d + 100*time.Millisecond) }

func TestDesktop_ClearsAfterTimeout(t *testing.T) {
	test.NewTempApp(t)
	sys := newClipboard()
	c := clipboard.NewDesktop(sys)
	value := []byte("fake-password")
	at, err := c.Copy(value, short)
	if err != nil || sys.Content() != "fake-password" || time.Until(at) > short {
		t.Fatalf("copy: %v %q %v", err, sys.Content(), at)
	}
	value[0] = 'X' // the caller zeroes its own copy; the clipboard keeps its own
	waitPast(short)
	if sys.Content() != "" {
		t.Errorf("clipboard holds %q after the timeout", sys.Content())
	}
}

func TestDesktop_LeavesOtherValueAlone(t *testing.T) {
	test.NewTempApp(t)
	sys := newClipboard()
	c := clipboard.NewDesktop(sys)
	if _, err := c.Copy([]byte("fake-password"), short); err != nil {
		t.Fatal(err)
	}
	sys.SetContent("something the user copied")
	waitPast(short)
	if sys.Content() != "something the user copied" {
		t.Errorf("a different value was cleared: %q", sys.Content())
	}
}

func TestDesktop_ClearOnDemand(t *testing.T) {
	test.NewTempApp(t)
	sys := newClipboard()
	c := clipboard.NewDesktop(sys)
	if _, err := c.Copy([]byte("fake-password"), time.Hour); err != nil {
		t.Fatal(err)
	}
	c.Clear()
	if sys.Content() != "" {
		t.Errorf("Clear left %q", sys.Content())
	}
	c.Clear() // nothing copied: no effect
}

func TestDesktop_NewCopyRestartsTimer(t *testing.T) {
	test.NewTempApp(t)
	sys := newClipboard()
	c := clipboard.NewDesktop(sys)
	if _, err := c.Copy([]byte("first"), short); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Copy([]byte("second"), time.Hour); err != nil {
		t.Fatal(err)
	}
	waitPast(short)
	if sys.Content() != "second" {
		t.Errorf("the second value was cleared by the first timer: %q", sys.Content())
	}
}
