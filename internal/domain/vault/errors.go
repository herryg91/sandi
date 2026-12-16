package vault

import "github.com/herryg91/onepass/internal/pkg/apperror"

var (
	errLocked         = apperror.New(apperror.VaultLocked, "")
	errEntryNotFound  = apperror.New(apperror.EntryNotFound, "")
	errMismatch       = apperror.New(apperror.MasterPasswordMismatch, "")
	errNotAcknowledge = apperror.New(apperror.MasterPasswordNotAcknowledged, "")
	errTooManyEntries = apperror.New(apperror.EntryFieldTooLong, "A vault can hold at most 10000 entries")
)
