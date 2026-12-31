package setting_test

import (
	"context"
	"testing"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/usecase/setting"
)

type fakeVault struct {
	vault.IVault
	saved   vault.Settings
	upgrade *vault.UpgradeRequest
}

func (f *fakeVault) Touch()                            {}
func (f *fakeVault) Settings() (vault.Settings, error) { return f.saved, nil }
func (f *fakeVault) UpdateSettings(_ context.Context, s vault.Settings) (vault.SaveOutcome, error) {
	if f.upgrade != nil {
		return vault.SaveOutcome{Upgrade: f.upgrade}, nil
	}
	f.saved = s
	return vault.SaveOutcome{}, nil
}

func TestSettings(t *testing.T) {
	fv := &fakeVault{saved: vault.DefaultSettings}
	u := setting.New(fv)
	s, err := u.Settings(context.Background())
	if err != nil || s != vault.DefaultSettings {
		t.Fatalf("settings: %+v %v", s, err)
	}
	s.Generator.Length = 32
	if _, err := u.UpdateSettings(context.Background(), s); err != nil || fv.saved.Generator.Length != 32 {
		t.Errorf("update: %v %+v", err, fv.saved)
	}
}

func TestUpdateSettings_ForwardsUpgrade(t *testing.T) {
	req := &vault.UpgradeRequest{ID: 1, From: vault.FormatTyped, To: vault.FormatItems}
	fv := &fakeVault{saved: vault.DefaultSettings, upgrade: req}
	s := fv.saved
	s.Generator.Length++
	out, err := setting.New(fv).UpdateSettings(context.Background(), s)
	if err != nil || out.Upgrade != req || fv.saved == s {
		t.Errorf("settings upgrade: %+v, %v, was written %v", out, err, fv.saved == s)
	}
}
