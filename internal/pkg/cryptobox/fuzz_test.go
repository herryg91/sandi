package cryptobox_test

import (
	"testing"

	"github.com/herryg91/sandi/internal/pkg/cryptobox"
)

// T18: random bytes into the header decoder never panic.
func FuzzDecodeHeader(f *testing.F) {
	f.Add([]byte("SANDI\x00\x00\x00"))
	f.Add(make([]byte, 1120))
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = cryptobox.ReadHeader(data)
	})
}
