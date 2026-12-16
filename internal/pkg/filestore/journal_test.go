package filestore

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// fakeFolder is a document provider in memory. Like Android's, it never overwrites a name. After
// crashAt mutating calls it "crashes": that call is cut short (a create or rewrite leaves half its
// bytes, a rename or delete does nothing) and every later call fails.
type fakeFolder struct {
	files    map[string][]byte
	noRename bool
	ops      int
	crashAt  int
}

var errCrash = errors.New("crash")

func newFake(files map[string]string) *fakeFolder {
	f := &fakeFolder{files: map[string][]byte{}}
	for n, d := range files {
		f.files[n] = []byte(d)
	}
	return f
}

func (f *fakeFolder) step() bool {
	f.ops++
	return f.crashAt > 0 && f.ops >= f.crashAt
}

func (f *fakeFolder) free(name string) string {
	if _, ok := f.files[name]; !ok {
		return name
	}
	ext := name[strings.LastIndex(name, "."):]
	for i := 1; ; i++ {
		n := fmt.Sprintf("%s (%d)%s", strings.TrimSuffix(name, ext), i, ext)
		if _, ok := f.files[n]; !ok {
			return n
		}
	}
}

func (f *fakeFolder) doc(name string) Doc { return Doc{Loc: name, Name: name, CanRename: !f.noRename} }

func (f *fakeFolder) List() ([]Doc, error) {
	if f.crashAt > 0 && f.ops >= f.crashAt {
		return nil, errCrash
	}
	var out []Doc
	for n := range f.files {
		out = append(out, f.doc(n))
	}
	return out, nil
}

func (f *fakeFolder) Create(name string, data []byte) (Doc, error) {
	n := f.free(name)
	if f.step() {
		f.files[n] = append([]byte(nil), data[:len(data)/2]...)
		return Doc{}, errCrash
	}
	f.files[n] = append([]byte(nil), data...)
	return f.doc(n), nil
}

func (f *fakeFolder) Rename(d Doc, name string) (Doc, error) {
	if f.step() {
		return Doc{}, errCrash
	}
	if f.noRename {
		return Doc{}, errors.New("rename not supported")
	}
	n := f.free(name)
	f.files[n] = f.files[d.Loc]
	delete(f.files, d.Loc)
	return f.doc(n), nil
}

func (f *fakeFolder) Delete(d Doc) error {
	if f.step() {
		return errCrash
	}
	delete(f.files, d.Loc)
	return nil
}

func (f *fakeFolder) Read(d Doc) ([]byte, error) {
	if f.crashAt > 0 && f.ops >= f.crashAt {
		return nil, errCrash
	}
	b, ok := f.files[d.Loc]
	if !ok {
		return nil, errors.New("not found")
	}
	return append([]byte(nil), b...), nil
}

func (f *fakeFolder) Rewrite(d Doc, data []byte) error {
	if f.step() {
		f.files[d.Loc] = append([]byte(nil), data[:len(data)/2]...)
		return errCrash
	}
	f.files[d.Loc] = append([]byte(nil), data...)
	return nil
}

// whole: every test version is "vN", so a cut-short write is one byte.
func whole(b []byte) bool { return len(b) == 2 }

func names(f *fakeFolder) string {
	var n []string
	for k, v := range f.files {
		n = append(n, k+"="+string(v))
	}
	return strings.Join(n, " ")
}

func TestJournal_Saves(t *testing.T) {
	f := newFake(nil)
	if err := Journal(f, "x.sandi", []byte("v1"), nil); err != nil {
		t.Fatal(err)
	}
	for _, v := range []string{"v2", "v3"} {
		if err := Journal(f, "x.sandi", []byte(v), nil); err != nil {
			t.Fatal(err)
		}
	}
	if got := names(f); len(f.files) != 2 || string(f.files["x.sandi"]) != "v3" || string(f.files["x.sandi.bak"]) != "v2" {
		t.Fatalf("after three saves: %s", got)
	}
}

