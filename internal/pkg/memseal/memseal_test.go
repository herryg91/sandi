package memseal

import (
	"bytes"
	"testing"

	"golang.org/x/crypto/chacha20poly1305"
)

var owner = []byte("entry-0001/password")

func TestSealOpenRoundTrip(t *testing.T) {
	b, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer b.Destroy()
	plain := []byte("test-only-not-a-real-password")
	sealed, err := b.Seal(plain, owner)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(sealed, plain) || len(sealed) != nonceSize+len(plain)+tagSize {
		t.Fatalf("sealed value is not opaque or has the wrong size: %d", len(sealed))
	}
	got, err := b.Open(sealed, owner)
	if err != nil || !bytes.Equal(got, plain) {
		t.Fatalf("Open: %q %v", got, err)
	}
	err = b.Use(sealed, owner, func(p []byte) error {
		if !bytes.Equal(p, plain) {
			t.Errorf("Use: %q", p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sealed[len(sealed)-1] ^= 1
	if _, err := b.Open(sealed, owner); err == nil {
		t.Error("a tampered blob opened")
	}
}

// T74: a value sealed for one owner does not open for another.
func TestMemseal_BoundToOwner(t *testing.T) {
	b, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer b.Destroy()
	sealed, err := b.Seal([]byte("fake-secret"), []byte("entry-A/password"))
	if err != nil {
		t.Fatal(err)
	}
	for _, other := range []string{"entry-B/password", "entry-A/notes", ""} {
		got, err := b.Open(sealed, []byte(other))
		if err == nil || got != nil {
			t.Errorf("opened under owner %q: %q", other, got)
		}
		if err := b.Use(sealed, []byte(other), func([]byte) error { t.Error("Use ran for the wrong owner"); return nil }); err == nil {
			t.Errorf("Use under owner %q did not fail", other)
		}
	}
}

// T75: after Destroy an old blob opens neither in this box nor in a new one, and the key page is zero.
func TestMemseal_DestroyZeroes(t *testing.T) {
	b, err := New()
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := b.Seal([]byte("fake-secret"), owner)
	if err != nil {
		t.Fatal(err)
	}
	page := b.page
	b.Destroy()
	if !bytes.Equal(page, make([]byte, len(page))) {
		t.Error("the key page is not zero after Destroy")
	}
	if _, err := b.Open(sealed, owner); err == nil {
		t.Error("opened after Destroy")
	}
	b2, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer b2.Destroy()
	if _, err := b2.Open(sealed, owner); err == nil {
		t.Error("a new box opened a blob from the old one")
	}
}

func TestWipeAEADKeyCopy(t *testing.T) {
	key := bytes.Repeat([]byte{0xA5}, 32)
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		t.Fatal(err)
	}
	if !WipeAEAD(aead, key) {
		t.Fatal("WipeAEAD did not find the key copy: the x/crypto layout changed")
	}
}
