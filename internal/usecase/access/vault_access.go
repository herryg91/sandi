package access

import (
	"context"
	"time"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/strength"
)

func (u *usecase) Start(ctx context.Context) (StartView, error) {
	last, ok := u.pref.LastVault()
	if !ok {
		return StartView{}, nil
	}
	loc := vault.Location(last)
	name, err := u.vault.Inspect(ctx, loc)
	if apperror.Is(err, apperror.VaultNotFound) {
		return StartView{LastVault: &loc, Missing: true}, nil
	}
	if err != nil {
		return StartView{LastVault: &loc}, err
	}
	return StartView{LastVault: &loc, Name: name}, nil
}

func (u *usecase) MasterPasswordStrength(master []byte) strength.Result {
	return strength.Estimate(master)
}

func (u *usecase) CreateVault(ctx context.Context, in CreateVaultInput) error {
	if err := u.vault.Create(ctx, in.Location, in.Master, in.Confirm, in.Acknowledged); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return u.pref.SetLastVault(string(in.Location))
}

func (u *usecase) OpenVault(ctx context.Context, loc vault.Location) (LockView, error) {
	name, err := u.vault.Inspect(ctx, loc)
	if err != nil {
		return LockView{}, err
	}
	return LockView{Location: loc, Name: name}, nil
}

func (u *usecase) Unlock(ctx context.Context, master []byte) error {
	loc := u.vault.Location()
	if loc == "" {
		return apperror.New(apperror.VaultNotFound, "")
	}
	if err := u.vault.Open(ctx, loc, master); err != nil {
		return err
	}
	u.mu.Lock()
	u.backgroundAt = time.Time{}
	u.mu.Unlock()
	return u.pref.SetLastVault(string(loc))
}
