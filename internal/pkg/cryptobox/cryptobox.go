// Package cryptobox encrypts and decrypts a whole vault file: Argon2id + XChaCha20-Poly1305, header as AAD (research R4).
package cryptobox

import (
	"crypto/rand"
	"encoding/binary"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/chacha20poly1305"

	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/memseal"
)

// Seal writes a vault file of the given version, with a fresh salt and nonce and a fresh KDF run (research R5).
func Seal(payload, master []byte, version uint16) ([]byte, error) {
	if version < VersionLogin || version > VersionTyped {
		return nil, apperror.New(apperror.VaultNewerVersion, "")
	}
	if len(payload) > MaxPayload {
		return nil, apperror.New(apperror.VaultCapacityExceeded, "")
	}
	var header [HeaderSize]byte
	copy(header[:], magic)
	binary.BigEndian.PutUint16(header[8:], version)
	binary.BigEndian.PutUint16(header[10:], HeaderSize)
	header[12] = kdfArgon2id
	binary.BigEndian.PutUint32(header[13:], DefaultParams.MemoryKiB)
	binary.BigEndian.PutUint32(header[17:], DefaultParams.Iterations)
	header[21] = DefaultParams.Parallelism
	header[22] = saltSize
	header[55] = xchacha
	if _, err := rand.Read(header[23:55]); err != nil {
		return nil, err
	}
	if _, err := rand.Read(header[56:80]); err != nil {
		return nil, err
	}
	key := argon2.IDKey(master, header[23:55], DefaultParams.Iterations, DefaultParams.MemoryKiB, DefaultParams.Parallelism, chacha20poly1305.KeySize)
	defer clear(key)
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return nil, err
	}
	defer memseal.WipeAEAD(aead, key)
	file := make([]byte, HeaderSize, HeaderSize+len(payload)+tagSize)
	copy(file, header[:])
	return aead.Seal(file, header[56:80], payload, header[:]), nil
}

// Open checks the header, derives the key and decrypts the payload into dst's storage when it is large enough.
func Open(file, master, dst []byte) ([]byte, error) {
	h, err := ReadHeader(file)
	if err != nil {
		return nil, err
	}
	key := argon2.IDKey(master, h.Salt[:], h.Params.Iterations, h.Params.MemoryKiB, h.Params.Parallelism, chacha20poly1305.KeySize)
	defer clear(key)
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return nil, err
	}
	defer memseal.WipeAEAD(aead, key)
	payload, err := aead.Open(dst[:0], h.Nonce[:], file[HeaderSize:], file[:HeaderSize])
	if err != nil {
		return nil, apperror.New(apperror.VaultWrongPasswordOrDamaged, "")
	}
	return payload, nil
}
