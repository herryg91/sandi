package vault_repository_test

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/domain/vault/repository/vault_repository"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/filestore"
)

// openV1 opens a copy of the released v1 file in its own folder, through a store the test controls.
func openV1(t *testing.T) (vault.IRepositoryVault, vault.Vault, *faultyStore, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "old.sandi")
	if err := os.WriteFile(path, readFile(t, fixturePath), 0o600); err != nil {
		t.Fatal(err)
	}
	store := &faultyStore{before: map[string]func(string) error{}}
	repo := vault_repository.New(store, filestore.Files{})
	t.Cleanup(repo.Close)
	v, err := repo.Open(ctx, vault.Location(filestore.FileURI(path)), []byte(master))
	if err != nil {
		t.Fatal(err)
	}
	return repo, v, store, path
}

// withText is v with one secret text more, sealed in repo's session.
func withText(t *testing.T, repo vault.IRepositoryVault, v vault.Vault) vault.Vault {
	t.Helper()
	id, err := repo.NewEntryID()
	if err != nil {
		t.Fatal(err)
	}
	text, err := repo.Seal(vault.SecretOwner{Entry: id, Field: vault.SecretText}, []byte(" fake text \n"))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	v.Entries = append(append([]vault.Entry{}, v.Entries...), vault.Entry{ID: id, Kind: vault.KindText, Title: "Typed", Text: text, CreatedAt: now, UpdatedAt: now})
	return v
}

func version(t *testing.T, path string) uint16 {
	t.Helper()
	return binary.BigEndian.Uint16(readFile(t, path)[8:])
}

