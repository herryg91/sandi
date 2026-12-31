package vault_repository

import (
	"bytes"
	"encoding/binary"
	"strconv"
	"strings"
	"testing"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/cryptobox"
	"github.com/herryg91/sandi/internal/pkg/memseal"
)

func newBox(t testing.TB) *memseal.Box {
	t.Helper()
	b, err := memseal.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Destroy)
	return b
}

func encode(t testing.TB, v vault.Vault, box *memseal.Box, version uint16) []byte {
	t.Helper()
	var out []byte
	if err := encodePayload(v, box, version, func(p []byte) error { out = bytes.Clone(p); return nil }); err != nil {
		t.Fatal(err)
	}
	return out
}

// T18: random bytes into all three payload decoders never panic, and what decodes also encodes.
func FuzzDecodePayload(f *testing.F) {
	box := newBox(f)
	v, _ := mixed(f, box)
	f.Add(encodeOld(f, v, box, cryptobox.VersionTyped), cryptobox.VersionTyped)
	f.Add(encodeOld(f, vault.Vault{Settings: vault.DefaultSettings, Items: []vault.Item{sealedItem(f, box, 1, "A", "p", "n")}}, box, cryptobox.VersionLogin), cryptobox.VersionLogin)
	f.Add(sampleV3(), itemsVersion)
	f.Add(make([]byte, 1024), itemsVersion)
	f.Fuzz(func(t *testing.T, data []byte, version uint16) {
		v, err := decodePayload(data, box, version)
		if err != nil {
			return
		}
		var got []byte
		if version == itemsVersion {
			got = encode(t, v, box, version)
		} else {
			got = encodeOld(t, v, box, version)
		}
		if !bytes.Equal(got, data) {
			t.Errorf("version %d: a payload that decodes encodes to other bytes", version)
		}
	})
}

const itemsVersion uint16 = 3

func payloadV3(folders, items [][]byte) []byte {
	p := []byte{0, 3, 0, 0, 1, 44, 0, 30, 0, 20, 15}
	p = binary.BigEndian.AppendUint32(p, uint32(len(items)))
	p = binary.BigEndian.AppendUint16(p, uint16(len(folders)))
	for _, f := range folders {
		p = append(p, f...)
	}
	for _, item := range items {
		p = append(p, item...)
	}
	return append(p, make([]byte, (1024-len(p)%1024)%1024)...)
}

func idV3(n int) [16]byte {
	var id [16]byte
	binary.BigEndian.PutUint64(id[:], uint64(n))
	return id
}

func folderV3(id [16]byte, name string) []byte {
	return append(binary.BigEndian.AppendUint16(id[:], uint16(len(name))), name...)
}

func itemV3(id, folder [16]byte, title, url, notes string, credentials ...[]byte) []byte {
	p := append(id[:], make([]byte, 16)...)
	p = append(p, folder[:]...)
	p = append(binary.BigEndian.AppendUint16(p, uint16(len(title))), title...)
	for _, field := range []string{url, notes} {
		p = append(binary.BigEndian.AppendUint32(p, uint32(len(field))), field...)
	}
	p = append(p, byte(len(credentials)))
	for _, c := range credentials {
		p = append(p, c...)
	}
	return p
}

func credentialV3(id [16]byte, kind byte, name string, fields ...[]byte) []byte {
	p := append(id[:], kind)
	p = append(binary.BigEndian.AppendUint16(p, uint16(len(name))), name...)
	for _, field := range fields {
		p = append(binary.BigEndian.AppendUint32(p, uint32(len(field))), field...)
	}
	return p
}

func sampleV3() []byte {
	folderID := idV3(12)
	return payloadV3([][]byte{folderV3(folderID, "All items"), folderV3(idV3(13), "Personal")}, [][]byte{
		itemV3(idV3(1), folderID, "Sample ✓", "Music app", "note\n",
			credentialV3(idV3(1), 1, "", []byte("sam"), []byte{0, 255}),
			credentialV3(idV3(2), 2, "PIN", []byte("1234")),
			credentialV3(idV3(3), 3, "Key", []byte("sample.bin"), []byte{0, 10, 255})),
	})
}

func TestCodecV3_RoundTrip(t *testing.T) {
	p := sampleV3()
	box := newBox(t)
	v, err := decodePayload(p, box, itemsVersion)
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Items) != 1 || v.Items[0].Title != "Sample ✓" || v.Items[0].URL != "Music app" {
		t.Fatalf("unexpected item metadata: %v", v.Items)
	}
	if result := encode(t, v, box, itemsVersion); !bytes.Equal(result, p) {
		t.Error("re-encoding changed the version 3 payload")
	}
}

