package cryptobox

import (
	"bytes"
	"encoding/binary"

	"github.com/herryg91/sandi/internal/pkg/apperror"
)

const (
	HeaderSize  = 80
	MaxFileSize = 64 << 20
	// MaxPayload is the longest plaintext whose file still fits MaxFileSize.
	MaxPayload  = MaxFileSize - HeaderSize - tagSize
	saltSize    = 32
	tagSize     = 16
	minPayload  = 1024
	kdfArgon2id = 1
	xchacha     = 1
)

// The vault format versions: 1 holds logins, 2 typed records, 3 items with credentials and folders (spec 004 vault-format.md).
const (
	VersionLogin uint16 = 1
	VersionTyped uint16 = 2
	VersionItems uint16 = 3
)

var magic = []byte("SANDI\x00\x00\x00")

// Params are the Argon2id settings stored in the header.
type Params struct {
	MemoryKiB   uint32
	Iterations  uint32
	Parallelism uint8
}

// DefaultParams is what every save writes: the constitution's floor (research R4).
var DefaultParams = Params{MemoryKiB: 65536, Iterations: 3, Parallelism: 4}

// Header is the 80-byte plaintext header of a vault file (contracts/vault-format.md).
type Header struct {
	Version uint16
	Params  Params
	Salt    [saltSize]byte
	Nonce   [24]byte
}

// ReadHeader applies every reader rule to file without running the KDF.
func ReadHeader(file []byte) (Header, error) {
	if len(file) < len(magic) || !bytes.Equal(file[:len(magic)], magic) {
		return Header{}, apperror.New(apperror.VaultNotSandi, "")
	}
	damaged := apperror.New(apperror.VaultWrongPasswordOrDamaged, "")
	if len(file) < 10 {
		return Header{}, damaged
	}
	h := Header{Version: binary.BigEndian.Uint16(file[8:])}
	if h.Version > VersionItems {
		return Header{}, apperror.New(apperror.VaultNewerVersion, "")
	}
	if h.Version == 0 || len(file) < HeaderSize+tagSize+minPayload || len(file) > MaxFileSize {
		return Header{}, damaged
	}
	h.Params = Params{
		MemoryKiB:   binary.BigEndian.Uint32(file[13:]),
		Iterations:  binary.BigEndian.Uint32(file[17:]),
		Parallelism: file[21],
	}
	switch {
	case binary.BigEndian.Uint16(file[10:]) != HeaderSize,
		file[12] != kdfArgon2id,
		h.Params.MemoryKiB < 65536 || h.Params.MemoryKiB > 1048576,
		h.Params.Iterations < 3 || h.Params.Iterations > 32,
		h.Params.Parallelism < 1 || h.Params.Parallelism > 4,
		file[22] != saltSize,
		file[55] != xchacha:
		return Header{}, damaged
	}
	copy(h.Salt[:], file[23:55])
	copy(h.Nonce[:], file[56:80])
	return h, nil
}
