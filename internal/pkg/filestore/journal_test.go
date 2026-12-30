package filestore

import (
	"errors"
	"fmt"
	"maps"
	"strings"
	"testing"

	"github.com/herryg91/sandi/internal/pkg/apperror"
)

// fakeFolder is a document provider in memory. Like Android's, it never overwrites a name. After
// crashAt mutating calls it "crashes": that call is cut short (a create leaves half its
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

func (f *fakeFolder) Read(d Doc, limit int) ([]byte, error) {
	if f.crashAt > 0 && f.ops >= f.crashAt {
		return nil, errCrash
	}
	b, ok := f.files[d.Loc]
	if !ok {
		return nil, errors.New("not found")
	}
	return append([]byte(nil), b[:min(len(b), limit+1)]...), nil
}

const limit = 1 << 10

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
	if err := Journal(f, "x.sandi", []byte("v1")); err != nil {
		t.Fatal(err)
	}
	for _, v := range []string{"v2", "v3"} {
		if err := Journal(f, "x.sandi", []byte(v)); err != nil {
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
	for at := 1; at <= 6; at++ {
		t.Run(fmt.Sprintf("crash at op %d", at), func(t *testing.T) {
			f := newFake(map[string]string{"x.sandi": "v1", "x.sandi.bak": "v0"})
			f.crashAt = at
			err := Journal(f, "x.sandi", []byte("v2"))
			f.crashAt = 0
			got, rerr := Recover(f, "x.sandi", limit, whole)
			if rerr != nil || !whole(got) {
				t.Fatalf("vault lost: read %q, %v; files %s", got, rerr, names(f))
			}
			if err == nil && string(got) != "v2" {
				t.Fatalf("save reported success, vault holds %q", got)
			}
			if err := Journal(f, "x.sandi", []byte("v3")); err != nil {
				t.Fatalf("next save: %v; files %s", err, names(f))
			}
			if string(f.files["x.sandi"]) != "v3" || !whole(f.files["x.sandi.bak"]) || len(f.files) != 2 {
				t.Fatalf("after the next save: %s", names(f))
			}
		})
	}
}

// A folder that cannot rename is refused before anything in it changes: no save writes in place (spec 003 vault-format.md).
func TestJournal_NoRenameChangesNothing(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"with a backup":   {"x.sandi": "v1", "x.sandi.bak": "v0"},
		"with a leftover": {"x.sandi": "v1", "x.sandi.tmp": "v9"},
		"new file":        {"other.sandi": "v1"},
	} {
		f := newFake(files)
		f.noRename = true
		before := maps.Clone(f.files)
		if err := Journal(f, "x.sandi", []byte("v2")); !apperror.Is(err, apperror.VaultUnsafeStorage) {
			t.Errorf("%s: %v", name, err)
		}
		if !maps.EqualFunc(before, f.files, func(a, b []byte) bool { return string(a) == string(b) }) {
			t.Errorf("%s: files changed to %s", name, names(f))
		}
	}
}

// Recovery reads one byte past the limit and no more, so an oversized file is seen as oversized.
func TestRecover_BoundsTheRead(t *testing.T) {
	f := newFake(map[string]string{"x.sandi": strings.Repeat("v", limit+500)})
	if got, err := Recover(f, "x.sandi", limit, whole); err != nil || len(got) != limit+1 {
		t.Errorf("read %d bytes, %v", len(got), err)
	}
}

func TestJournal_FirstSaveCrash(t *testing.T) {
	for at := 1; at <= 2; at++ {
		f := newFake(nil)
		f.crashAt = at
		_ = Journal(f, "x.sandi", []byte("v1"))
		f.crashAt = 0
		got, err := Recover(f, "x.sandi", limit, whole)
		if err == nil && string(got) != "v1" {
			t.Fatalf("crash at %d: read %q", at, got)
		}
		if err := Journal(f, "x.sandi", []byte("v2")); err != nil || string(f.files["x.sandi"]) != "v2" {
			t.Fatalf("crash at %d: next save %v; files %s", at, err, names(f))
		}
	}
}

// A provider that hands out another name is a failed save, not a silent second file.
func TestJournal_NameTaken(t *testing.T) {
	f := newFake(map[string]string{"x.sandi": "v1"})
	f.files["x.sandi.tmp"] = []byte("v9")
	if err := Journal(f, "x.sandi", []byte("v2")); err != nil {
		t.Fatalf("leftover .tmp: %v", err)
	}
	if string(f.files["x.sandi"]) != "v2" || len(f.files) != 2 {
		t.Fatalf("files %s", names(f))
	}
}

func TestRecover_IgnoresBrokenTmp(t *testing.T) {
	f := newFake(map[string]string{"x.sandi.bak": "v1", "x.sandi.tmp": "v"})
	if _, err := Recover(f, "x.sandi", limit, whole); err == nil {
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
	if err := Journal(f, "x.sandi", []byte("v2")); err == nil {
		t.Fatalf("a rename to another name passed as a save; files %s", names(f.fakeFolder))
	}
	g := renamer{newFake(map[string]string{"x.sandi.tmp": "v2"})}
	if _, err := Recover(g, "x.sandi", limit, whole); err == nil {
		t.Fatal("a recovery rename to another name passed")
	}
}

// onceRenamer gives the wrong name to its nth rename only, as when another app takes the name in between.
type onceRenamer struct {
	*fakeFolder
	calls, wrongAt int
}

func (r *onceRenamer) Rename(d Doc, name string) (Doc, error) {
	r.calls++
	if r.calls == r.wrongAt {
		name += " (1)"
	}
	return r.fakeFolder.Rename(d, name)
}

// A name taken during the save fails it, and the old vault is back under its own name.
func TestJournal_RenamedByProviderRestoresOldVault(t *testing.T) {
	for wrongAt := 1; wrongAt <= 2; wrongAt++ {
		f := &onceRenamer{fakeFolder: newFake(map[string]string{"x.sandi": "v1", "x.sandi.bak": "v0"}), wrongAt: wrongAt}
		if err := Journal(f, "x.sandi", []byte("v2")); err == nil {
			t.Fatalf("rename %d: the save passed", wrongAt)
		}
		if got, err := Recover(f, "x.sandi", limit, whole); err != nil || string(got) != "v1" {
			t.Errorf("rename %d: read %q, %v; files %s", wrongAt, got, err, names(f.fakeFolder))
		}
	}
}
