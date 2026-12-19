package backup

import (
	"context"

	"github.com/herryg91/sandi/internal/domain/vault"
)

type IUsecase interface {
	BeginLocal(context.Context, bool) (vault.BackupRequest, error)
	SaveLocal(context.Context, uint64, vault.Location) (vault.Location, error)
	Cancel(uint64)
	Share(context.Context, bool) error
}

type usecase struct {
	vault vault.IVault
}

func New(v vault.IVault) IUsecase { return &usecase{vault: v} }
