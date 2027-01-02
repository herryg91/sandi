// Package vault_repository stores the vault in its one encrypted file; it holds the session while the vault is unlocked.
package vault_repository

import (
	"sync"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/filestore"
	"github.com/herryg91/sandi/internal/pkg/memseal"
)

// The sealed master password's owner; item and credential owners are 16 bytes or longer, so they never collide with it.
var ownerMaster = []byte("master")

type repository struct {
	// io is held by an operation while it works on vault files, mu only while it uses the session:
	// Lock waits for mu, so never for a slow folder. Take io first.
	io    sync.Mutex
	mu    sync.Mutex
	store filestore.Store
	files filestore.Transfer
	// The session (research R5, R6, R9): nil box means no vault is open.
	session
	box    *memseal.Box
	master []byte
}

// session is the open vault's file, as last read or written.
type session struct {
	loc         vault.Location
	format      vault.Format
	fingerprint [32]byte
	// attempt is the file of a save that failed. It may have reached the folder all the same, and is
	// then this session's own, not another device's change.
	attempt [32]byte
}

// New takes the store of vault files and the transfer of the ordinary files that secret files come from and go to.
func New(store filestore.Store, files filestore.Transfer) vault.IRepositoryVault {
	return &repository{store: store, files: files}
}

// wireField is one length-prefixed field of a record; the encoder and the decoder walk the same list.
type wireField struct {
	// prefix is the size of the length, 2 or 4 bytes.
	prefix int
	// text or secret is where the value lives; owner names the secret.
	text   *string
	secret *vault.Secret
	owner  vault.SecretField
	// min and max count bytes; chars, if set, also limits the characters.
	min, max int64
	chars    int
	// opaque values need no valid UTF-8; a leaf is a file name without a path.
	opaque, leaf bool
}