// A crash after any step leaves a vault that opens with the old or the new version, and the next
// save works and leaves no stray file (research R8, SC-006).
func TestJournal_CrashAfterEachStep(t *testing.T) {
	for _, noRename := range []bool{false, true} {
		for at := 1; at <= 6; at++ {
			t.Run(fmt.Sprintf("noRename=%v/crash at op %d", noRename, at), func(t *testing.T) {
				f := newFake(map[string]string{"x.sandi": "v1", "x.sandi.bak": "v0"})
				f.noRename = noRename
				f.crashAt = at
				err := Journal(f, "x.sandi", []byte("v2"), []byte("v1"))
				f.crashAt = 0
				got, rerr := Recover(f, "x.sandi", whole)
				switch {
				case rerr == nil && whole(got):
					if err == nil && string(got) != "v2" {
						t.Fatalf("save reported success, vault holds %q", got)
					}
				case noRename && string(f.files["x.sandi.bak"]) == "v1":
					// The in-place rewrite was cut short; the full .bak written before it restores the vault.
					f.files["x.sandi"] = f.files["x.sandi.bak"]
				default:
					t.Fatalf("vault lost: read %q, %v; files %s", got, rerr, names(f))
				}
				if err := Journal(f, "x.sandi", []byte("v3"), []byte(f.files["x.sandi"])); err != nil {
					t.Fatalf("next save: %v; files %s", err, names(f))
				}
				if string(f.files["x.sandi"]) != "v3" || !whole(f.files["x.sandi.bak"]) || len(f.files) != 2 {
					t.Fatalf("after the next save: %s", names(f))
				}
			})
		}
	}
}

func TestJournal_FirstSaveCrash(t *testing.T) {
	for at := 1; at <= 2; at++ {
		f := newFake(nil)
		f.crashAt = at
		_ = Journal(f, "x.sandi", []byte("v1"), nil)
		f.crashAt = 0
		got, err := Recover(f, "x.sandi", whole)
		if err == nil && string(got) != "v1" {
			t.Fatalf("crash at %d: read %q", at, got)
		}
		if err := Journal(f, "x.sandi", []byte("v2"), nil); err != nil || string(f.files["x.sandi"]) != "v2" {
			t.Fatalf("crash at %d: next save %v; files %s", at, err, names(f))
		}
	}
}

// A provider that hands out another name is a failed save, not a silent second file.
func TestJournal_NameTaken(t *testing.T) {
	f := newFake(map[string]string{"x.sandi": "v1"})
	f.files["x.sandi.tmp"] = []byte("v9")
	if err := Journal(f, "x.sandi", []byte("v2"), nil); err != nil {
		t.Fatalf("leftover .tmp: %v", err)
	}
	if string(f.files["x.sandi"]) != "v2" || len(f.files) != 2 {
		t.Fatalf("files %s", names(f))
	}
}

func TestRecover_IgnoresBrokenTmp(t *testing.T) {
	f := newFake(map[string]string{"x.sandi.bak": "v1", "x.sandi.tmp": "v"})
	if _, err := Recover(f, "x.sandi", whole); err == nil {
		t.Fatal("a cut-short .tmp became the vault")
	}
}

// renamer is a fake whose renames land on another name, as a provider does when the name is taken
// by a file the listing did not show.
type renamer struct{ *fakeFolder }

func (r renamer) Rename(d Doc, name string) (Doc, error) {
	r.files[name+" (1)"] = r.files[d.Loc]
	delete(r.files, d.Loc)
	return r.doc(name + " (1)"), nil
}

func TestJournal_WrongNameFails(t *testing.T) {
	f := renamer{newFake(map[string]string{"x.sandi": "v1"})}
	if err := Journal(f, "x.sandi", []byte("v2"), nil); err == nil {
		t.Fatalf("a rename to another name passed as a save; files %s", names(f.fakeFolder))
	}
	g := renamer{newFake(map[string]string{"x.sandi.tmp": "v2"})}
	if _, err := Recover(g, "x.sandi", whole); err == nil {
		t.Fatal("a recovery rename to another name passed")
	}
}
