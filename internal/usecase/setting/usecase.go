// Package setting is the business case of shaping how the vault behaves: auto-lock, clipboard and generator defaults.
package setting

import (
	"context"

	"github.com/herryg91/sandi/internal/domain/vault"
)

type IUsecase interface {
	Settings(ctx context.Context) (vault.Settings, error)
	// UpdateSettings checks the ranges and saves at once (FR-025); the outcome is as for an entry.
	UpdateSettings(ctx context.Context, s vault.Settings) (vault.SaveOutcome, error)
}

type usecase struct {
	vault vault.IVault
}

func New(v vault.IVault) IUsecase {
	return &usecase{vault: v}
}
