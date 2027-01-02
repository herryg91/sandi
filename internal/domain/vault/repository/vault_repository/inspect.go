package vault_repository

import (
	"context"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/cryptobox"
)

// Inspect checks the header only (no KDF) and returns the file's display name.
func (r *repository) Inspect(_ context.Context, loc vault.Location) (string, error) {
	// A read can finish an interrupted save, so it must not meet one that is still running.
	r.io.Lock()
	defer r.io.Unlock()
	file, err := r.store.Read(string(loc), cryptobox.MaxFileSize)
	if err != nil {
		return "", err
	}
	if _, err := cryptobox.ReadHeader(file); err != nil {
		return "", err
	}
	return r.store.Name(string(loc)), nil
}
