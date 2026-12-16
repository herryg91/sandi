package cryptobox_test

import (
	"bytes"
	"encoding/hex"
	"strings"
	"testing"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/chacha20poly1305"
)

// Argon2id v1.3 vectors from the reference implementation, phc-winner-argon2 src/test.c (32-byte output,
// no secret and no associated data, which x/crypto/argon2 does not take).
func TestKAT_Argon2id(t *testing.T) {
	cases := []struct {
		t, mExp   uint32
		p         uint8
		pwd, salt string
		want      string
	}{
		{2, 16, 1, "password", "somesalt", "09316115d5cf24ed5a15a31a3ba326e5cf32edc24702987c02b6566f61913cf7"},
		{2, 18, 1, "password", "somesalt", "78fe1ec91fb3aa5657d72e710854e4c3d9b9198c742f9616c2f085bed95b2e8c"},
		{2, 8, 1, "password", "somesalt", "9dfeb910e80bad0311fee20f9c0e2b12c17987b4cac90c2ef54d5b3021c68bfe"},
		{2, 8, 2, "password", "somesalt", "6d093c501fd5999645e0ea3bf620d7b8be7fd2db59c20d9fff9539da2bf57037"},
		{1, 16, 1, "password", "somesalt", "f6a5adc1ba723dddef9b5ac1d464e180fcd9dffc9d1cbf76cca2fed795d9ca98"},
		{4, 16, 1, "password", "somesalt", "9025d48e68ef7395cca9079da4c4ec3affb3c8911fe4f86d1a2520856f63172c"},
		{2, 16, 1, "differentpassword", "somesalt", "0b84d652cf6b0c4beaef0dfe278ba6a80df6696281d7e0d2891b817d8c458fde"},
		{2, 16, 1, "password", "diffsalt", "bdf32b05ccc42eb15d58fd19b1f856b113da1e9a5874fdcc544308565aa8141c"},
	}
	for _, c := range cases {
		got := argon2.IDKey([]byte(c.pwd), []byte(c.salt), c.t, 1<<c.mExp, c.p, 32)
		if hex.EncodeToString(got) != c.want {
			t.Errorf("t=%d m=2^%d p=%d %s/%s: got %x", c.t, c.mExp, c.p, c.pwd, c.salt, got)
		}
	}
}

// XChaCha20-Poly1305 vector A.3.1 of draft-irtf-cfrg-xchacha-03.
func TestKAT_XChaCha20Poly1305(t *testing.T) {
	unhex := func(s string) []byte {
		b, err := hex.DecodeString(strings.Join(strings.Fields(s), ""))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	plain := unhex(`4c616469657320616e642047656e746c656d656e206f662074686520636c6173
		73206f66202739393a204966204920636f756c64206f6666657220796f75206f
		6e6c79206f6e652074697020666f7220746865206675747572652c2073756e73
		637265656e20776f756c642062652069742e`)
	aad := unhex("50515253c0c1c2c3c4c5c6c7")
	key := unhex("808182838485868788898a8b8c8d8e8f909192939495969798999a9b9c9d9e9f")
	nonce := unhex("404142434445464748494a4b4c4d4e4f5051525354555657")
	want := unhex(`bd6d179d3e83d43b9576579493c0e939572a1700252bfaccbed2902c21396cbb
		731c7f1b0b4aa6440bf3a82f4eda7e39ae64c6708c54c216cb96b72e1213b452
		2f8c9ba40db5d945b11b69b982c1bb9e3f3fac2bc369488f76b2383565d3fff9
		21f9664c97637da9768812f615c68b13b52e
		c0875924c1c7987947deafd8780acf49`)
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		t.Fatal(err)
	}
	if got := aead.Seal(nil, nonce, plain, aad); !bytes.Equal(got, want) {
		t.Errorf("seal: got %x", got)
	}
	if got, err := aead.Open(nil, nonce, want, aad); err != nil || !bytes.Equal(got, plain) {
		t.Errorf("open: %v", err)
	}
}
