// Package memseal keeps secrets sealed in memory under a random session key held in locked pages (research R6, R21).
package memseal

import (
	"crypto/cipher"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"sync"
	"unsafe"

	"golang.org/x/crypto/chacha20poly1305"
)

const (
	keySize   = chacha20poly1305.KeySize
	nonceSize = chacha20poly1305.NonceSizeX
	tagSize   = chacha20poly1305.Overhead
	// Overhead is how much longer a sealed value is than its plaintext.
	Overhead = nonceSize + tagSize
)

var (
	ErrOpen      = errors.New("memseal: the value does not open")
	ErrDestroyed = errors.New("memseal: the box was destroyed")
)

// Zeroed key pages, kept mapped and locked for the next Box rather than unmapped.
var pool struct {
	sync.Mutex
	pages [][]byte
}

// Box holds one session key. A sealed value is nonce(24) ‖ ciphertext ‖ tag(16), bound to its owner.
type Box struct {
	mu   sync.RWMutex
	page []byte
}

// New draws a random session key into a locked page.
func New() (*Box, error) {
	var page []byte
	pool.Lock()
	if n := len(pool.pages); n > 0 {
		page = pool.pages[n-1]
		pool.pages = pool.pages[:n-1]
	}
	pool.Unlock()
	if page == nil {
		p, err := alloc(keySize)
		if err != nil {
			return nil, err
		}
		page = p
	}
	if _, err := rand.Read(page[:keySize]); err != nil {
		clear(page)
		pool.Lock()
		pool.pages = append(pool.pages, page)
		pool.Unlock()
		return nil, err
	}
	return &Box{page: page}, nil
}

// Seal encrypts plain for owner. The result is not secret and may live anywhere.
func (b *Box) Seal(plain, owner []byte) ([]byte, error) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if b.page == nil {
		return nil, ErrDestroyed
	}
	key := b.page[:keySize]
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return nil, err
	}
	defer WipeAEAD(aead, key)
	out := make([]byte, nonceSize, nonceSize+len(plain)+tagSize)
	if _, err := rand.Read(out); err != nil {
		return nil, err
	}
	return aead.Seal(out, out[:nonceSize], plain, owner), nil
}

// Open returns the plaintext in a new heap slice that the caller zeroes; prefer Use when the value stays inside.
func (b *Box) Open(sealed, owner []byte) ([]byte, error) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if b.page == nil {
		return nil, ErrDestroyed
	}
	if len(sealed) < nonceSize+tagSize {
		return nil, ErrOpen
	}
	key := b.page[:keySize]
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return nil, err
	}
	defer WipeAEAD(aead, key)
	plain, err := aead.Open(nil, sealed[:nonceSize], sealed[nonceSize:], owner)
	if err != nil {
		return nil, ErrOpen
	}
	return plain, nil
}

// Use opens sealed into a WithLocked buffer and runs fn; fn must not keep plain.
func (b *Box) Use(sealed, owner []byte, fn func(plain []byte) error) error {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if b.page == nil {
		return ErrDestroyed
	}
	if len(sealed) < nonceSize+tagSize {
		return ErrOpen
	}
	key := b.page[:keySize]
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return err
	}
	defer WipeAEAD(aead, key)
	return WithLocked(len(sealed)-nonceSize-tagSize, func(buf []byte) error {
		plain, err := aead.Open(buf[:0], sealed[:nonceSize], sealed[nonceSize:], owner)
		if err != nil {
			return ErrOpen
		}
		return fn(plain)
	})
}

// Destroy zeroes the session key; nothing sealed by this box opens again.
func (b *Box) Destroy() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.page == nil {
		return
	}
	clear(b.page)
	pool.Lock()
	pool.pages = append(pool.pages, b.page)
	pool.Unlock()
	b.page = nil
}

// WithLocked gives fn an n-byte buffer in locked pages when the OS allows it, else on the heap; it is
// zeroed after. Android lets an app lock 64 KB in all, less than one secret file.
func WithLocked(n int, fn func(buf []byte) error) error {
	buf, err := alloc(n)
	if err != nil {
		buf = make([]byte, n)
		defer clear(buf)
		return fn(buf)
	}
	defer release(buf)
	return fn(buf[:n])
}

// WipeAEAD ends the use of an x/crypto AEAD: it zeroes the key copy that it keeps on the heap and the last of
// the plaintext in the vector registers. It reports false if the key copy is not where expected.
//
//nolint:gosec
func WipeAEAD(aead cipher.AEAD, key []byte) bool {
	// The CPU's vector registers keep the last blocks, and the kernel copies registers to a stack at any later
	// signal. Zeroes sealed under a key that means nothing take their place.
	var zeroes [1024 + tagSize]byte
	if other, err := chacha20poly1305.New(zeroes[:keySize]); err == nil {
		other.Seal(zeroes[:0], make([]byte, chacha20poly1305.NonceSize), zeroes[:1024], nil)
	}
	if aead == nil || len(key) == 0 {
		return false
	}
	iface := (*[2]unsafe.Pointer)(unsafe.Pointer(&aead))
	held := unsafe.Slice((*byte)(iface[1]), len(key))
	if subtle.ConstantTimeCompare(held, key) != 1 {
		return false
	}
	clear(held)
	return true
}
