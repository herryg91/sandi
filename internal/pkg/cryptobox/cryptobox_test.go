package cryptobox_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/cryptobox"
)

// T05: 1,000 saves of the same content give 1,000 different salts, nonces and ciphertexts.
func TestLeak_FreshSaltNoncePerSave(t *testing.T) {
	if testing.Short() {
		t.Skip("1,000 KDF runs; run with make test-threats")
	}
	seen := map[string]bool{}
	payload := make([]byte, 1024)
	for range 1000 {
		f, err := cryptobox.Seal(payload, []byte(testMaster), cryptobox.VersionTyped)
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
	f, err := cryptobox.Seal(payload, []byte(testMaster), cryptobox.VersionTyped)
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

// Each supported version round-trips, and its header carries that version (spec 003 vault-format.md).
func TestCryptobox_VersionRoundTrip(t *testing.T) {
	payload := bytes.Repeat([]byte{7}, 1024)
	for _, version := range []uint16{cryptobox.VersionLogin, cryptobox.VersionTyped} {
		f, err := cryptobox.Seal(payload, []byte(testMaster), version)
		if err != nil {
			t.Fatal(err)
		}
		h, err := cryptobox.ReadHeader(f)
		if err != nil || h.Version != version {
			t.Errorf("version %d: header %d, %v", version, h.Version, err)
		}
		if got, err := cryptobox.Open(f, []byte(testMaster), nil); err != nil || !bytes.Equal(got, payload) {
			t.Errorf("version %d does not open: %v", version, err)
		}
	}
}

// The version is authenticated: a valid v1 file relabelled v2, or the reverse, does not open.
func TestTamper_VersionSwapped(t *testing.T) {
	for _, version := range []uint16{cryptobox.VersionLogin, cryptobox.VersionTyped} {
		f, err := cryptobox.Seal(make([]byte, 1024), []byte(testMaster), version)
		if err != nil {
			t.Fatal(err)
		}
		f[9] = byte(3 - version)
		if _, err := cryptobox.Open(f, []byte(testMaster), nil); !apperror.Is(err, apperror.VaultWrongPasswordOrDamaged) {
			t.Errorf("version %d relabelled: %v", version, err)
		}
	}
}

// A v2 file with one bit flipped in the salt, nonce, ciphertext or tag fails closed.
func TestTamper_TypedVersionBits(t *testing.T) {
	f, err := cryptobox.Seal(make([]byte, 1024), []byte(testMaster), cryptobox.VersionTyped)
	if err != nil {
		t.Fatal(err)
	}
	for name, at := range map[string]int{"salt": 23, "nonce": 56, "ciphertext": 80, "tag": len(f) - 1} {
		bad := bytes.Clone(f)
		bad[at] ^= 1
		if got, err := cryptobox.Open(bad, []byte(testMaster), nil); got != nil || !apperror.Is(err, apperror.VaultWrongPasswordOrDamaged) {
			t.Errorf("%s: %d bytes, %v", name, len(got), err)
		}
	}
}

// The writer refuses what no reader accepts, before the key derivation runs.
func TestCryptobox_WriterLimits(t *testing.T) {
	largest := cryptobox.MaxFileSize - cryptobox.HeaderSize - 16
	for name, c := range map[string]struct {
		size    int
		version uint16
		want    apperror.Code
	}{
		"one byte over":   {largest + 1, cryptobox.VersionTyped, apperror.VaultCapacityExceeded},
		"unknown version": {1024, 3, apperror.VaultNewerVersion},
		"version zero":    {1024, 0, apperror.VaultNewerVersion},
	} {
		payload := make([]byte, c.size)
		start := time.Now()
		if f, err := cryptobox.Seal(payload, []byte(testMaster), c.version); f != nil || !apperror.Is(err, c.want) {
			t.Errorf("%s: %d bytes, %v", name, len(f), err)
		}
		if d := time.Since(start); d > 50*time.Millisecond {
			t.Errorf("%s: took %v; the KDF ran", name, d)
		}
	}
}
