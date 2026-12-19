package vault_test

import (
	"bytes"
	"context"
	"errors"

	"github.com/herryg91/sandi/internal/domain/vault"
)

// fakeRepo seals by prefixing the owner, so a wrong owner is caught without crypto.
type fakeRepo struct {
	backup    func(vault.BackupOperation) (vault.Location, error)
	saved     []vault.Vault
	saveErr   error
	disk      vault.Vault
	openErr   error
	closed    int
	nextID    byte
	copyLoc   vault.Location
	savedOver []vault.Vault
	// inOpen, if set, is closed when Open starts, which then waits for gate: a key derivation in progress.
	inOpen, gate chan struct{}
}

func owner(o vault.SecretOwner) []byte { return append(o.Entry[:], o.Field...) }

func (f *fakeRepo) Inspect(context.Context, vault.Location) (string, error) {
	return "pwd.sandi", f.openErr
}
func (f *fakeRepo) Create(_ context.Context, _ vault.Location, _ []byte, v vault.Vault) error {
	f.disk = v
	return nil
}
func (f *fakeRepo) Open(context.Context, vault.Location, []byte) (vault.Vault, error) {
	if f.inOpen != nil {
		close(f.inOpen)
		<-f.gate
	}
	return f.disk, f.openErr
}
func (f *fakeRepo) Save(_ context.Context, v vault.Vault) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	f.saved = append(f.saved, v)
	f.disk = v
	return nil
}
func (f *fakeRepo) SaveOver(_ context.Context, v vault.Vault) error {
	f.savedOver = append(f.savedOver, v)
	f.disk = v
	return nil
}
func (f *fakeRepo) SaveCopy(context.Context, vault.Vault) (vault.Location, error) {
	return f.copyLoc, nil
}
func (f *fakeRepo) Reload(context.Context) (vault.Vault, error) { return f.disk, nil }
func (f *fakeRepo) Seal(o vault.SecretOwner, plain []byte) (vault.Secret, error) {
	if len(plain) == 0 {
		return nil, nil
	}
	return append(owner(o), plain...), nil
}
func (f *fakeRepo) Reveal(o vault.SecretOwner, s vault.Secret) ([]byte, error) {
	if len(s) == 0 {
		return []byte{}, nil
	}
	if !bytes.HasPrefix(s, owner(o)) {
		return nil, errors.New("wrong owner")
	}
	return bytes.Clone(s[len(owner(o)):]), nil
}
func (f *fakeRepo) NewEntryID() (vault.EntryID, error) {
	f.nextID++
	return vault.EntryID{f.nextID}, nil
}
func (f *fakeRepo) Close() { f.closed++ }

func (f *fakeRepo) Backup(_ context.Context, op vault.BackupOperation) (vault.Location, error) {
	return f.backup(op)
}
