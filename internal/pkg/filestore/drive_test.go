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
func (f *delayedProvider) Delete(d Doc) error {
	for name, id := range f.ids {
		if id == d.Loc {
			delete(f.ids, name)
			return f.fakeFolder.Delete(f.doc(name))
		}
	}
	return errCrash
}

// fastPoll keeps a test that waits for Drive in vain from taking seconds.
func fastPoll(t *testing.T) {
	old := drivePoll
	drivePoll = 0
	t.Cleanup(func() { drivePoll = old })
}

// lateDelete still lists a deleted backup for a few listings.
type lateDelete struct {
	*fakeFolder
	ghost Doc
	left  int
}

func (f *lateDelete) Delete(d Doc) error {
	f.ghost, f.left = d, 3
	return f.fakeFolder.Delete(d)
}
func (f *lateDelete) List() ([]Doc, error) {
	docs, err := f.fakeFolder.List()
	if f.left > 0 {
		f.left--
		docs = append(docs, f.ghost)
	}
	return docs, err
}

func TestDriveWaitsForDeletedBackup(t *testing.T) {
	fastPoll(t)
	files := &lateDelete{fakeFolder: newFake(map[string]string{driveName: "v1", driveName + ".bak": "v0"})}
	f := driveFolder{Folder: files, name: driveName}
	if err := f.save([]byte("v2"), []byte("v1")); err != nil {
		t.Fatal(err)
	}
	if string(files.files[driveName]) != "v2" || string(files.files[driveName+".bak"]) != "v1" {
		t.Fatal(names(files.fakeFolder))
	}
}

// partialUpload never finishes an upload while slow is set.
type partialUpload struct {
	*fakeFolder
	slow bool
}

func (f *partialUpload) List() ([]Doc, error) {
	docs, err := f.fakeFolder.List()
	for i := range docs {
		if f.slow && docs[i].Name == driveName+".tmp" {
			docs[i].CanRename = false
		}
	}
	return docs, err
}

// A save that gives up takes its own temporary file with it, so the next save works.
func TestDriveFailedUploadDoesNotBlockTheNextSave(t *testing.T) {
	fastPoll(t)
	files := &partialUpload{fakeFolder: newFake(map[string]string{driveName: "v1"}), slow: true}
	f := driveFolder{Folder: files, name: driveName}
	if err := f.save([]byte("v2"), []byte("v1")); !apperror.Is(err, apperror.VaultSaveFailed) || len(files.files) != 1 {
		t.Fatalf("%v: %s", err, names(files.fakeFolder))
	}
	files.slow = false
	if err := f.save([]byte("v3"), []byte("v1")); err != nil || string(files.files[driveName]) != "v3" {
		t.Fatalf("%v: %s", err, names(files.fakeFolder))
	}
}

// Another device's temporary file stays, and the message that says so reaches the user as a failed save.
func TestDriveKeepsForeignTemporaryFile(t *testing.T) {
	files := newFake(map[string]string{driveName: "v1", driveName + ".tmp": "v9"})
	f := driveFolder{Folder: files, name: driveName}
	if err := f.save([]byte("v2"), []byte("v1")); !apperror.Is(err, apperror.VaultSaveFailed) || files.ops != 0 {
		t.Fatalf("%v: %s", err, names(files))
	}
}

// racingReader opens the vault on another device in the middle of a save: once the vault has become the
// .bak, it finishes the save from the .tmp first.
type racingReader struct{ *fakeFolder }

func (f racingReader) Rename(d Doc, name string) (Doc, error) {
	moved, err := f.fakeFolder.Rename(d, name)
	if name == driveName+".bak" {
		if _, err := f.fakeFolder.Rename(f.doc(driveName+".tmp"), driveName); err != nil {
			return Doc{}, err
		}
	}
	return moved, err
}

func TestDriveSaveFinishedByAnotherDevice(t *testing.T) {
	files := newFake(map[string]string{driveName: "v1"})
	f := driveFolder{Folder: racingReader{files}, name: driveName}
	if err := f.save([]byte("v2"), []byte("v1")); err != nil || string(files.files[driveName]) != "v2" || len(files.files) != 2 {
		t.Fatalf("%v: %s", err, names(files))
	}
}

// Without a vault in place, the temporary file is the only new version and must stay.
func TestDriveKeepsTemporaryFileWithoutVault(t *testing.T) {
	fastPoll(t)
	files := &onceFailing{fakeFolder: newFake(map[string]string{driveName: "v1"})}
	f := driveFolder{Folder: files, name: driveName}
	if err := f.save([]byte("v2"), []byte("v1")); err == nil || string(files.files[driveName+".tmp"]) != "v2" {
		t.Fatalf("%v: %s", err, names(files.fakeFolder))
	}
	if got, err := Recover(driveReader{f}, driveName, limit, whole); err != nil || string(got) != "v2" {
		t.Fatalf("%q %v", got, err)
	}
}

// onceFailing refuses the first rename onto the vault's own name.
type onceFailing struct {
	*fakeFolder
	failed bool
}

func (f *onceFailing) Rename(d Doc, name string) (Doc, error) {
	if name == driveName && !f.failed {
		f.failed = true
		return Doc{}, errCrash
	}
	return f.fakeFolder.Rename(d, name)
}

// A read needs only the vault's own name to be unique.
func TestDriveReadsPastDuplicateBackups(t *testing.T) {
	for _, c := range []struct {
		extra string
		ok    bool
	}{{driveName + ".bak", true}, {driveName + ".tmp", true}, {driveName, false}} {
		files := newFake(map[string]string{driveName: "v1", driveName + ".bak": "v0", driveName + ".tmp": "v2"})
		f := driveReader{driveFolder{Folder: ambiguousFolder{files, Doc{Loc: "other", Name: c.extra, CanRename: true}}, name: driveName}}
		got, err := Recover(f, driveName, limit, whole)
		if c.ok && (err != nil || string(got) != "v1") || !c.ok && !apperror.Is(err, apperror.VaultUnsafeStorage) || files.ops != 0 {
			t.Errorf("second %s: %q %v", c.extra, got, err)
		}
	}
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
