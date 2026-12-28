package main

import (
	_ "embed"
	"regexp"
)

// fyneApp is the app's metadata file, the one place the release version is written. It is embedded
// because Fyne's own metadata is missing from binaries that `go build` makes, such as the macOS release.
//
//go:embed FyneApp.toml
var fyneApp string

var versionLine = regexp.MustCompile(`(?m)^\s*Version\s*=\s*"([^"]+)"`)

// appVersion is Version in FyneApp.toml, such as "0.2.2", or "" when the file has none.
func appVersion(toml string) string {
	if m := versionLine.FindStringSubmatch(toml); m != nil {
		return m[1]
	}
	return ""
}
