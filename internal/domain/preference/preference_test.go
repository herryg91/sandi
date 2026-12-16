package preference_test

import (
	"testing"

	"github.com/herryg91/onepass/internal/domain/preference"
)

type fakeRepo map[string]string

func (f fakeRepo) Get(k string) (string, bool) { v, ok := f[k]; return v, ok }
func (f fakeRepo) Set(k, v string) error       { f[k] = v; return nil }

func TestLastVault(t *testing.T) {
	repo := fakeRepo{}
	p := preference.New(repo)
	if _, ok := p.LastVault(); ok {
		t.Error("a last vault on a fresh device")
	}
	if err := p.SetLastVault("file:///tmp/pwd.onepass"); err != nil {
		t.Fatal(err)
	}
	if loc, ok := p.LastVault(); !ok || loc != "file:///tmp/pwd.onepass" {
		t.Errorf("last vault: %q %v", loc, ok)
	}
	if len(repo) != 1 {
		t.Errorf("stored keys: %v", repo)
	}
}
