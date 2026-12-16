// Package preference_repository keeps preferences in Fyne's per-app Preferences store.
package preference_repository

import (
	"fyne.io/fyne/v2"

	"github.com/herryg91/onepass/internal/domain/preference"
)

type repository struct {
	prefs fyne.Preferences
}

func New(prefs fyne.Preferences) preference.IRepositoryPreference {
	return &repository{prefs: prefs}
}

func (r *repository) Get(key string) (string, bool) {
	v := r.prefs.String(key)
	return v, v != ""
}

func (r *repository) Set(key, value string) error {
	r.prefs.SetString(key, value)
	return nil
}