// kept lists the independent v1 copies next to path.
func kept(t *testing.T, path string) []string {
	t.Helper()
	found, err := filepath.Glob(path + ".pre-v2-*.bak")
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func TestMigration_OpenAndCompatibleSavesStayV1(t *testing.T) {
	repo, v, _, path := openV1(t)
	if !bytes.Equal(readFile(t, path), readFile(t, fixturePath)) {
		t.Fatal("opening changed the file")
	}
	for name, edit := range map[string]func(){
		"login":    func() { v.Entries[0].Title = "Edited" },
		"settings": func() { v.Settings.AutoLock = time.Minute },
	} {
		edit()
		check, err := repo.CheckSave(ctx, v, false)
		if err != nil || check.Source != vault.FormatLogin || check.Target != vault.FormatLogin {
			t.Fatalf("%s: check %+v, %v", name, check, err)
		}
		if err := save(repo, v); err != nil || version(t, path) != 1 || len(kept(t, path)) != 0 {
			t.Errorf("%s: %v, version %d, copies %v", name, err, version(t, path), kept(t, path))
		}
	}
	if got, err := repo.Reload(ctx); err != nil || got.Entries[0].Title != "Edited" || got.Settings.AutoLock != time.Minute {
		t.Errorf("reload: %v", err)
	}
}

func TestMigration_UpgradeKeepsIndependentCopy(t *testing.T) {
	repo, v, _, path := openV1(t)
	before := readFile(t, path)
	typed := withText(t, repo, v)
	check, err := repo.CheckSave(ctx, typed, false)
	if err != nil || check.Source != vault.FormatLogin || check.Target != vault.FormatTyped {
		t.Fatalf("check %+v, %v", check, err)
	}
	if !bytes.Equal(readFile(t, path), before) || len(kept(t, path)) != 0 {
		t.Fatal("the check wrote something")
	}
	loc, err := repo.Save(ctx, vault.SaveOperation{Vault: typed, Check: check, Authorize: always})
	if err != nil || version(t, path) != 2 {
		t.Fatalf("upgrade: %v, version %d", err, version(t, path))
	}
	copies := kept(t, path)
	if len(copies) != 1 || loc != vault.Location(filestore.FileURI(copies[0])) || !bytes.Equal(readFile(t, copies[0]), before) {
		t.Fatalf("kept copy: %q, files %v", loc, copies)
	}
	// The copy is not the rotating .bak: later saves leave it alone, and the format never goes back.
	typed.Entries = v.Entries
	for range 2 {
		if err := save(repo, typed); err != nil {
			t.Fatal(err)
		}
	}
	if version(t, path) != 2 || version(t, path+".bak") != 2 {
		t.Errorf("versions after deleting the text: %d, .bak %d", version(t, path), version(t, path+".bak"))
	}
	if again := kept(t, path); len(again) != 1 || !bytes.Equal(readFile(t, copies[0]), before) {
		t.Errorf("the kept copy changed: %v", again)
	}
	old := vault_repository.New(filestore.Desktop{}, filestore.Files{})
	defer old.Close()
	if got, err := old.Open(ctx, loc, []byte(master)); err != nil || len(got.Entries) != len(v.Entries) {
		t.Errorf("the kept copy does not open: %v", err)
	}
}

// Whatever goes wrong before the replacement, the v1 file keeps its bytes and the session stays v1.
func TestMigration_FailuresLeaveV1(t *testing.T) {
	denied := apperror.New(apperror.VaultNoWritePermission, "")
	for name, c := range map[string]struct {
		arrange func(s *faultyStore, path string)
		allow   func() bool
		want    func(error) bool
		changed bool
	}{
		"copy denied": {
			arrange: func(s *faultyStore, _ string) { s.before["new"] = func(string) error { return denied } },
			want:    func(err error) bool { return apperror.Is(err, apperror.VaultUpgradeBackupFailed) },
		},
		"replacement denied": {
			arrange: func(s *faultyStore, _ string) { s.before["atomic"] = func(string) error { return denied } },
			want:    func(err error) bool { return apperror.Is(err, apperror.VaultNoWritePermission) },
		},
		"not authorized": {
			allow: func() bool { return false },
			want:  func(err error) bool { return errors.Is(err, context.Canceled) },
		},
		"changed while the copy is written": {
			arrange: func(s *faultyStore, path string) {
				s.before["new"] = func(string) error { return os.WriteFile(path, []byte("theirs"), 0o600) }
			},
			want:    func(err error) bool { return apperror.Is(err, apperror.VaultChangedOnDisk) },
			changed: true,
		},
	} {
		t.Run(name, func(t *testing.T) {
			repo, v, store, path := openV1(t)
			before := readFile(t, path)
			typed := withText(t, repo, v)
			check, err := repo.CheckSave(ctx, typed, false)
			if err != nil {
				t.Fatal(err)
			}
			if c.arrange != nil {
				c.arrange(store, path)
			}
			allow := c.allow
			if allow == nil {
				allow = always
			}
			if _, err := repo.Save(ctx, vault.SaveOperation{Vault: typed, Check: check, Authorize: allow}); !c.want(err) {
				t.Fatalf("error %v", err)
			}
			if c.changed {
				if string(readFile(t, path)) != "theirs" {
					t.Error("the other writer's file was replaced")
				}
				return
			}
			if !bytes.Equal(readFile(t, path), before) {
				t.Error("the v1 file changed")
			}
			clear(store.before)
			if err := save(repo, v); err != nil || version(t, path) != 1 {
				t.Errorf("the next login save: %v, version %d", err, version(t, path))
			}
		})
	}
}

// Storage that cannot replace a file safely stops either format before any write, and says which format a copy would have.
func TestMigration_UnsafeStorage(t *testing.T) {
	repo, v, store, path := openV1(t)
	before := readFile(t, path)
	store.before["safe"] = func(string) error { return apperror.New(apperror.VaultUnsafeStorage, "") }
	for _, target := range []vault.Format{vault.FormatLogin, vault.FormatTyped} {
		if target == vault.FormatTyped {
			v = withText(t, repo, v)
		}
		check, err := repo.CheckSave(ctx, v, false)
		if !apperror.Is(err, apperror.VaultUnsafeStorage) || check.Target != target {
			t.Errorf("target %d: %+v, %v", target, check, err)
		}
		to := vault.Location(filestore.FileURI(filepath.Join(t.TempDir(), "copy.sandi")))
		op := vault.SaveOperation{Vault: v, Check: check, Authorize: always}
		if err := repo.SaveAsCopy(ctx, op, vault.Location(filestore.FileURI(path))); !apperror.Is(err, apperror.VaultExists) {
			t.Errorf("a copy onto the vault itself: %v", err)
		}
		if err := repo.SaveAsCopy(ctx, op, to); err != nil {
			t.Fatalf("target %d: %v", target, err)
		}
		if !bytes.Equal(readFile(t, path), before) {
			t.Fatal("the original changed")
		}
		// The copy is now the session: it reloads, and the original is reopened for the next case.
		if got, err := repo.Reload(ctx); err != nil || len(got.Entries) != len(v.Entries) {
			t.Errorf("the copy: %d entries, %v", len(got.Entries), err)
		}
		if v, err = repo.Open(ctx, vault.Location(filestore.FileURI(path)), []byte(master)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestMigration_SaveAsCopyChecksSource(t *testing.T) {
	repo, v, _, path := openV1(t)
	check, err := repo.CheckSave(ctx, v, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("theirs"), 0o600); err != nil {
		t.Fatal(err)
	}
	to := filepath.Join(t.TempDir(), "copy.sandi")
	err = repo.SaveAsCopy(ctx, vault.SaveOperation{Vault: v, Check: check, Authorize: always}, vault.Location(filestore.FileURI(to)))
	if _, statErr := os.Stat(to); !apperror.Is(err, apperror.VaultChangedOnDisk) || !os.IsNotExist(statErr) {
		t.Errorf("changed source: %v, copy %v", err, statErr)
	}
}

// Keep mine looks at the file it would replace: a v2 rival is never downgraded, a v1 rival is kept, others are refused.
func TestMigration_KeepMine(t *testing.T) {
	_, _, dir := newVault(t)
	v2 := readFile(t, filepath.Join(dir, "pwd.sandi"))
	foreign := bytes.Clone(readFile(t, fixturePath))
	foreign[len(foreign)-1] ^= 1
	newer := bytes.Clone(v2)
	newer[9] = 3
	for name, c := range map[string]struct {
		rival []byte
		typed bool
		// version 0 means refused as unsafe.
		version uint16
		copies  int
	}{
		"login over v1":              {readFile(t, fixturePath), false, 1, 0},
		"login over v2":              {v2, false, 2, 0},
		"text over v1":               {readFile(t, fixturePath), true, 2, 1},
		"text over v2":               {v2, true, 2, 0},
		"text over unverifiable v1":  {foreign, true, 0, 0},
		"text over something else":   {[]byte("not a vault"), true, 0, 0},
		"login over something else":  {[]byte("not a vault"), false, 0, 0},
		"login over a newer version": {newer, false, 0, 0},
		"text over a missing file":   {nil, true, 0, 0},
		"login over a missing file":  {nil, false, 1, 0},
	} {
		t.Run(name, func(t *testing.T) {
			repo, v, _, path := openV1(t)
			if c.typed {
				v = withText(t, repo, v)
			}
			if c.rival == nil {
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
			} else if err := os.WriteFile(path, c.rival, 0o600); err != nil {
				t.Fatal(err)
			}
			loc, err := saveOver(repo, v)
			if c.version == 0 {
				after, readErr := os.ReadFile(path)
				if !apperror.Is(err, apperror.VaultUnsafeStorage) || !bytes.Equal(after, c.rival) || (c.rival == nil) != os.IsNotExist(readErr) {
					t.Errorf("%v, target %d bytes, %v", err, len(after), readErr)
				}
				return
			}
			if err != nil || version(t, path) != c.version || len(kept(t, path)) != c.copies || (loc != "") != (c.copies == 1) {
				t.Fatalf("%v, version %d, copies %v, %q", err, version(t, path), kept(t, path), loc)
			}
			if c.rival != nil && !bytes.Equal(readFile(t, path+".bak"), c.rival) {
				t.Error("their file is not the .bak")
			}
			if c.copies == 1 && !bytes.Equal(readFile(t, kept(t, path)[0]), c.rival) {
				t.Error("the kept copy is not their v1 file")
			}
		})
	}
}

// A second rival that arrives after the check is not overwritten by the approval for the first.
func TestMigration_KeepMineRechecksRival(t *testing.T) {
	repo, v, _, path := openV1(t)
	check, err := repo.CheckSave(ctx, v, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("second rival"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Save(ctx, vault.SaveOperation{Vault: v, Check: check, Authorize: always}); !apperror.Is(err, apperror.VaultChangedOnDisk) {
		t.Errorf("save: %v", err)
	}
	if string(readFile(t, path)) != "second rival" {
		t.Error("the second rival was overwritten")
	}
}

func TestMigration_CapacityBeforeAnyWrite(t *testing.T) {
	repo, v, store, path := openV1(t)
	before := readFile(t, path)
	id := vault.EntryID{42}
	body, err := repo.Seal(vault.SecretOwner{Entry: id, Field: vault.SecretFile}, make([]byte, vault.MaxFile))
	if err != nil {
		t.Fatal(err)
	}
	name, err := repo.Seal(vault.SecretOwner{Entry: id, Field: vault.SecretFilename}, []byte("f"))
	if err != nil {
		t.Fatal(err)
	}
	for range 256 {
		v.Entries = append(v.Entries, vault.Entry{ID: id, Kind: vault.KindFile, Title: "f", FileName: name, File: body})
	}
	if _, err := repo.CheckSave(ctx, v, false); !apperror.Is(err, apperror.VaultCapacityExceeded) {
		t.Errorf("check: %v", err)
	}
	if !bytes.Equal(readFile(t, path), before) || strings.Contains(strings.Join(store.steps, " "), "atomic") {
		t.Error("something was written")
	}
}

// The kept copy carries the vault's name while it fits a file name, and a short one otherwise.
func TestMigration_LongName(t *testing.T) {
	for length, prefix := range map[int]string{200: strings.Repeat("n", 194) + ".sandi.pre-v2-", 201: "vault.pre-v2-"} {
		path := filepath.Join(t.TempDir(), strings.Repeat("n", length-6)+".sandi")
		if err := os.WriteFile(path, readFile(t, fixturePath), 0o600); err != nil {
			t.Fatal(err)
		}
		repo := vault_repository.New(filestore.Desktop{}, filestore.Files{})
		v, err := repo.Open(ctx, vault.Location(filestore.FileURI(path)), []byte(master))
		if err != nil {
			t.Fatal(err)
		}
		typed := withText(t, repo, v)
		check, err := repo.CheckSave(ctx, typed, false)
		if err != nil {
			t.Fatal(err)
		}
		loc, err := repo.Save(ctx, vault.SaveOperation{Vault: typed, Check: check, Authorize: always})
		repo.Close()
		if name := (filestore.Desktop{}).Name(string(loc)); err != nil || !strings.HasPrefix(name, prefix) {
			t.Errorf("%d bytes: kept as %q, %v", length, name, err)
		}
	}
}
