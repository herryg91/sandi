package preference_repository_test

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/herryg91/onepass/internal/domain/preference"
	"github.com/herryg91/onepass/internal/domain/preference/repository/preference_repository"
)

// recording wraps Fyne's preferences and remembers every key written.
type recording struct {
	fyne.Preferences
	written map[string]string
}

func (r *recording) SetString(k, v string) {
	r.written[k] = v
	r.Preferences.SetString(k, v)
}

// T32: the preferences file holds the vault location and nothing else.
func TestSideLeak_Preferences(t *testing.T) {
	prefs := &recording{Preferences: test.NewTempApp(t).Preferences(), written: map[string]string{}}
	p := preference.New(preference_repository.New(prefs))
	if err := p.SetLastVault("file:///tmp/pwd.onepass"); err != nil {
		t.Fatal(err)
	}
	if len(prefs.written) != 1 || prefs.written[preference.KeyLastVault] != "file:///tmp/pwd.onepass" {
		t.Errorf("written: %v", prefs.written)
	}
	if loc, ok := p.LastVault(); !ok || loc != "file:///tmp/pwd.onepass" {
		t.Errorf("read back: %q %v", loc, ok)
	}
}
