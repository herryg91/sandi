// Package usecase_test guards Principle VIII: every usecase is a business case from the usecase map in docs/CONVENTIONS.md.
package usecase_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestUsecasesAreBusinessCases(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var usecases []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		// A folder left with no Go files (only .DS_Store) is not a usecase.
		goFiles, err := filepath.Glob(filepath.Join(e.Name(), "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		if len(goFiles) > 0 {
			usecases = append(usecases, e.Name())
		}
	}

	entries, err = os.ReadDir("../domain")
	if err != nil {
		t.Fatal(err)
	}
	var domains []string
	for _, e := range entries {
		if e.IsDir() {
			domains = append(domains, e.Name())
		}
	}

	doc, err := os.ReadFile("../../docs/CONVENTIONS.md")
	if err != nil {
		t.Fatal(err)
	}
	_, after, found := strings.Cut(string(doc), "**Usecase map**")
	if !found {
		t.Fatal("docs/CONVENTIONS.md has no **Usecase map**")
	}
	var mapped []string
	for line := range strings.SplitSeq(after, "\n") {
		if strings.HasPrefix(line, "| `") {
			cells := strings.Split(strings.Trim(line, "|"), "|")
			mapped = append(mapped, strings.Trim(strings.TrimSpace(cells[0]), "`"))
		}
	}
	if len(mapped) == 0 {
		t.Fatal("the usecase map in docs/CONVENTIONS.md lists no case")
	}

	for _, u := range usecases {
		if slices.Contains(domains, u) || slices.Contains(domains, u+"s") || slices.Contains(domains, strings.TrimSuffix(u, "s")) {
			t.Errorf("usecase %q is named after a domain; name it after the business case (Principle VIII)", u)
		}
		if !slices.Contains(mapped, u) {
			t.Errorf("usecase %q is not in the usecase map of docs/CONVENTIONS.md", u)
		}
	}
}
