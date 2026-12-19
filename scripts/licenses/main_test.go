package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckReport(t *testing.T) {
	entry := func(name, version, path, license string) string {
		return fmt.Sprintf("%q\t%q\t%q\t%q\n", name, version, path, license)
	}
	dualPath := filepath.Join(t.TempDir(), "github.com", "go-text", "render@v0.2.1", "LICENSE")
	if err := os.MkdirAll(filepath.Dir(dualPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dualPath, []byte("SPDX-License-Identifier: Unlicense OR BSD-3-Clause\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name, report, wantError string
	}{
		{"allowed license", entry("example.org/dep", "v1.0.0", "/a path/LICENSE", "BSD-3-Clause"), ""},
		{"unreviewed unlicense", entry("example.org/dep", "v1.0.0", "/tmp/LICENSE", "Unlicense"), "Unlicense"},
		{"changed go-text license", entry("github.com/go-text/render", "v0.2.1", dualPath, "Unlicense"), "Unlicense"},
		{"unreviewed go-text version", entry("github.com/go-text/render", "v0.2.2", dualPath, "Unlicense"), "v0.2.2"},
		{"nested go-text license", entry("github.com/go-text/typesetting/harfbuzz", "v0.3.5", "/tmp/harfbuzz/LICENSE", "Unlicense"), "harfbuzz"},
		{"unknown license", entry("example.org/dep", "v1.0.0", "Unknown", "Unknown"), "Unknown"},
		{"corrupt report", "invalid line", "read report row 1"},
		{"empty report", "", "empty license report"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := checkReport(strings.NewReader(tc.report))
			if tc.wantError == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.wantError) {
				t.Fatalf("got %v, want error containing %q", err, tc.wantError)
			}
		})
	}
}
