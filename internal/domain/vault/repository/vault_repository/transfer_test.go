package vault_repository_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/domain/vault/repository/vault_repository"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/filestore"
)

// watched is filestore.Files with a look at every step of an output and at the buffer of a source.
type watched struct {
	filestore.Files
	source  []byte
	read    func()
	created func()
	wrote   func(part int, p []byte)
	parts   int
	max     int
}

type watchedOutput struct {
	filestore.Output
	w *watched
}

func (w *watched) ReadSource(ctx context.Context, loc string, limit int) (string, []byte, error) {
	name, data, err := w.Files.ReadSource(ctx, loc, limit)
	w.source = data
	if w.read != nil {
		w.read()
	}
	return name, data, err
}

func (w *watched) CreateOutput(ctx context.Context, folder, name, vaultLoc string) (filestore.Output, error) {
	out, err := w.Files.CreateOutput(ctx, folder, name, vaultLoc)
	if err != nil {
		return nil, err
	}
	if w.created != nil {
		w.created()
	}
	return watchedOutput{out, w}, nil
}

func (o watchedOutput) Write(p []byte) (int, error) {
	if o.w.max > 0 {
		p = p[:min(len(p), o.w.max)]
	}
	n, err := o.Output.Write(p)
	o.w.parts++
	if o.w.wrote != nil {
		o.w.wrote(o.w.parts, p)
	}
	return n, err
}

// openWith is an unlocked empty vault over w, and its folder.
func openWith(t *testing.T, w *watched) (vault.IRepositoryVault, string) {
	t.Helper()
	dir := t.TempDir()
	repo := vault_repository.New(filestore.Desktop{}, w)
	if err := repo.Create(ctx, vault.Location(filestore.FileURI(filepath.Join(dir, "pwd.sandi"))), []byte(master), vault.Vault{Settings: vault.DefaultSettings}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(repo.Close)
	return repo, dir
}

// fileEntry stages a file of data under name and returns the entry it belongs to.
func fileItem(t *testing.T, repo vault.IRepositoryVault, name string, data []byte) vault.Item {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, data, 0o600); err != nil {
		t.Fatal(err)
	}
	id, _ := repo.NewID()
	s, err := repo.StageFile(ctx, id, vault.Location(filestore.FileURI(p)))
	if err != nil {
		t.Fatal(err)
	}
	if s.Name != name || s.Size != len(data) {
		t.Fatalf("staged %q, %d bytes", s.Name, s.Size)
	}
	return vault.Item{ID: id, Title: "Key", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(), Credentials: []vault.Credential{{ID: id, Kind: vault.KindFile, FileName: s.SealedName, File: s.SealedFile, FileSize: s.Size}}}
}

func fileBytes(n int) []byte {
	data := make([]byte, n)
	for i := range data {
		data[i] = byte(i * 7)
	}
	return data
}

func TestTransfer_FileSurvivesTheVault(t *testing.T) {
	w := &watched{}
	repo, dir := openWith(t, w)
	for _, n := range []int{1, vault.MaxFile} {
		data := fileBytes(n)
		e := fileItem(t, repo, "id 演.key", data)
		if bytes.ContainsFunc(w.source, func(r rune) bool { return r != 0 }) {
			t.Error("the bytes read from the source are not zeroed")
		}
		if err := save(repo, vault.Vault{Settings: vault.DefaultSettings, Items: []vault.Item{e}}); err != nil {
			t.Fatal(err)
		}
		loaded, err := repo.Reload(ctx)
		if err != nil || len(loaded.Items) != 1 || loaded.Items[0].Credentials[0].FileSize != n {
			t.Fatalf("%d bytes: %v", n, err)
		}
		e = loaded.Items[0]
		if name, err := repo.SuggestName(e.Credentials[0]); err != nil || name != "id 演.key" {
			t.Errorf("suggested %q, %v", name, err)
		}
		out := filepath.Join(dir, "out")
		if err := repo.Download(ctx, vault.DownloadOperation{Credential: e.Credentials[0], Folder: vault.Location(filestore.FileURI(dir)), Name: "out", Authorize: yes}); err != nil {
			t.Fatal(err)
		}
		if got, _ := os.ReadFile(out); !bytes.Equal(got, data) {
			t.Errorf("%d bytes came back as %d other ones", n, len(got))
		}
		if err := os.Remove(out); err != nil {
			t.Fatal(err)
		}
	}
}

