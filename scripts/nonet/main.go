// Command nonet fails when a package outside the standard library imports a networking package
// and that import edge is not on the allow-list of research R3 (threat T40).
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"sort"
	"strings"
)

var networking = []string{"net", "net/http", "net/rpc", "net/smtp", "net/mail", "net/textproto", "crypto/tls"}

// Edges Fyne brings in without opening connections, x/sys/windows (socket types for its syscall
// wrappers; we use it for the DACL, VirtualLock and OpenInputDesktop), and netguard, which imports
// net/http to disable it (research R3).
var allowed = []string{
	"fyne.io/fyne/v2 -> net/http",
	"fyne.io/fyne/v2/internal/repository -> net/http",
	"fyne.io/fyne/v2/storage/repository -> net",
	"github.com/godbus/dbus/v5 -> net",
	"golang.org/x/sys/windows -> net",
	"github.com/herryg91/onepass/internal/pkg/netguard -> net/http",
}

var targets = []string{"darwin/arm64", "windows/amd64", "linux/amd64", "android/arm64"}

type pkg struct {
	ImportPath string
	Standard   bool
	Imports    []string
}

func main() {
	var bad []string
	for _, target := range targets {
		goos, goarch, _ := strings.Cut(target, "/")
		cmd := exec.Command("go", "list", "-deps", "-json", ".")
		cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH="+goarch, "CGO_ENABLED=1")
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			fmt.Fprintf(os.Stderr, "nonet: go list for %s: %v\n%s", target, err, stderr.String())
			os.Exit(2)
		}
		dec := json.NewDecoder(bytes.NewReader(out))
		for {
			var p pkg
			if err := dec.Decode(&p); err == io.EOF {
				break
			} else if err != nil {
				fmt.Fprintf(os.Stderr, "nonet: decode %s: %v\n", target, err)
				os.Exit(2)
			}
			if p.Standard {
				continue
			}
			for _, imp := range p.Imports {
				edge := p.ImportPath + " -> " + imp
				if slices.Contains(networking, imp) && !slices.Contains(allowed, edge) {
					bad = append(bad, target+": "+edge)
				}
			}
		}
	}
	if len(bad) > 0 {
		sort.Strings(bad)
		fmt.Fprintln(os.Stderr, "nonet: import edges to networking packages that are not on the allow-list (research R3):")
		for _, b := range slices.Compact(bad) {
			fmt.Fprintln(os.Stderr, "  "+b)
		}
		os.Exit(1)
	}
	fmt.Println("nonet: no new networking import edges on", strings.Join(targets, ", "))
}
