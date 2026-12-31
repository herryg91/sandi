package vault

import "github.com/herryg91/sandi/internal/pkg/apperror"

var (
	errLocked         = apperror.New(apperror.VaultLocked, "")
	errItemNotFound   = apperror.New(apperror.ItemNotFound, "")
	errMismatch       = apperror.New(apperror.MasterPasswordMismatch, "")
	errNotAcknowledge = apperror.New(apperror.MasterPasswordNotAcknowledged, "")
	errTooManyItems   = apperror.New(apperror.ItemFieldTooLong, "A vault can hold at most 10000 items")
)
