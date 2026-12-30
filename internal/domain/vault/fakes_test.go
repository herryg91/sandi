package vault_test

import (
	"bytes"
	"cmp"
	"context"
	"errors"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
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
	// The file's format, zero for the typed one; checkErr and check describe the next CheckSave.
	format   vault.Format
	checkErr error
	checks   int
	over     bool
	copies   []vault.Location
	reveals  []vault.SecretField
	// onSave, if set, runs inside Save before it asks for authorization.
	onSave func(vault.SaveOperation)
	// inOpen, if set, is closed when Open starts, which then waits for gate: a key derivation in progress.
	inOpen, gate chan struct{}
	// The files a picker can choose, what runs while one is read, and the downloads.
	files      map[vault.Location][]byte
	stageErr   error
	onStage    func()
	downloads  []vault.DownloadOperation
	onDownload func(vault.DownloadOperation) error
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
func (f *fakeRepo) CheckSave(_ context.Context, v vault.Vault, over bool) (vault.SaveCheck, error) {
	f.checks++
	f.over = over
	source := cmp.Or(f.format, vault.FormatTyped)
	check := vault.SaveCheck{Source: source, Target: source}
	for _, e := range v.Entries {
		if e.Kind != vault.KindLogin {
			check.Target = vault.FormatTyped
		}
	}
	return check, f.checkErr
}
func (f *fakeRepo) Save(_ context.Context, op vault.SaveOperation) (vault.Location, error) {
	if f.onSave != nil {
		f.onSave(op)
	}
	if !op.Authorize() {
		return "", context.Canceled
	}
	if f.saveErr != nil {
		return "", f.saveErr
	}
	if f.over {
		f.savedOver = append(f.savedOver, op.Vault)
	} else {
		f.saved = append(f.saved, op.Vault)
	}
	f.disk = op.Vault
	var kept vault.Location
	if op.Check.Target > op.Check.Source {
		kept = "file:///tmp/pwd.sandi.pre-v2.bak"
	}
	f.format = op.Check.Target
	return kept, nil
}
func (f *fakeRepo) SaveCopy(context.Context, vault.SaveOperation) (vault.Location, error) {
	return f.copyLoc, nil
}
func (f *fakeRepo) SaveAsCopy(_ context.Context, op vault.SaveOperation, to vault.Location) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	f.copies = append(f.copies, to)
	f.disk = op.Vault
	return nil
}
func (f *fakeRepo) Reload(context.Context) (vault.Vault, error) { return f.disk, nil }
func (f *fakeRepo) Seal(o vault.SecretOwner, plain []byte) (vault.Secret, error) {
	if len(plain) == 0 {
		return nil, nil
	}
	return append(owner(o), plain...), nil
}
func (f *fakeRepo) Reveal(o vault.SecretOwner, s vault.Secret) ([]byte, error) {
	f.reveals = append(f.reveals, o.Field)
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

func (f *fakeRepo) StageFile(_ context.Context, id vault.EntryID, source vault.Location) (vault.StagedFile, error) {
	if f.onStage != nil {
		f.onStage()
	}
	if f.stageErr != nil {
		return vault.StagedFile{}, f.stageErr
	}
	data := f.files[source]
	name, _ := f.Seal(vault.SecretOwner{Entry: id, Field: vault.SecretFilename}, []byte(source))
	body, _ := f.Seal(vault.SecretOwner{Entry: id, Field: vault.SecretFile}, data)
	return vault.StagedFile{Name: string(source), Size: len(data), SealedName: name, SealedFile: body}, nil
}

func (f *fakeRepo) VerifyMaster(m []byte) error {
	if string(m) != master {
		return apperror.New(apperror.DownloadPasswordInvalid, "")
	}
	return nil
}

func (f *fakeRepo) SuggestName(e vault.Entry) (string, error) {
	name, err := f.Reveal(vault.SecretOwner{Entry: e.ID, Field: vault.SecretFilename}, e.FileName)
	return string(name), err
}

func (f *fakeRepo) Download(_ context.Context, op vault.DownloadOperation) error {
	f.downloads = append(f.downloads, op)
	if f.onDownload != nil {
		return f.onDownload(op)
	}
	if !op.Authorize() {
		return context.Canceled
	}
	return nil
}
