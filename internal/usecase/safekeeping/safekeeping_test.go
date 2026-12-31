package safekeeping_test

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/usecase/safekeeping"
)

var ctx = context.Background()

type fakeVault struct {
	vault.IVault
	query        string
	revealed     [][]byte
	copyLoc      vault.Location
	dropped      string
	keptMine     bool
	clipClear    time.Duration
	updated      string
	deleted      bool
	upgrade      *vault.UpgradeRequest
	decided      []bool
	approvedCopy vault.Location
	copyErr      error
	// other replaces the login that Item returns.
	other *vault.Item
}

var item = vault.Item{ID: vault.ID{1}, Title: "GitHub", Credentials: []vault.Credential{{ID: vault.ID{1}, Kind: vault.KindLogin, Username: "sam@example.com", Password: vault.Secret("sealed")}}}

func (f *fakeVault) Touch() {}
func (f *fakeVault) ListItems(q string, _ *vault.ID) (vault.Listing, error) {
	f.query = q
	return vault.Listing{Rows: []vault.ItemSummary{{ID: item.ID, Title: item.Title}}}, nil
}
func (f *fakeVault) Item(id vault.ID) (vault.Item, error) {
	if id != item.ID {
		return vault.Item{}, apperror.New(apperror.ItemNotFound, "")
	}
	if f.other != nil {
		return *f.other, nil
	}
	return item, nil
}
func (f *fakeVault) Credential(id vault.ID) (vault.Item, vault.Credential, error) {
	item, err := f.Item(item.ID)
	if err != nil {
		return vault.Item{}, vault.Credential{}, err
	}
	for _, c := range item.Credentials {
		if c.ID == id {
			return item, c, nil
		}
	}
	return vault.Item{}, vault.Credential{}, apperror.New(apperror.CredentialNotFound, "")
}
func (f *fakeVault) Reveal(_ vault.ID, field vault.SecretField) ([]byte, error) {
	b := []byte("fake-" + string(field))
	f.revealed = append(f.revealed, b)
	return b, nil
}
func (f *fakeVault) Settings() (vault.Settings, error) {
	s := vault.DefaultSettings
	s.ClipboardClear = f.clipClear
	return s, nil
}
func (f *fakeVault) UpdateItem(_ context.Context, id vault.ID, in vault.ItemEdit) (vault.SaveOutcome, error) {
	if id != item.ID {
		return vault.SaveOutcome{}, apperror.New(apperror.ItemNotFound, "")
	}
	f.updated = in.Title
	return vault.SaveOutcome{}, nil
}
func (f *fakeVault) DeleteItem(_ context.Context, id vault.ID) (vault.SaveOutcome, error) {
	if id != item.ID {
		return vault.SaveOutcome{}, apperror.New(apperror.ItemNotFound, "")
	}
	f.deleted = true
	return vault.SaveOutcome{}, nil
}
func (f *fakeVault) PendingChange() string                        { return f.dropped }
func (f *fakeVault) ReloadTheirs(context.Context) (string, error) { return f.dropped, nil }
func (f *fakeVault) KeepMine(context.Context) (vault.SaveOutcome, error) {
	f.keptMine = true
	return vault.SaveOutcome{Upgrade: f.upgrade}, nil
}
func (f *fakeVault) SaveCopy(context.Context) (vault.SaveOutcome, error) {
	return vault.SaveOutcome{Moved: f.copyLoc, Upgrade: f.upgrade}, nil
}
func (f *fakeVault) DecideUpgrade(_ context.Context, id uint64, approve bool) (vault.SaveOutcome, error) {
	f.decided = append(f.decided, approve)
	if approve && f.approvedCopy != "" {
		return vault.SaveOutcome{Moved: f.approvedCopy}, nil
	}
	return vault.SaveOutcome{Kept: "kept"}, nil
}
func (f *fakeVault) SaveAsCopy(_ context.Context, _ uint64, to vault.Location) (vault.SaveOutcome, error) {
	return vault.SaveOutcome{Moved: to}, f.copyErr
}

type fakePref struct{ last string }

func (p *fakePref) LastVault() (string, bool)     { return p.last, p.last != "" }
func (p *fakePref) SetLastVault(loc string) error { p.last = loc; return nil }

type fakeClip struct {
	value     []byte
	after     time.Duration
	unguarded bool
	err       error
}

func (c *fakeClip) Copy(v []byte, after time.Duration) (time.Time, error) {
	if c.err != nil {
		return time.Time{}, c.err
	}
	c.value, c.after = bytes.Clone(v), after
	return time.Now().Add(after), nil
}
func (c *fakeClip) Clear()        {}
func (c *fakeClip) Guarded() bool { return !c.unguarded }