func TestCodecV3_RejectedRecords(t *testing.T) {
	id, other := idV3(1), idV3(2)
	login := credentialV3(id, 1, "", nil, nil)
	item := itemV3(id, [16]byte{}, "A", "", "", login)
	for name, p := range map[string][]byte{
		"zero folder ID":       payloadV3([][]byte{folderV3([16]byte{}, "Work")}, nil),
		"equal folder IDs":     payloadV3([][]byte{folderV3(id, "Work"), folderV3(id, "Personal")}, nil),
		"equal folder names":   payloadV3([][]byte{folderV3(id, "Work"), folderV3(other, "work")}, nil),
		"unknown folder":       payloadV3(nil, [][]byte{itemV3(id, other, "A", "", "", login)}),
		"equal item IDs":       payloadV3(nil, [][]byte{item, itemV3(id, [16]byte{}, "B", "", "", credentialV3(other, 1, "", nil, nil))}),
		"equal credential IDs": payloadV3(nil, [][]byte{item, itemV3(other, [16]byte{}, "B", "", "", login)}),
		"zero credentials":     payloadV3(nil, [][]byte{itemV3(id, [16]byte{}, "A", "", "")}),
		"unknown kind":         payloadV3(nil, [][]byte{itemV3(id, [16]byte{}, "A", "", "", credentialV3(id, 4, ""))}),
		"file path":            payloadV3(nil, [][]byte{itemV3(id, [16]byte{}, "A", "", "", credentialV3(id, 3, "", []byte("a/b"), []byte{1}))}),
		"file name with NUL":   payloadV3(nil, [][]byte{itemV3(id, [16]byte{}, "A", "", "", credentialV3(id, 3, "", []byte{0}, []byte{1}))}),
		"empty file name":      payloadV3(nil, [][]byte{itemV3(id, [16]byte{}, "A", "", "", credentialV3(id, 3, "", nil, []byte{1}))}),
		"text is not UTF-8":    payloadV3(nil, [][]byte{itemV3(id, [16]byte{}, "A", "", "", credentialV3(id, 2, "", []byte{255}))}),
	} {
		box := newBox(t)
		if v, err := decodePayload(p, box, itemsVersion); !apperror.Is(err, apperror.VaultWrongPasswordOrDamaged) || len(v.Items) != 0 {
			t.Errorf("%s: decoded %d items, %v", name, len(v.Items), err)
		}
	}
	good := sampleV3()
	for name, p := range map[string][]byte{
		"partial block": good[:len(good)-1],
		"extra block":   append(bytes.Clone(good), make([]byte, 1024)...),
		"nonzero pad":   append(bytes.Clone(good[:len(good)-1]), 1),
		"wrong version": append([]byte{0, 2}, good[2:]...),
	} {
		if _, err := decodePayload(p, newBox(t), itemsVersion); !apperror.Is(err, apperror.VaultWrongPasswordOrDamaged) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestCodecV3_Limits(t *testing.T) {
	id, noFolder := idV3(1), [16]byte{}
	login := credentialV3(id, 1, "", nil, nil)
	itemWith := func(c []byte) []byte { return payloadV3(nil, [][]byte{itemV3(id, noFolder, "A", "", "", c)}) }
	for _, c := range []struct {
		name     string
		min, max int
		payload  func(int) []byte
	}{
		{"folders", 0, 100, func(n int) []byte {
			folders := make([][]byte, n)
			for i := range folders {
				folders[i] = folderV3(idV3(i+1), strconv.Itoa(i))
			}
			return payloadV3(folders, nil)
		}},
		{"items", 0, 10000, func(n int) []byte {
			items := make([][]byte, n)
			for i := range items {
				id := idV3(i)
				items[i] = itemV3(id, noFolder, "A", "", "", credentialV3(id, 1, "", nil, nil))
			}
			return payloadV3(nil, items)
		}},
		{"folder name", 1, 50, func(n int) []byte {
			return payloadV3([][]byte{folderV3(id, strings.Repeat("é", n))}, nil)
		}},
		{"title", 1, 200, func(n int) []byte {
			return payloadV3(nil, [][]byte{itemV3(id, noFolder, strings.Repeat("é", n), "", "", login)})
		}},
		{"URL", 0, 2048, func(n int) []byte {
			return payloadV3(nil, [][]byte{itemV3(id, noFolder, "A", strings.Repeat("é", n), "", login)})
		}},
		{"notes", 0, 10000, func(n int) []byte {
			return payloadV3(nil, [][]byte{itemV3(id, noFolder, "A", "", strings.Repeat("n", n), login)})
		}},
		{"credential count", 1, 20, func(n int) []byte {
			credentials := make([][]byte, n)
			for i := range credentials {
				credentials[i] = credentialV3(idV3(i), 1, "", nil, nil)
			}
			return payloadV3(nil, [][]byte{itemV3(id, noFolder, "A", "", "", credentials...)})
		}},
		{"credential name", 0, 200, func(n int) []byte {
			return itemWith(credentialV3(id, 1, strings.Repeat("é", n), nil, nil))
		}},
		{"username", 0, 200, func(n int) []byte {
			return itemWith(credentialV3(id, 1, "", []byte(strings.Repeat("é", n)), nil))
		}},
		{"password", 0, 1024, func(n int) []byte {
			return itemWith(credentialV3(id, 1, "", nil, make([]byte, n)))
		}},
		{"text", 1, 65536, func(n int) []byte {
			return itemWith(credentialV3(id, 2, "", make([]byte, n)))
		}},
		{"file", 1, 262144, func(n int) []byte {
			return itemWith(credentialV3(id, 3, "", []byte("f"), make([]byte, n)))
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			box := newBox(t)
			sizes := []int{c.min, c.max - 1, c.max, c.max + 1}
			if c.min > 0 {
				sizes = append(sizes, c.min-1)
			}
			for _, n := range sizes {
				p := c.payload(n)
				v, err := decodePayload(p, box, itemsVersion)
				if n < c.min || n > c.max {
					if !apperror.Is(err, apperror.VaultWrongPasswordOrDamaged) {
						t.Errorf("length %d: want damaged, got %v", n, err)
					}
				} else if err != nil {
					t.Errorf("length %d: %v", n, err)
				} else if got := encode(t, v, box, itemsVersion); !bytes.Equal(got, p) {
					t.Errorf("length %d: re-encoding changed the payload", n)
				}
			}
		})
	}
}