func yes() bool { return true }

func TestTransfer_VerifyMaster(t *testing.T) {
	repo, _ := openWith(t, &watched{})
	if err := repo.VerifyMaster([]byte(master)); err != nil {
		t.Errorf("the right password: %v", err)
	}
	for _, wrong := range []string{"", master[:len(master)-1], master + "x", "Test-only-not-a-real-password"} {
		if err := repo.VerifyMaster([]byte(wrong)); !apperror.Is(err, apperror.DownloadPasswordInvalid) {
			t.Errorf("%q: %v", wrong, err)
		}
	}
	repo.Close()
	if err := repo.VerifyMaster([]byte(master)); !apperror.Is(err, apperror.VaultLocked) {
		t.Errorf("on a locked vault: %v", err)
	}
}

// The name and the bytes open only as what they are, and only for their entry.
func TestTransfer_OwnersAreDistinct(t *testing.T) {
	repo, dir := openWith(t, &watched{})
	e := fileItem(t, repo, "id.key", []byte("body"))
	other, _ := repo.NewID()
	for name, bad := range map[string]vault.Item{
		"another entry":  {ID: other, Credentials: []vault.Credential{{ID: other, FileName: e.Credentials[0].FileName, File: e.Credentials[0].File, Kind: vault.KindLogin}}},
		"fields swapped": {ID: e.ID, Credentials: []vault.Credential{{ID: e.ID, FileName: e.Credentials[0].File, File: e.Credentials[0].FileName, Kind: vault.KindLogin}}},
	} {
		if n, err := repo.SuggestName(bad.Credentials[0]); err == nil {
			t.Errorf("%s: the name opened as %q", name, n)
		}
		if err := repo.Download(ctx, vault.DownloadOperation{Credential: bad.Credentials[0], Folder: vault.Location(filestore.FileURI(dir)), Name: "out", Authorize: yes}); err == nil {
			t.Errorf("%s: downloaded", name)
		}
		if _, err := os.Lstat(filepath.Join(dir, "out")); err == nil {
			t.Errorf("%s: left a file", name)
		}
	}
	if name, err := repo.SuggestName(vault.Credential{ID: e.ID}); err != nil || name != "" {
		t.Errorf("no name: %q, %v", name, err)
	}
	unsafe := fileItem(t, repo, "aux", []byte("x"))
	if name, err := repo.SuggestName(unsafe.Credentials[0]); err != nil || name != "" {
		t.Errorf("a name no file can have everywhere was suggested: %q, %v", name, err)
	}
}

func TestTransfer_StageStopsWithTheSession(t *testing.T) {
	w := &watched{}
	repo, dir := openWith(t, w)
	src := vault.Location(filestore.FileURI(filepath.Join(dir, "pwd.sandi")))
	w.read = repo.Close
	if s, err := repo.StageFile(ctx, vault.ID{1}, src); !apperror.Is(err, apperror.VaultLocked) || s.SealedFile != nil {
		t.Errorf("locked while reading: %v", err)
	}
	if bytes.ContainsFunc(w.source, func(r rune) bool { return r != 0 }) {
		t.Error("the bytes read are not zeroed")
	}
	if _, err := repo.StageFile(ctx, vault.ID{1}, src); !apperror.Is(err, apperror.VaultLocked) {
		t.Errorf("on a locked vault: %v", err)
	}
}

