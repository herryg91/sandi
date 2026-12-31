package cryptobox_test

import (
	"bytes"
	"encoding/binary"
	"testing"
	"time"

	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/cryptobox"
)

const testMaster = "test-only-not-a-real-password"
const latestVersion uint16 = 3

var sealedOnce []byte

// sealed returns one vault file made by Seal, shared by the header tests to save KDF runs.
func sealed(t *testing.T) []byte {
	t.Helper()
	if sealedOnce == nil {
		f, err := cryptobox.Seal(make([]byte, 1024), []byte(testMaster), latestVersion)
		if err != nil {
			t.Fatal(err)
		}
		sealedOnce = f
	}
	return bytes.Clone(sealedOnce)
}

func TestHeader_RoundTrip(t *testing.T) {
	f := sealed(t)
	h, err := cryptobox.ReadHeader(f)
	if err != nil {
		t.Fatal(err)
	}
	if h.Version != latestVersion || h.Params != cryptobox.DefaultParams {
		t.Errorf("header: %+v", h)
	}
	payload, err := cryptobox.Open(f, []byte(testMaster), nil)
	if err != nil || !bytes.Equal(payload, make([]byte, 1024)) {
		t.Fatalf("open: %v", err)
	}
	if _, err := cryptobox.Open(f, []byte("wrong-"+testMaster), nil); !apperror.Is(err, apperror.VaultWrongPasswordOrDamaged) {
		t.Errorf("wrong password: %v", err)
	}
}

// T03: the header matches the template except for salt and nonce; nothing there can check a guess.
func TestLeak_HeaderHasNoVerifier(t *testing.T) {
	f := sealed(t)
	template := []byte{'S', 'A', 'N', 'D', 'I', 0, 0, 0, 0, 3, 0, 80, 1, 0, 1, 0, 0, 0, 0, 0, 3, 4, 32}
	if !bytes.Equal(f[:23], template) {
		t.Errorf("header[0:23] = %x, want %x", f[:23], template)
	}
	if f[55] != 1 {
		t.Errorf("cipher id = %d", f[55])
	}
	if len(f) != cryptobox.HeaderSize+1024+16 {
		t.Errorf("file is %d bytes; anything beyond header, ciphertext and tag could be a verifier", len(f))
	}
}

// T07: the writer never writes parameters below the floor.
func TestLeak_ParamsAtLeastFloor(t *testing.T) {
	h, err := cryptobox.ReadHeader(sealed(t))
	if err != nil {
		t.Fatal(err)
	}
	if h.Params.MemoryKiB < 65536 || h.Params.Iterations < 3 || h.Params.Parallelism < 1 {
		t.Errorf("params below the floor: %+v", h.Params)
	}
}

// T13: a header lowered below the floor is damaged, and is refused before the KDF runs.
func TestTamper_DowngradeRejectedFast(t *testing.T) {
	for name, edit := range map[string]func([]byte){
		"memory":      func(f []byte) { binary.BigEndian.PutUint32(f[13:], 1024) },
		"iterations":  func(f []byte) { binary.BigEndian.PutUint32(f[17:], 1) },
		"parallelism": func(f []byte) { f[21] = 0 },
	} {
		f := sealed(t)
		edit(f)
		start := time.Now()
		_, err := cryptobox.Open(f, []byte(testMaster), nil)
		if !apperror.Is(err, apperror.VaultWrongPasswordOrDamaged) {
			t.Errorf("%s: %v", name, err)
		}
		if d := time.Since(start); d > 50*time.Millisecond {
			t.Errorf("%s: took %v; the KDF ran", name, d)
		}
	}
}

// T14: huge parameters are refused in under 50 ms, without a large allocation.
func TestTamper_ParamBombRejectedFast(t *testing.T) {
	f := sealed(t)
	binary.BigEndian.PutUint32(f[13:], 4<<20)
	binary.BigEndian.PutUint32(f[17:], 1<<31)
	start := time.Now()
	allocs := testing.AllocsPerRun(1, func() {
		if _, err := cryptobox.Open(f, []byte(testMaster), nil); !apperror.Is(err, apperror.VaultWrongPasswordOrDamaged) {
			t.Errorf("bomb: %v", err)
		}
	})
	if d := time.Since(start); d > 50*time.Millisecond {
		t.Errorf("took %v", d)
	}
	if allocs > 10 {
		t.Errorf("%v allocations for a refused header", allocs)
	}
}

