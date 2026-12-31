// Package tidy groups the actions that organize items in a vault.
package tidy

import (
	"context"

	"github.com/herryg91/sandi/internal/domain/vault"
)

type IUsecase interface {
	AddFolder(context.Context, string) (vault.SaveOutcome, error)
	RenameFolder(context.Context, vault.ID, string) (vault.SaveOutcome, error)
	DeleteFolder(context.Context, vault.ID, bool) (vault.SaveOutcome, error)
	MoveItems(context.Context, []vault.ID, vault.FolderChoice) (vault.SaveOutcome, error)
	PlanMerge(context.Context, vault.ID, []vault.ID) (vault.MergePlan, error)
	MergeItems(context.Context, vault.ID, []vault.ID) (vault.SaveOutcome, error)
}

type usecase struct{ vault vault.IVault }

func New(v vault.IVault) IUsecase { return &usecase{vault: v} }
