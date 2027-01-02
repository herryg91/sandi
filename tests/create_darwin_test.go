//go:build !ios

package tests

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"

	"github.com/herryg91/sandi/internal/pkg/filestore"
)

func TestMacCreateDefaultAndRemember(t *testing.T) {
	for _, existing := range []bool{false, true} {
		name := "missing"
		if existing {
			name = "existing"
		}
		t.Run(name, func(t *testing.T) {
			base := filepath.Join(t.TempDir(), "Test Home 演")
			if err := os.Mkdir(base, 0o700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("HOME", base)
			h := startIn(t, test.NewTempApp(t), base)
			dir := filepath.Join(base, ".sandi")
			if existing {
				if err := os.Mkdir(dir, 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, "keep"), []byte("original"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			h.tap("Create new vault")
			h.waitShows("~/.sandi/Passwords.sandi")
			h.tap("‹ Back")
			if !existing {
				if _, err := os.Lstat(dir); !os.IsNotExist(err) {
					t.Fatalf("Back created folder: %v", err)
				}
			}
			h.tap("Create new vault")
			e := h.entries()
			e[0].SetText(master)
			e[1].SetText(master + "x")
			if !h.button("Create vault").Disabled() {
				t.Fatal("missing acknowledgment")
			}
			h.check("I understand").SetChecked(true)
			h.tap("Create vault")
			h.waitShows("Passwords do not match")
			if !existing {
				if _, err := os.Lstat(dir); !os.IsNotExist(err) {
					t.Fatalf("mismatch created folder: %v", err)
				}
			}
			e[1].SetText(master)
			h.tap("Create vault")
			h.waitShows("No items yet")
			entries, err := os.ReadDir(dir)
			want := 1
			if existing {
				want++
			}
			if err != nil || len(entries) != want {
				t.Fatalf("unexpected publication: %v %v", entries, err)
			}
			if existing && string(readFile(t, filepath.Join(dir, "keep"))) != "original" {
				t.Fatal("sibling changed")
			}
			h.app.LockNow()
			h = startIn(t, h.fa, base)
			h.waitShows("~/.sandi/Passwords.sandi")
			h.unlock(master)
			h.waitShows("No items yet")
		})
	}
}

// heldStore keeps the write of a new vault waiting while held is set.
type heldStore struct {
	filestore.Desktop
	held, writing chan struct{}
}

func (s *heldStore) WriteInitial(loc string, data []byte, homeChild string) error {
	if s.held != nil {
		s.writing <- struct{}{}
		<-s.held
	}
	return s.Desktop.WriteInitial(loc, data, homeChild)
}

// A second tap does nothing, a lock while the key is derived wins, and the vault from before stays remembered.
func TestMacCreateBusyAndLocked(t *testing.T) {
	store := &heldStore{}
	h := start(t)
	h = startOn(t, h.fa, h.home, store)
	first := h.create()
	h.app.LockNow()
	before := readFile(t, first)
	store.held, store.writing = make(chan struct{}), make(chan struct{}, 2)
	h.tap("Open a different vault")
	h.tap("Create new vault")
	h.tap("Change")
	h.rawEntries()[0].SetText("Second")
	h.tap("Use this file")
	h.waitShows("~/.sandi/Second.sandi")
	e := h.entries()
	e[0].SetText(master)
	e[1].SetText(master)
	h.check("I understand").SetChecked(true)
	create, change, back := h.button("Create vault"), h.button("Change"), h.button("‹ Back")
	create.OnTapped()
	create.OnTapped()
	<-store.writing
	change.OnTapped()
	h.check("I understand").SetChecked(false)
	h.check("I understand").SetChecked(true)
	if !create.Disabled() || !change.Disabled() || !back.Disabled() || h.shows("File name") {
		t.Fatal("the form can be changed or sent again while the vault is created")
	}
	// The lock counts at once and then waits for the write, so let that go on a little later.
	time.AfterFunc(300*time.Millisecond, func() { close(store.held) })
	h.app.LockNow()
	h.waitShows("~/.sandi/Passwords.sandi")
	second := filepath.Join(filepath.Dir(first), "Second.sandi")
	deadline := time.Now().Add(15 * time.Second)
	for {
		if _, err := os.Stat(second); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the file whose creation had begun never appeared")
		}
		time.Sleep(10 * time.Millisecond)
	}
	again := startIn(t, h.fa, h.home)
	again.waitShows("~/.sandi/Passwords.sandi")
	if h.shows("No items yet") || h.app.Win.Title() != title || len(store.writing) != 0 {
		t.Fatal("a late creation opened a vault after the lock, or there were two")
	}
	if !bytes.Equal(readFile(t, first), before) {
		t.Fatal("the first vault changed")
	}
	entries, err := os.ReadDir(filepath.Dir(first))
	if err != nil || len(entries) != 2 {
		t.Fatalf("files: %v %v", entries, err)
	}
}

// The suggestion is the same whatever folder a picker was in last, and Back forgets the choice made before.
func TestMacCreateIgnoresPickerHistory(t *testing.T) {
	h := start(t)
	documents := filepath.Join(h.home, "Documents")
	if err := os.Mkdir(documents, 0o700); err != nil {
		t.Fatal(err)
	}
	h.tap("Create new vault")
	h.tap("Change")
	h.pickFolder("Documents")
	h.waitShows("~/Documents")
	h.tap("Use this file")
	h.waitShows("~/Documents/Passwords.sandi")
	h.tap("‹ Back")
	h.tap("Create new vault")
	h.waitShows("~/.sandi/Passwords.sandi")
	if _, err := os.Lstat(filepath.Join(h.home, ".sandi")); !os.IsNotExist(err) {
		t.Fatalf("looking at the form made the folder: %v", err)
	}
}

// A lock between the end of the creation and its result leads to Unlock, which names the new vault: that is the one it opens.
func TestMacCreateLockedBeforeTheResult(t *testing.T) {
	h := start(t)
	h.create()
	h.app.LockNow()
	h.tap("Open a different vault")
	h.tap("Create new vault")
	h.tap("Change")
	h.rawEntries()[0].SetText("Second")
	h.tap("Use this file")
	h.fillMaster()
	h.tap("Create vault")
	second := filestore.FileURI(filepath.Join(h.home, ".sandi", "Second.sandi"))
	// The result waits in the queue of the window, which lastVault does not empty.
	deadline := time.Now().Add(15 * time.Second)
	for h.lastVault() != second {
		if time.Now().After(deadline) {
			t.Fatal("the vault was not created")
		}
		time.Sleep(5 * time.Millisecond)
	}
	h.app.LockNow()
	h.waitShows("~/.sandi/Second.sandi")
	if h.shows("No items yet") {
		t.Fatal("the lock was undone")
	}
	h.unlock(master)
	h.waitShows("No items yet")
}
