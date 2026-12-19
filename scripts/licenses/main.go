// Command licenses checks the Go dependency licenses against the project allowlist.
package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

var allowed = []string{
	"Apache-2.0", "BSD-2-Clause", "BSD-3-Clause", "ISC", "MIT", "Zlib",
	"LGPL-2.1", "LGPL-3.0", "GPL-3.0", "MPL-2.0",
}

// Both upstream root files contain the same Unlicense OR BSD-3-Clause grant.
// Sandi uses the BSD-3-Clause option for these exact files, leaving nested licenses in the scan.
const goTextLicenseSHA256 = "6b1bf94c77d7faa0ce94f8745595bfaf4c404f8b3873f5c2ce55ca15f8e44eca"

var goTextVersions = map[string]string{
	"github.com/go-text/render":      "v0.2.1",
	"github.com/go-text/typesetting": "v0.3.5",
}

func main() {
	cmd := exec.Command("go", "run", "github.com/google/go-licenses/v2@v2.0.1",
		"report", "--template", "scripts/licenses/report.tmpl", "./...")
	cmd.Stderr = os.Stderr
	report, err := cmd.Output()
	if err == nil {
		err = checkReport(bytes.NewReader(report))
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "licenses:", err)
		os.Exit(1)
	}
	fmt.Println("licenses: dependency licenses pass")
}

func checkReport(report io.Reader) error {
	scanner := bufio.NewScanner(report)
	var violations []error
	rows := 0
	for scanner.Scan() {
		rows++
		var name, version, path, license string
		if _, err := fmt.Sscanf(scanner.Text(), "%q\t%q\t%q\t%q", &name, &version, &path, &license); err != nil {
			return fmt.Errorf("read report row %d: %w", rows, err)
		}
		if path == "" || path == "Unknown" || (!slices.Contains(allowed, license) && !usesBSDOption(name, version, path, license)) {
			violations = append(violations, fmt.Errorf("license %q is not allowed for %s %s (%s)", license, name, version, path))
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	if rows == 0 {
		return errors.New("empty license report")
	}
	return errors.Join(violations...)
}

func usesBSDOption(name, version, path, license string) bool {
	if license != "Unlicense" || version == "" || goTextVersions[name] != version {
		return false
	}
	if !strings.HasSuffix(filepath.ToSlash(path), "/"+name+"@"+version+"/LICENSE") {
		return false
	}
	data, err := os.ReadFile(path)
	return err == nil && fmt.Sprintf("%x", sha256.Sum256(data)) == goTextLicenseSHA256
}
