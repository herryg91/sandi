package filestore

import (
	"testing"

	"github.com/herryg91/sandi/internal/pkg/apperror"
)

const driveName = "work.sandi"

func TestDriveSaveAndRecovery(t *testing.T) {
	files := newFake(nil)
	f := driveFolder{Folder: files, name: driveName}
	if err := f.save([]byte("v1"), nil); err != nil {
		t.Fatal(err)
	}
	if err := f.save([]byte("v2"), nil); !apperror.Is(err, apperror.VaultExists) {
		t.Fatal(err)
	}
	if err := f.save([]byte("v2"), []byte("v1")); err != nil {
		t.Fatal(err)
	}
	if err := f.save([]byte("v3"), []byte("v2")); err != nil {
		t.Fatal(err)
	}
	if string(files.files[driveName+".bak"]) != "v2" || string(files.files[driveName]) != "v3" || len(files.files) != 2 {
		t.Fatal(names(files))
	}
	for at := 1; at <= 4; at++ {
		files := newFake(map[string]string{driveName: "v1", driveName + ".bak": "v0"})
		files.crashAt = at
		f := driveFolder{Folder: files, name: driveName}
		if err := f.save([]byte("v2"), []byte("v1")); err == nil {
			t.Fatal("reported success during crash")
		}
		files.crashAt = 0
		got, err := Recover(f, driveName, limit, whole)
		if err != nil || (string(got) != "v1" && string(got) != "v2") {
			t.Fatalf("crash %d: %q %v", at, got, err)
		}
	}
}

type ambiguousFolder struct {
	*fakeFolder
	extra Doc
}

func (f ambiguousFolder) List() ([]Doc, error) {
	docs, err := f.fakeFolder.List()
	return append(docs, f.extra), err
}

func TestDriveRefusesAmbiguousAndStaleFiles(t *testing.T) {
	for _, extra := range []Doc{
		{Loc: "other", Name: driveName, CanRename: true},
		{Loc: "other", Name: driveName + ".bak", CanRename: true},
		{Loc: "other", Name: driveName + ".tmp", CanRename: true},
		{Loc: driveName, Name: driveName + ".tmp", CanRename: true},
	} {
		files := newFake(map[string]string{driveName: "v1", driveName + ".bak": "v0"})
		f := driveFolder{Folder: ambiguousFolder{files, extra}, name: driveName}
		if err := f.save([]byte("v2"), []byte("v1")); err == nil || files.ops != 0 {
			t.Fatalf("changed files with %+v: %v", extra, err)
		}
	}
	files := newFake(map[string]string{driveName: "v2"})
	f := driveFolder{Folder: files, name: driveName}
	if err := f.save([]byte("v3"), []byte("v1")); !apperror.Is(err, apperror.VaultChangedOnDisk) || files.ops != 0 {
		t.Fatal(err)
	}
	files.noRename = true
	if err := f.save([]byte("v3"), []byte("v2")); !apperror.Is(err, apperror.VaultUnsafeStorage) || files.ops != 0 {
		t.Fatal(err)
	}
}

type corruptUpload struct{ *fakeFolder }

func (f corruptUpload) Create(name string, data []byte) (Doc, error) {
	return f.fakeFolder.Create(name, data[:1])
}
func TestDriveVerifiesUploadBeforeRotating(t *testing.T) {
	files := newFake(map[string]string{driveName: "v1", driveName + ".bak": "v0"})
	f := driveFolder{Folder: corruptUpload{files}, name: driveName}
	if err := f.save([]byte("v2"), []byte("v1")); err == nil || string(files.files[driveName]) != "v1" || string(files.files[driveName+".bak"]) != "v0" {
		t.Fatal(names(files))
	}
}

// Cloud results can lag behind create and rename. Document IDs are unrelated
// to display names, and a rename may replace the ID.
type delayedProvider struct {
	*fakeFolder
	ids     map[string]string
	waiting bool
}

func (f *delayedProvider) List() ([]Doc, error) {
	docs, err := f.fakeFolder.List()
	for i, d := range docs {
		docs[i].Loc = f.ids[d.Name]
		if f.waiting {
			docs[i].CanRename = false
		}
	}
	f.waiting = false
	return docs, err
}
func (f *delayedProvider) Create(name string, data []byte) (Doc, error) {
	d, err := f.fakeFolder.Create(name, data)
	f.ids[d.Name] = "upload-id"
	f.waiting = true
	return Doc{Loc: f.ids[d.Name]}, err
}
func (f *delayedProvider) Read(d Doc, limit int) ([]byte, error) {
	if f.ids[d.Name] != d.Loc {
		return nil, errCrash
	}
	return f.fakeFolder.Read(f.doc(d.Name), limit)
}
func (f *delayedProvider) Rename(d Doc, name string) (Doc, error) {
	if f.ids[d.Name] != d.Loc {
		return Doc{}, errCrash
	}
	moved, err := f.fakeFolder.Rename(f.doc(d.Name), name)
	delete(f.ids, d.Name)
	f.ids[moved.Name] = "new-" + d.Loc
	f.waiting = true
	return Doc{Loc: f.ids[moved.Name]}, err
}
func TestDriveResolvesNewIDsAfterPublication(t *testing.T) {
	files := &delayedProvider{fakeFolder: newFake(map[string]string{driveName: "v1"}), ids: map[string]string{driveName: "opaque-id"}}
	f := driveFolder{Folder: files, name: driveName}
	if err := f.save([]byte("v2"), []byte("v1")); err != nil {
		t.Fatal(err)
	}
	got, err := Recover(f, driveName, limit, whole)
	if err != nil || string(got) != "v2" || string(files.files[driveName+".bak"]) != "v1" {
		t.Fatal(string(got), err)
	}
}