func TestCopy(t *testing.T) {
	fv := &fakeVault{clipClear: 10 * time.Second}
	clip := &fakeClip{}
	u := safekeeping.New(fv, &fakePref{}, clip)
	n, err := u.Copy(ctx, item.ID, safekeeping.CopyFieldPassword)
	if err != nil || n.What != "Password" || string(clip.value) != "fake-password" || clip.after != 10*time.Second {
		t.Fatalf("copy password: %+v %v %q %v", n, err, clip.value, clip.after)
	}
	if !bytes.Equal(fv.revealed[0], make([]byte, len(fv.revealed[0]))) {
		t.Error("the opened password was not zeroed after the copy")
	}
	if n, err := u.Copy(ctx, item.ID, safekeeping.CopyFieldUsername); err != nil || n.What != "Username" || string(clip.value) != "sam@example.com" {
		t.Errorf("copy username: %+v %v", n, err)
	}
	if n, err := u.CopyGenerated(ctx, []byte("generated")); err != nil || string(clip.value) != "generated" || n.ClearsAt.IsZero() || clip.after != 10*time.Second {
		t.Errorf("copy generated: %+v %v", n, err)
	}
}

func TestListAndItem(t *testing.T) {
	fv := &fakeVault{}
	u := safekeeping.New(fv, &fakePref{}, &fakeClip{})
	if _, err := u.ListItems(ctx, "git", nil); err != nil || fv.query != "git" {
		t.Errorf("list: %v %q", err, fv.query)
	}
	v, err := u.Item(ctx, item.ID)
	if err != nil || string(v.Notes) != "fake-notes" || v.Summary.Title != "GitHub" {
		t.Errorf("entry: %+v %v", v, err)
	}
	if pw, err := u.RevealPassword(ctx, item.ID); err != nil || string(pw) != "fake-password" {
		t.Errorf("reveal: %q %v", pw, err)
	}
}

func TestGeneratePassword(t *testing.T) {
	u := safekeeping.New(&fakeVault{}, &fakePref{}, &fakeClip{})
	pw, err := u.GeneratePassword(ctx, vault.DefaultSettings.Generator)
	if err != nil || len(pw) != 20 {
		t.Errorf("generate: %d %v", len(pw), err)
	}
	if _, err := u.GeneratePassword(ctx, vault.GeneratorSettings{Length: 20}); !apperror.Is(err, apperror.GeneratorNoCharset) {
		t.Errorf("no charset: %v", err)
	}
}

func TestResolveConflict(t *testing.T) {
	fv := &fakeVault{dropped: "Added GitHub", copyLoc: "file:///tmp/pwd (conflict).sandi"}
	pref := &fakePref{last: "file:///tmp/pwd.sandi"}
	u := safekeeping.New(fv, pref, &fakeClip{})
	if got := u.PendingChange(); got != "Added GitHub" {
		t.Errorf("pending change %q", got)
	}
	if r, err := u.ResolveConflict(ctx, safekeeping.ConflictReloadTheirs); err != nil || r.Dropped != "Added GitHub" {
		t.Errorf("reload: %+v %v", r, err)
	}
	if _, err := u.ResolveConflict(ctx, safekeeping.ConflictKeepMine); err != nil || !fv.keptMine {
		t.Errorf("keep mine: %v", err)
	}
	r, err := u.ResolveConflict(ctx, safekeeping.ConflictSaveCopy)
	if err != nil || r.Moved == "" || pref.last != string(fv.copyLoc) {
		t.Errorf("save copy: %+v %v, last %q", r, err, pref.last)
	}
	if _, err := u.ResolveConflict(ctx, "other"); err == nil {
		t.Error("an unknown choice was accepted")
	}
}

func TestUpdateAndDelete(t *testing.T) {
	fv := &fakeVault{}
	u := safekeeping.New(fv, &fakePref{}, &fakeClip{})
	if _, err := u.UpdateItem(ctx, item.ID, vault.ItemEdit{Title: "GitHub work", Credential: &vault.CredentialInput{Kind: vault.KindLogin, Name: "User password"}}); err != nil || fv.updated != "GitHub work" {
		t.Errorf("update: %v %q", err, fv.updated)
	}
	if _, err := u.DeleteItem(ctx, item.ID); err != nil || !fv.deleted {
		t.Errorf("delete: %v", err)
	}
	if _, err := u.DeleteItem(ctx, vault.ID{9}); !apperror.Is(err, apperror.ItemNotFound) {
		t.Errorf("delete a missing entry: %v", err)
	}
}
