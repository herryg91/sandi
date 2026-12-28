package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// The version on screen is the one in FyneApp.toml, and the Android manifest carries the same.
func TestAppVersion(t *testing.T) {
	v := appVersion(fyneApp)
	if !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(v) {
		t.Fatalf("version in FyneApp.toml: %q", v)
	}
	manifest, err := os.ReadFile("AndroidManifest.xml")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(manifest), `android:versionName="`+v+`"`) {
		t.Errorf("android:versionName in AndroidManifest.xml is not %s", v)
	}
	if got := appVersion("[Details]\n  Name = \"Sandi\"\n"); got != "" {
		t.Errorf("no Version line: %q", got)
	}
}
