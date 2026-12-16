// Package vault_repository stores the vault in its one encrypted file; it holds the session while the vault is unlocked.
package vault_repository

import (
	"sync"

	"github.com/herryg91/onepass/internal/domain/vault"
	"github.com/herryg91/onepass/internal/pkg/filestore"
	"github.com/herryg91/onepass/internal/pkg/memseal"
)

// The sealed master password's owner; entry owners are 16 bytes or longer, so they never collide with it.
var ownerMaster = []byte("master")

type repository struct {
	mu    sync.Mutex
	store filestore.Store
	// The session (research R5, R6, R9): nil box means no vault is open.
	loc         vault.Location
	box         *memseal.Box
	master      []byte
	fingerprint [32]byte
}

func New(store filestore.Store) vault.IRepositoryVault {
	return &repository{store: store}
}
