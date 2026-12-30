//go:build !android

package clipboard

import (
	"bytes"
	"crypto/subtle"
	"sync"
	"time"
	"unicode/utf8"

	"fyne.io/fyne/v2"

	"github.com/herryg91/sandi/internal/pkg/apperror"
)

// Desktop is the clipboard on macOS, Windows and Linux. Copy and Clear run on the Fyne main thread.
type Desktop struct {
	sys   fyne.Clipboard
	mu    sync.Mutex
	value []byte
	until time.Time
	timer *time.Timer
}

func NewDesktop(sys fyne.Clipboard) *Desktop {
	return &Desktop{sys: sys}
}

func (d *Desktop) Guarded() bool { return true }

// Copy replaces any value Sandi copied before and starts its timer again.
func (d *Desktop) Copy(value []byte, clearAfter time.Duration) (time.Time, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	// The system clipboard holds text that ends at the first zero byte: such a value would be cut silently.
	if bytes.IndexByte(value, 0) >= 0 || !utf8.Valid(value) {
		return time.Time{}, apperror.New(apperror.ClipboardUnavailable, "")
	}
	if d.timer != nil {
		d.timer.Stop()
	}
	clear(d.value)
	d.value = bytes.Clone(value)
	d.until = time.Now().Add(clearAfter)
	// S6: Fyne's clipboard takes a string, which cannot be zeroed.
	d.sys.SetContent(string(value))
	if got := []byte(d.sys.Content()); len(got) > 0 {
		same := subtle.ConstantTimeCompare(got, value) == 1
		clear(got)
		if !same {
			d.sys.SetContent("")
			clear(d.value)
			d.value = nil
			return time.Time{}, apperror.New(apperror.ClipboardUnavailable, "")
		}
	}
	// The timer fires on its own goroutine; the system clipboard must be used on the main thread.
	// A timer that fired just before a newer Copy moved the deadline does nothing.
	d.timer = time.AfterFunc(clearAfter, func() {
		fyne.Do(func() {
			d.mu.Lock()
			due := d.value != nil && !time.Now().Before(d.until)
			d.mu.Unlock()
			if due {
				d.Clear()
			}
		})
	})
	return d.until, nil
}

// Clear empties the clipboard only if it still holds the value Sandi copied (research R12).
func (d *Desktop) Clear() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.timer != nil {
		d.timer.Stop()
		d.timer = nil
	}
	if d.value == nil {
		return
	}
	now := []byte(d.sys.Content())
	if subtle.ConstantTimeCompare(now, d.value) == 1 {
		d.sys.SetContent("")
	}
	clear(now)
	clear(d.value)
	d.value = nil
}
