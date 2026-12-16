package cryptobox_test

import (
	"bytes"
	"testing"

	"github.com/herryg91/onepass/internal/pkg/cryptobox"
)

// T05: 1,000 saves of the same content give 1,000 different salts, nonces and ciphertexts.
func TestLeak_FreshSaltNoncePerSave(t *testing.T) {
	if testing.Short() {
		t.Skip("1,000 KDF runs; run with make test-threats")
	}
	seen := map[string]bool{}
	payload := make([]byte, 1024)
	for range 1000 {
		f, err := cryptobox.Seal(payload, []byte(testMaster))
		if err != nil {
			t.Fatal(err)
		}
		for _, part := range [][]byte{f[23:55], f[56:80], f[80:]} {
			k := string(part)
			if seen[k] {
				t.Fatal("a salt, nonce or ciphertext repeated")
			}
			seen[k] = true
		}
	}
}

func TestOpenIntoDst(t *testing.T) {
	payload := bytes.Repeat([]byte{7}, 2048)
	f, err := cryptobox.Seal(payload, []byte(testMaster))
	if err != nil {
		t.Fatal(err)
	}
	dst := make([]byte, 0, 4096)
	got, err := cryptobox.Open(f, []byte(testMaster), dst)
	if err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("open: %v", err)
	}
	if &got[0] != &dst[:1][0] {
		t.Error("Open did not decrypt into dst")
	}
}
