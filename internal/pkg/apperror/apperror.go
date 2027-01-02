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
	VaultFolderUnavailable        Code = "VAULT_FOLDER_UNAVAILABLE"
	VaultCreateUnsupported        Code = "VAULT_CREATE_UNSUPPORTED"
	VaultCreateFailed             Code = "VAULT_CREATE_FAILED"
	VaultCreateUnconfirmed        Code = "VAULT_CREATE_UNCONFIRMED"
	VaultNoWritePermission        Code = "VAULT_NO_WRITE_PERMISSION"
	VaultFolderNotLocal           Code = "VAULT_FOLDER_NOT_LOCAL"
	VaultChangedOnDisk            Code = "VAULT_CHANGED_ON_DISK"
	VaultSaveFailed               Code = "VAULT_SAVE_FAILED"
	VaultLocked                   Code = "VAULT_LOCKED"
	MasterPasswordWeak            Code = "MASTER_PASSWORD_WEAK"
	MasterPasswordMismatch        Code = "MASTER_PASSWORD_MISMATCH"
	MasterPasswordNotAcknowledged Code = "MASTER_PASSWORD_NOT_ACKNOWLEDGED"
	ItemTitleRequired             Code = "ENTRY_TITLE_REQUIRED"
	ItemFieldTooLong              Code = "ENTRY_FIELD_TOO_LONG"
	ItemNotFound                  Code = "ENTRY_NOT_FOUND"
	GeneratorNoCharset            Code = "GENERATOR_NO_CHARSET"
	GeneratorLengthRange          Code = "GENERATOR_LENGTH_RANGE"
	SettingsOutOfRange            Code = "SETTINGS_OUT_OF_RANGE"
	ClipboardUnavailable          Code = "CLIPBOARD_UNAVAILABLE"

	ItemKindInvalid          Code = "ENTRY_KIND_INVALID"
	ItemSecretRequired       Code = "ENTRY_SECRET_REQUIRED"
	ItemSecretTooLarge       Code = "ENTRY_SECRET_TOO_LARGE"
	ItemFileUnreadable       Code = "ENTRY_FILE_UNREADABLE"
	FolderNameInvalid        Code = "FOLDER_NAME_INVALID"
	FolderNameReserved       Code = "FOLDER_NAME_RESERVED"
	FolderExists             Code = "FOLDER_EXISTS"
	FolderNotFound           Code = "FOLDER_NOT_FOUND"
	FolderLimit              Code = "FOLDER_LIMIT"
	MergeNotesTooLong        Code = "MERGE_NOTES_TOO_LONG"
	MergeSelectionInvalid    Code = "MERGE_SELECTION_INVALID"
	CredentialNotFound       Code = "CREDENTIAL_NOT_FOUND"
	ItemOrderInvalid         Code = "ITEM_ORDER_INVALID"
	CredentialNameRequired   Code = "CREDENTIAL_NAME_REQUIRED"
	ItemURLInvalid           Code = "ITEM_URL_INVALID"
	ItemCredentialsFull      Code = "ITEM_CREDENTIALS_FULL"
	ItemCredentialRequired   Code = "ITEM_CREDENTIAL_REQUIRED"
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
	VaultFolderUnavailable:        "This folder is unavailable. Choose another folder.",
	VaultCreateUnsupported:        "This folder can’t safely create a vault. Choose another folder.",
	VaultCreateFailed:             "Could not create the vault. Check the folder and available space.",
	VaultCreateUnconfirmed:        "The file may have been created. Check the selected folder before trying again.",
	VaultNoWritePermission:        "Can't save: Sandi has no permission to write to this folder",
	VaultFolderNotLocal:           "On Android, Sandi saves to this device only. Choose a folder on the device, then copy the file to Google Drive or Dropbox yourself.",
	VaultChangedOnDisk:            "This vault was changed on another device",
	VaultSaveFailed:               "Could not save the vault. Your change is kept until the vault locks",
	VaultLocked:                   "The vault is locked",
	MasterPasswordWeak:            "Master password is too weak",
	MasterPasswordMismatch:        "Passwords do not match",
	MasterPasswordNotAcknowledged: "Tick the box to confirm you understand the master password cannot be recovered",
	ItemTitleRequired:             "Title is required",
	ItemFieldTooLong:              "A field is too long",
	ItemNotFound:                  "This item no longer exists",
	GeneratorNoCharset:            "Choose at least one character type",
	GeneratorLengthRange:          "Length must be between 8 and 128",
	SettingsOutOfRange:            "A setting is out of range",
	ClipboardUnavailable:          "Could not use the clipboard",

	ItemKindInvalid:          "This action does not apply to this type of item",
	ItemSecretRequired:       "Add the content to save",
	ItemSecretTooLarge:       "The content is over the size limit",
	ItemFileUnreadable:       "Could not read the whole file. Choose another file on this device",
	FolderNameInvalid:        "Enter a name of 1 to 50 characters",
	FolderNameReserved:       "The name is reserved",
	FolderExists:             "A folder already uses that name",
	FolderNotFound:           "This folder no longer exists",
	FolderLimit:              "The vault can hold at most 100 folders",
	MergeNotesTooLong:        "The joined notes would be too long. Shorten them first.",
	MergeSelectionInvalid:    "Select at least two items and choose which one to keep",
	CredentialNotFound:       "This credential no longer exists",
	ItemOrderInvalid:         "The order must include each credential once",
	CredentialNameRequired:   "Give the credential a name",
	ItemURLInvalid:           "Start with http:// or https://, or leave it empty",
	ItemCredentialsFull:      "An item can hold at most 20 credentials",
	ItemCredentialRequired:   "An item needs at least one credential",
	VaultCapacityExceeded:    "The vault would be larger than 64 MB. Remove or shorten an item, then save again",
	VaultUnsafeStorage:       "This location doesn't support safe vault saves. Your original vault is unchanged. Choose another folder",
	VaultUpgradeBackupFailed: "Could not keep a copy of the old vault, so it was not upgraded. Your original vault is unchanged",
	DownloadPasswordInvalid:  "Wrong master password. Nothing was downloaded",
	DownloadTargetInvalid:    "This name or folder can't be used. Start the download again with another one",
	DownloadExists:           "A file with this name already exists and was not changed. Start the download again with another name",
	DownloadFailed:           "The download failed and left no file. Check the space and permissions, then start again",
	DownloadUncertain:        "A file may remain. Check the destination before trying again.",
}

// Error is a user-visible error. Msg never holds a path, a title or a secret.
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
