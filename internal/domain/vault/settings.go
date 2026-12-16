package vault

import (
	"context"
	"slices"
	"time"
)

func (v *vault) Settings() (Settings, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.state != StateUnlocked && v.state != StateConflict {
		return Settings{}, errLocked
	}
	return v.data.Settings, nil
}

// UpdateSettings checks data-model.md Settings ranges and saves at once (FR-025).
func (v *vault) UpdateSettings(ctx context.Context, s Settings) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.ready(); err != nil {
		return err
	}
	if err := s.validate(); err != nil {
		return err
	}
	v.lastActive = time.Now()
	return v.save(ctx, Vault{Settings: s, Entries: slices.Clone(v.data.Entries)}, "Changed settings")
}
