package vault

import (
	"context"
	"slices"
	"time"
)

func (v *vault) Settings() (Settings, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if !v.state.Open() {
		return Settings{}, errLocked
	}
	return v.data.Settings, nil
}

// UpdateSettings checks data-model.md Settings ranges and saves at once (FR-025).
func (v *vault) UpdateSettings(ctx context.Context, s Settings) (SaveOutcome, error) {
	v.saving.Lock()
	defer v.saving.Unlock()
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.ready(); err != nil {
		return SaveOutcome{}, err
	}
	if err := s.validate(); err != nil {
		return SaveOutcome{}, err
	}
	v.lastActive = time.Now()
	next := Vault{Settings: s, Entries: slices.Clone(v.data.Entries)}
	return v.save(ctx, pendingSave{op: SaveOperation{Vault: next}, desc: "Changed settings", from: v.state}, "")
}
