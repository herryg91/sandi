// Package apperror holds every error a user can see: a stable code and its plain message (contracts/errors.md).
package apperror

import "errors"

type Code string

const (
	BackupUnsaved           Code = "BACKUP_UNSAVED"
	BackupConflict          Code = "BACKUP_CONFLICT"
	BackupSourceChanged     Code = "BACKUP_SOURCE_CHANGED"
	BackupFolderUnsupported Code = "BACKUP_FOLDER_UNSUPPORTED"
	BackupSaveFailed        Code = "BACKUP_SAVE_FAILED"
	BackupUnconfirmed       Code = "BACKUP_UNCONFIRMED"
	BackupShareUnavailable  Code = "BACKUP_SHARE_UNAVAILABLE"

	VaultNotSandi                 Code = "VAULT_NOT_SANDI"
	VaultWrongPasswordOrDamaged   Code = "VAULT_WRONG_PASSWORD_OR_DAMAGED"
	VaultNewerVersion             Code = "VAULT_NEWER_VERSION"
	VaultNotFound                 Code = "VAULT_NOT_FOUND"
	VaultUnreadable               Code = "VAULT_UNREADABLE"
	VaultExists                   Code = "VAULT_EXISTS"
	VaultNoWritePermission        Code = "VAULT_NO_WRITE_PERMISSION"
	VaultFolderNotLocal           Code = "VAULT_FOLDER_NOT_LOCAL"
	VaultChangedOnDisk            Code = "VAULT_CHANGED_ON_DISK"
	VaultSaveFailed               Code = "VAULT_SAVE_FAILED"
	VaultLocked                   Code = "VAULT_LOCKED"
	MasterPasswordWeak            Code = "MASTER_PASSWORD_WEAK"
	MasterPasswordMismatch        Code = "MASTER_PASSWORD_MISMATCH"
	MasterPasswordNotAcknowledged Code = "MASTER_PASSWORD_NOT_ACKNOWLEDGED"
	EntryTitleRequired            Code = "ENTRY_TITLE_REQUIRED"
	EntryFieldTooLong             Code = "ENTRY_FIELD_TOO_LONG"
	EntryNotFound                 Code = "ENTRY_NOT_FOUND"
	GeneratorNoCharset            Code = "GENERATOR_NO_CHARSET"
	GeneratorLengthRange          Code = "GENERATOR_LENGTH_RANGE"
	SettingsOutOfRange            Code = "SETTINGS_OUT_OF_RANGE"
	ClipboardUnavailable          Code = "CLIPBOARD_UNAVAILABLE"
)

// Messages is the text shown for each code; a message with a placeholder is completed by New's msg.
var Messages = map[Code]string{
	BackupUnsaved:           "Save or discard pending edits first.",
	BackupConflict:          "Resolve the pending vault conflict first.",
	BackupSourceChanged:     "The vault file changed. Check the file and reopen it before trying again.",
	BackupFolderUnsupported: "This folder cannot safely create a new backup. Choose another local folder.",
	BackupSaveFailed:        "Could not save the backup. Check space and permissions or choose another folder.",
	BackupUnconfirmed:       "Could not confirm the backup. Check the destination before retrying.",
	BackupShareUnavailable:  "Could not open Android Share. Try again or use Save to device.",

	VaultNotSandi:                 "This file is not a Sandi vault",
	VaultWrongPasswordOrDamaged:   "Wrong master password or damaged vault file",
	VaultNewerVersion:             "This vault needs a newer version of Sandi",
	VaultNotFound:                 "Vault file not found",
	VaultUnreadable:               "Could not read the vault file",
	VaultExists:                   "A file with this name already exists. Choose another name",
	VaultNoWritePermission:        "Can't save: Sandi has no permission to write to this folder",
	VaultFolderNotLocal:           "On Android, Sandi saves to this device only. Choose a folder on the device, then copy the file to Google Drive or Dropbox yourself.",
	VaultChangedOnDisk:            "This vault was changed on another device",
	VaultSaveFailed:               "Could not save the vault. Your change is kept until the vault locks",
	VaultLocked:                   "The vault is locked",
	MasterPasswordWeak:            "Master password is too weak",
	MasterPasswordMismatch:        "Passwords do not match",
	MasterPasswordNotAcknowledged: "Tick the box to confirm you understand the master password cannot be recovered",
	EntryTitleRequired:            "Title is required",
	EntryFieldTooLong:             "A field is too long",
	EntryNotFound:                 "This entry no longer exists",
	GeneratorNoCharset:            "Choose at least one character type",
	GeneratorLengthRange:          "Length must be between 8 and 128",
	SettingsOutOfRange:            "A setting is out of range",
	ClipboardUnavailable:          "Could not use the clipboard",
}

// Error is a user-visible error. Msg never holds a path, an entry title or a secret.
type Error struct {
	Code Code
	Msg  string
}

func (e *Error) Error() string { return string(e.Code) + ": " + e.Msg }

// New returns an Error with msg, or the code's standard message when msg is empty.
func New(code Code, msg string) *Error {
	if msg == "" {
		msg = Messages[code]
	}
	return &Error{Code: code, Msg: msg}
}

// Is reports whether err is an apperror with this code.
func Is(err error, code Code) bool {
	var e *Error
	return errors.As(err, &e) && e.Code == code
}
