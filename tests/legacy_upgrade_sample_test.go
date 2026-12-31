package tests

import (
	"crypto/rand"
	"encoding/binary"
	"testing"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/chacha20poly1305"
)

// legacyURLSample writes a version 2 vault with "Demo music" and a login for each of more, using test data only.
// Their website fields hold free text.
func legacyURLSample(t *testing.T, more ...string) []byte {
	t.Helper()
	titles := append([]string{"Demo music"}, more...)
	p := []byte{0, 2, 0, 0, 1, 44, 0, 30, 0, 20, 15, 0, 0, 0, byte(len(titles))}
	for i, title := range titles {
		p = append(p, byte(i+1))
		p = append(p, make([]byte, 31)...)
		p = append(p, 1)
		p = append(binary.BigEndian.AppendUint16(p, uint16(len(title))), title...) // #nosec G115 -- these literal titles fit
		for _, field := range []string{"", "Music app", "sample", "example-password"} {
			p = append(binary.BigEndian.AppendUint32(p, uint32(len(field))), field...) // #nosec G115 -- these literal fields fit
		}
	}
	p = append(p, make([]byte, 1024-len(p))...)
	defer clear(p)
	header := make([]byte, 80)
	copy(header, "SANDI\x00\x00\x00")
	binary.BigEndian.PutUint16(header[8:], 2)
	binary.BigEndian.PutUint16(header[10:], 80)
	header[12] = 1
	binary.BigEndian.PutUint32(header[13:], 65536)
	binary.BigEndian.PutUint32(header[17:], 3)
	header[21], header[22], header[55] = 4, 32, 1
	if _, err := rand.Read(header[23:55]); err != nil {
		t.Fatal(err)
	}
	if _, err := rand.Read(header[56:80]); err != nil {
		t.Fatal(err)
	}
	key := argon2.IDKey([]byte(master), header[23:55], 3, 65536, 4, chacha20poly1305.KeySize)
	defer clear(key)
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		t.Fatal(err)
	}
	return aead.Seal(append([]byte(nil), header...), header[56:], p, header)
}
