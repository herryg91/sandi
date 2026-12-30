//go:build !android

package clipboard_test

import (
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"

	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/clipboard"
)

// cutting is a system clipboard that keeps only part of what it is given.
type cutting struct{ content string }

func (c *cutting) Content() string     { return c.content }
func (c *cutting) SetContent(s string) { c.content = s[:min(len(s), 4)] }

func TestOwnership_ExactOrNothing(t *testing.T) {
	test.NewTempApp(t)
	for name, value := range map[string]string{"zero byte": "a\x00b", "not UTF-8": "a\xff"} {
		sys := newClipboard()
		sys.SetContent("the user's own")
		if _, err := clipboard.NewDesktop(sys).Copy([]byte(value), time.Hour); !apperror.Is(err, apperror.ClipboardUnavailable) {
			t.Errorf("%s: %v", name, err)
		}
		if sys.Content() != "the user's own" {
			t.Errorf("%s: a refused copy changed the clipboard to %q", name, sys.Content())
		}
	}
	sys := &cutting{}
	if _, err := clipboard.NewDesktop(sys).Copy([]byte("fake long text"), time.Hour); !apperror.Is(err, apperror.ClipboardUnavailable) || sys.content != "" {
		t.Errorf("a cut copy: %v, clipboard %q", err, sys.content)
	}
	whole := " \tline\r\n\n演示 🗝 \n" + strings.Repeat("x", 65000)
	ok := newClipboard()
	if _, err := clipboard.NewDesktop(ok).Copy([]byte(whole), time.Hour); err != nil || ok.Content() != whole {
		t.Errorf("whitespace and line breaks changed: %v", err)
	}
}

// A replacement survives the timer, a lock and a quit; so does a value copied after a lock.
func TestOwnership_ReplacementSurvives(t *testing.T) {
	test.NewTempApp(t)
	sys := newClipboard()
	c := clipboard.NewDesktop(sys)
	if _, err := c.Copy([]byte("fake text"), short); err != nil {
		t.Fatal(err)
	}
	sys.SetContent("fake text, but longer")
	c.Clear()
	if sys.Content() != "fake text, but longer" {
		t.Errorf("a lock cleared a replacement: %q", sys.Content())
	}
	sys.SetContent("fake text")
	waitPast(short)
	c.Clear()
	if sys.Content() != "fake text" {
		t.Error("a stale timer or a second clear took a value that is no longer Sandi's")
	}
}
