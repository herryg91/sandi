package tests

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"unicode/utf8"
)

// The sizes on both sides of every limit of spec 003 (quickstart.md "Prepare the baseline").
var (
	textSizes = []int{1, 1024, 1025, 4096, 65536}
	fileSizes = []int{1, 262144}
)

// textSample is n bytes of synthetic text; above one byte it ends with a tab, supplementary
// characters, a blank line, indentation, trailing spaces and a final line break.
func textSample(n int) []byte {
	end := []byte("\t演示 🗝\n\n  sample  \n")
	if n <= len(end) {
		end = nil
	}
	return append(bytes.Repeat([]byte("x"), n-len(end)), end...)
}

// fileSample is n bytes that hold every byte value, zero included.
func fileSample(n int) []byte {
	all := make([]byte, 256)
	for i := range all {
		all[i] = byte(i)
	}
	return bytes.Repeat(all, n/256+1)[:n]
}

// writeSample puts a file sample in a folder the test owns and returns its path.
func writeSample(t *testing.T, name string, data []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestTypedSamples_AreExact(t *testing.T) {
	for _, n := range append([]int{65537}, textSizes...) {
		if s := textSample(n); len(s) != n || !utf8.Valid(s) {
			t.Errorf("text sample %d: %d bytes, valid %v", n, len(s), utf8.Valid(s))
		}
	}
	for _, n := range append([]int{0, 262145}, fileSizes...) {
		if got := readFile(t, writeSample(t, "sample.bin", fileSample(n))); len(got) != n {
			t.Errorf("file sample %d: %d bytes", n, len(got))
		}
	}
}
