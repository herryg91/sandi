package cryptobox_test

import (
	"testing"

	"github.com/herryg91/sandi/internal/pkg/cryptobox"
)

// T18: random bytes into the header decoder never panic.
func FuzzDecodeHeader(f *testing.F) {
	f.Add([]byte("SANDI\x00\x00\x00"))
	f.Add(make([]byte, 1120))
	for _, version := range []byte{0, 1, 2, 3} {
		file := make([]byte, 1120)
		copy(file, "SANDI\x00\x00\x00\x00")
		file[9] = version
		f.Add(file)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		h, err := cryptobox.ReadHeader(data)
		if err == nil && (h.Version < cryptobox.VersionLogin || h.Version > cryptobox.VersionTyped) {
			t.Fatalf("accepted version %d", h.Version)
		}
	})
}