// T15 (header level): a newer format version is reported as such.
func TestTamper_NewerVersionUntouched(t *testing.T) {
	f := sealed(t)
	for _, v := range []uint16{4, 65535} {
		binary.BigEndian.PutUint16(f[8:], v)
		if _, err := cryptobox.ReadHeader(f); !apperror.Is(err, apperror.VaultNewerVersion) {
			t.Errorf("version %d: %v", v, err)
		}
	}
	binary.BigEndian.PutUint16(f[8:], 0)
	if _, err := cryptobox.ReadHeader(f); !apperror.Is(err, apperror.VaultWrongPasswordOrDamaged) {
		t.Errorf("version 0: %v", err)
	}
}

// The file starts with the Sandi signature, in the bytes docs/vault-format.md gives.
func TestHeader_Signature(t *testing.T) {
	want := []byte{0x53, 0x41, 0x4E, 0x44, 0x49, 0x00, 0x00, 0x00}
	if f := sealed(t); !bytes.Equal(f[:8], want) {
		t.Errorf("signature % X, want % X", f[:8], want)
	}
}

// A file with any other signature is refused before anything else is read, and is left as it was.
func TestHeader_OtherSignatureUntouched(t *testing.T) {
	f := sealed(t)
	copy(f, "NOTAVLT\x00")
	before := bytes.Clone(f)
	if _, err := cryptobox.ReadHeader(f); !apperror.Is(err, apperror.VaultNotSandi) {
		t.Errorf("other signature: %v", err)
	}
	if !bytes.Equal(f, before) {
		t.Error("ReadHeader changed the file")
	}
}

func TestHeader_ReaderRules(t *testing.T) {
	cases := map[string]struct {
		edit func([]byte) []byte
		want apperror.Code
	}{
		"empty":           {func([]byte) []byte { return nil }, apperror.VaultNotSandi},
		"7 bytes":         {func(f []byte) []byte { return f[:7] }, apperror.VaultNotSandi},
		"wrong signature": {func(f []byte) []byte { f[0] = 'X'; return f }, apperror.VaultNotSandi},
		"other signature": {func(f []byte) []byte { copy(f, "NOTAVLT\x00"); return f }, apperror.VaultNotSandi},
		"header only":     {func(f []byte) []byte { return f[:80] }, apperror.VaultWrongPasswordOrDamaged},
		"header length":   {func(f []byte) []byte { f[11] = 81; return f }, apperror.VaultWrongPasswordOrDamaged},
		"kdf id":          {func(f []byte) []byte { f[12] = 2; return f }, apperror.VaultWrongPasswordOrDamaged},
		"memory 1 GiB+1":  {func(f []byte) []byte { binary.BigEndian.PutUint32(f[13:], 1048577); return f }, apperror.VaultWrongPasswordOrDamaged},
		"iterations 33":   {func(f []byte) []byte { binary.BigEndian.PutUint32(f[17:], 33); return f }, apperror.VaultWrongPasswordOrDamaged},
		"parallelism 5":   {func(f []byte) []byte { f[21] = 5; return f }, apperror.VaultWrongPasswordOrDamaged},
		"salt length":     {func(f []byte) []byte { f[22] = 16; return f }, apperror.VaultWrongPasswordOrDamaged},
		"cipher id":       {func(f []byte) []byte { f[55] = 2; return f }, apperror.VaultWrongPasswordOrDamaged},
		"over 64 MiB":     {func(f []byte) []byte { return append(f, make([]byte, 64<<20)...) }, apperror.VaultWrongPasswordOrDamaged},
	}
	for name, c := range cases {
		if _, err := cryptobox.ReadHeader(c.edit(sealed(t))); !apperror.Is(err, c.want) {
			t.Errorf("%s: %v, want %s", name, err, c.want)
		}
	}
}
