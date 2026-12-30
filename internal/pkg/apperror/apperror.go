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

	EntryKindInvalid         Code = "ENTRY_KIND_INVALID"
	EntrySecretRequired      Code = "ENTRY_SECRET_REQUIRED"
	EntrySecretTooLarge      Code = "ENTRY_SECRET_TOO_LARGE"
	EntryFileUnreadable      Code = "ENTRY_FILE_UNREADABLE"
	VaultCapacityExceeded    Code = "VAULT_CAPACITY_EXCEEDED"
	VaultUnsafeStorage       Code = "VAULT_UNSAFE_STORAGE"
	VaultUpgradeBackupFailed Code = "VAULT_UPGRADE_BACKUP_FAILED"
	DownloadPasswordInvalid  Code = "DOWNLOAD_PASSWORD_INVALID"
	DownloadTargetInvalid    Code = "DOWNLOAD_TARGET_INVALID"
	DownloadExists           Code = "DOWNLOAD_EXISTS"
	DownloadFailed           Code = "DOWNLOAD_FAILED"
	DownloadUncertain        Code = "DOWNLOAD_UNCERTAIN"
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

	EntryKindInvalid:         "This action does not apply to this type of entry",
	EntrySecretRequired:      "Add the content to save",
	EntrySecretTooLarge:      "The content is over the size limit",
	EntryFileUnreadable:      "Could not read the whole file. Choose another file on this device",
	VaultCapacityExceeded:    "The vault would be larger than 64 MB. Remove or shorten an entry, then save again",
	VaultUnsafeStorage:       "This location doesn't support safe vault saves. Your original vault is unchanged. Choose another folder",
	VaultUpgradeBackupFailed: "Could not keep a copy of the old vault, so it was not upgraded. Your original vault is unchanged",
	DownloadPasswordInvalid:  "Wrong master password. Nothing was downloaded",
	DownloadTargetInvalid:    "This name or folder can't be used. Start the download again with another one",
	DownloadExists:           "A file with this name already exists and was not changed. Start the download again with another name",
	DownloadFailed:           "The download failed and left no file. Check the space and permissions, then start again",
	DownloadUncertain:        "A file may remain. Check the destination before trying again.",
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