// A lock at any point leaves no file, or the warning that one may remain.
func TestTransfer_LockDuringDownload(t *testing.T) {
	data := fileBytes(200000)
	for name, tc := range map[string]struct {
		// lock runs at one point of the download; tamper runs with it.
		at        string
		tamper    func(p string) error
		uncertain bool
	}{
		"before the file":       {at: "start"},
		"before the first byte": {at: "created"},
		"in the middle":         {at: "wrote"},
		"before the first byte, file replaced": {at: "created", uncertain: true, tamper: func(p string) error {
			if err := os.WriteFile(p+"2", []byte("unrelated"), 0o600); err != nil {
				return err
			}
			return os.Rename(p+"2", p)
		}},
		"in the middle, file moved": {at: "wrote", uncertain: true, tamper: func(p string) error { return os.Rename(p, p+"-moved") }},
	} {
		t.Run(name, func(t *testing.T) {
			w := &watched{}
			repo, dir := openWith(t, w)
			e := fileItem(t, repo, "id.key", data)
			p := filepath.Join(dir, "out")
			live, first := true, true
			lock := func(at string) {
				if at != tc.at || !first {
					return
				}
				first, live = false, false
				if tc.tamper != nil {
					if err := tc.tamper(p); err != nil {
						// Windows does not replace an open file, so it is still the one to remove.
						if runtime.GOOS != "windows" {
							t.Error(err)
						}
						tc.uncertain = false
					}
				}
				// Close waits for no part of the download, so it returns while the file is still open.
				repo.Close()
			}
			w.created = func() { lock("created") }
			w.wrote = func(part int, _ []byte) {
				if part == 2 {
					lock("wrote")
				}
			}
			lock("start")
			err := repo.Download(ctx, vault.DownloadOperation{Credential: e.Credentials[0], Folder: vault.Location(filestore.FileURI(dir)), Name: "out", Authorize: func() bool { return live }})
			if tc.uncertain && !apperror.Is(err, apperror.DownloadUncertain) || !tc.uncertain && !errors.Is(err, context.Canceled) {
				t.Errorf("got %v", err)
			}
			want := map[string]int{"wrote": 2}[tc.at]
			if w.parts != want {
				t.Errorf("%d parts written, want %d", w.parts, want)
			}
			got, rerr := os.ReadFile(p)
			switch {
			case !tc.uncertain && rerr == nil:
				t.Errorf("%d bytes are left", len(got))
			case tc.uncertain && rerr == nil && string(got) != "unrelated":
				t.Error("the unrelated file changed")
			}
		})
	}
}

func TestTransfer_ShortWrites(t *testing.T) {
	w := &watched{max: 777}
	repo, dir := openWith(t, w)
	data := fileBytes(5000)
	e := fileItem(t, repo, "id.key", data)
	var kept []byte
	w.wrote = func(part int, p []byte) {
		if part == 1 {
			kept = p
		}
	}
	if err := repo.Download(ctx, vault.DownloadOperation{Credential: e.Credentials[0], Folder: vault.Location(filestore.FileURI(dir)), Name: "out", Authorize: yes}); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "out")); !bytes.Equal(got, data) {
		t.Error("short writes lost bytes")
	}
	if !bytes.Equal(kept, make([]byte, len(kept))) {
		t.Error("the opened bytes are not zeroed")
	}
}

func TestTransfer_NeverTouchesTheVault(t *testing.T) {
	repo, dir := openWith(t, &watched{})
	e := fileItem(t, repo, "id.key", []byte("body"))
	before, _ := os.ReadFile(filepath.Join(dir, "pwd.sandi"))
	for _, name := range []string{"pwd.sandi", "PWD.sandi", "pwd.sandi.bak", "pwd.sandi.tmp"} {
		err := repo.Download(ctx, vault.DownloadOperation{Credential: e.Credentials[0], Folder: vault.Location(filestore.FileURI(dir)), Name: name, Authorize: yes})
		if !apperror.Is(err, apperror.DownloadTargetInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
	after, _ := os.ReadFile(filepath.Join(dir, "pwd.sandi"))
	if names, _ := os.ReadDir(dir); len(names) != 1 || !bytes.Equal(before, after) {
		t.Errorf("the vault's folder changed: %v", names)
	}
}
