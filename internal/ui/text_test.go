package ui

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// A wrapping Text breaks a long path, which has no spaces, inside its width.
func TestWrapBreaksLongPath(t *testing.T) {
	test.NewTempApp(t)
	path := "~/Workspace/projects/personal/sandi/testdata/vaults/a-rather-long-vault-name.sandi"
	txt := NewText(TextMeta, path).Wrap()
	txt.Resize(fyne.NewSize(160, 400))
	r := test.TempWidgetRenderer(t, txt).(*textRenderer)

	lines, _ := r.flow(160)
	if len(lines) < 2 {
		t.Fatalf("got %d line, want the path wrapped", len(lines))
	}
	var got strings.Builder
	for i, l := range lines {
		for _, rn := range l.runs {
			if rn.x+rn.w > 160 {
				t.Errorf("line %d: %q ends at %.1f, past the width 160", i, rn.text, rn.x+rn.w)
			}
			got.WriteString(rn.text)
		}
		if last := l.runs[len(l.runs)-1].text; i < len(lines)-1 && !strings.HasSuffix(last, "/") && !strings.HasSuffix(last, "-") {
			t.Errorf("line %d ends %q, want a break after a separator", i, last)
		}
	}
	if got.String() != path {
		t.Errorf("wrapped text %q, want %q", got.String(), path)
	}
}

// A word with no separator that is wider than the box breaks between characters.
func TestWrapBreaksLongWord(t *testing.T) {
	test.NewTempApp(t)
	word := strings.Repeat("x", 80)
	txt := NewText(TextBody, "Delete "+word+"?").Wrap()
	r := test.TempWidgetRenderer(t, txt).(*textRenderer)
	for i, l := range mustFlow(r, 120) {
		for _, rn := range l.runs {
			if rn.x+rn.w > 120 {
				t.Errorf("line %d: %q ends at %.1f, past the width 120", i, rn.text, rn.x+rn.w)
			}
		}
	}
}

// Words that fit stay whole: "and/or" is not split when the line has room for it.
func TestWrapKeepsWordsThatFit(t *testing.T) {
	test.NewTempApp(t)
	txt := NewText(TextBody, "copy and/or paste").Wrap()
	r := test.TempWidgetRenderer(t, txt).(*textRenderer)
	lines := mustFlow(r, 1000)
	if len(lines) != 1 || len(lines[0].runs) != 1 || lines[0].runs[0].text != "copy and/or paste" {
		t.Errorf("got %+v, want one unbroken line", lines)
	}
}

func mustFlow(r *textRenderer, width float32) []textLine {
	lines, _ := r.flow(width)
	return lines
}
