package vault_repository_test

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"testing"
	"time"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/domain/vault/repository/vault_repository"
	"github.com/herryg91/sandi/internal/pkg/apperror"
	"github.com/herryg91/sandi/internal/pkg/cryptobox"
	"github.com/herryg91/sandi/internal/pkg/filestore"
)

// openFile writes data as a vault file and opens it with pw in a fresh repository.
func openFile(t *testing.T, data []byte, pw string) (vault.Vault, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "x.sandi")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	repo := vault_repository.New(filestore.Desktop{}, filestore.Files{})
	defer repo.Close()
	return repo.Open(ctx, vault.Location(filestore.FileURI(path)), []byte(pw))
}

// T10: one flipped bit anywhere in the header, and at sampled ciphertext and tag bytes, opens nothing.
// The magic and the version keep their own codes (VAULT_NOT_SANDI, VAULT_NEWER_VERSION); the rest are damaged.
func TestTamper_BitFlips(t *testing.T) {
	_, _, dir := newVault(t)
	good := readFile(t, filepath.Join(dir, "pwd.sandi"))
	offsets := []int{}
	for i := range 80 {
		offsets = append(offsets, i)
	}
	for i := 80; i < len(good)-16; i += (len(good) - 96) / 16 {
		offsets = append(offsets, i)
	}
	for i := len(good) - 16; i < len(good); i++ {
		offsets = append(offsets, i)
	}
	for _, off := range offsets {
		f := bytes.Clone(good)
		f[off] ^= 1 << (off % 8)
		v, err := openFile(t, f, master)
		want := []apperror.Code{apperror.VaultWrongPasswordOrDamaged}
		switch {
		case off < 8:
			want = []apperror.Code{apperror.VaultNotSandi}
		case off < 10:
			want = append(want, apperror.VaultNewerVersion)
		}
		if len(v.Entries) != 0 || err == nil || !slices.ContainsFunc(want, func(c apperror.Code) bool { return apperror.Is(err, c) }) {
			t.Errorf("flip at %d: %v", off, err)
		}
	}
}

// T11: a file cut at any length never panics and never opens.
func TestTamper_Truncate(t *testing.T) {
	_, _, dir := newVault(t)
	good := readFile(t, filepath.Join(dir, "pwd.sandi"))
	for n := range len(good) {
		_, err := openFile(t, good[:n], master)
		if !apperror.Is(err, apperror.VaultNotSandi) && !apperror.Is(err, apperror.VaultWrongPasswordOrDamaged) {
			t.Fatalf("cut at %d: %v", n, err)
		}
	}
}

// T12: bytes appended to the end make the file damaged.
func TestTamper_Append(t *testing.T) {
	_, _, dir := newVault(t)
	good := readFile(t, filepath.Join(dir, "pwd.sandi"))
	if _, err := openFile(t, append(bytes.Clone(good), 0), master); !apperror.Is(err, apperror.VaultWrongPasswordOrDamaged) {
		t.Errorf("appended: %v", err)
	}
}

// T15: a newer version is refused and the file is not changed.
func TestTamper_NewerVersionUntouched(t *testing.T) {
	repo, loc, dir := newVault(t)
	path := filepath.Join(dir, "pwd.sandi")
	f := readFile(t, path)
	binary.BigEndian.PutUint16(f[8:], 3)
	if err := os.WriteFile(path, f, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Inspect(ctx, loc); !apperror.Is(err, apperror.VaultNewerVersion) {
		t.Errorf("inspect: %v", err)
	}
	if _, err := repo.Open(ctx, loc, []byte(master)); !apperror.Is(err, apperror.VaultNewerVersion) {
		t.Errorf("open: %v", err)
	}
	if !bytes.Equal(readFile(t, path), f) {
		t.Error("the file changed")
	}
}

// T16: header from vault A with the ciphertext of vault B, same password, is damaged.
func TestTamper_Splice(t *testing.T) {
	_, _, dirA := newVault(t)
	_, _, dirB := newVault(t)
	a := readFile(t, filepath.Join(dirA, "pwd.sandi"))
	b := readFile(t, filepath.Join(dirB, "pwd.sandi"))
	if _, err := openFile(t, append(bytes.Clone(a[:80]), b[80:]...), master); !apperror.Is(err, apperror.VaultWrongPasswordOrDamaged) {
		t.Errorf("splice: %v", err)
	}
}

// timingRounds is how many rounds the timing test runs: a multiple of three, so each case runs as
// often in each place of a round, and odd, so the median is one round's value.
const timingRounds = 15

// T04 and T17: a wrong password and a tampered file give the same code and message, and cost a full KDF run.
// The cost is processor time: other packages' tests run on the same machine and stretch the clock's.
// The three cases run in turn, round by round, and the test compares the median of each round's
// ratios: a CI runner that slows down for a while slows a whole round alike, and one lucky or
// unlucky run does not decide the result. The order turns each round, because a run's place in
// the round changes its time by a few percent; each run starts with the memory handed back to the
// system, so none of them reuses pages the previous Argon2 run left mapped.
func TestTamper_SameErrorSameTime(t *testing.T) {
	_, _, dir := newVault(t)
	good := readFile(t, filepath.Join(dir, "pwd.sandi"))
	tampered := bytes.Clone(good)
	tampered[len(tampered)-20] ^= 1
	tamperedPath := filepath.Join(t.TempDir(), "x.sandi")
	if err := os.WriteFile(tamperedPath, tampered, 0o600); err != nil {
		t.Fatal(err)
	}
	open := func(path, pw string) error {
		repo := vault_repository.New(filestore.Desktop{}, filestore.Files{})
		defer repo.Close()
		_, err := repo.Open(ctx, vault.Location(filestore.FileURI(path)), []byte(pw))
		return err
	}
	var errWrong, errDamaged error
	cases := []func(){
		// The right password's cost up to decryption: the KDF and the AEAD, not the decoding that only a right one reaches.
		func() {
			if _, err := cryptobox.Open(good, []byte(master), nil); err != nil {
				t.Fatal(err)
			}
		},
		func() { errWrong = open(filepath.Join(dir, "pwd.sandi"), "wrong-"+master) },
		func() { errDamaged = open(tamperedPath, master) },
	}
	var early, apart []float64 // per round: wrong/right (T04) and wrong/tampered (T17)
	for round := range timingRounds {
		var took [3]time.Duration // right, wrong, tampered
		for i := range cases {
			c := (round + i) % len(cases)
			debug.FreeOSMemory()
			start := cpuTime(t)
			cases[c]()
			took[c] = cpuTime(t) - start
		}
		early = append(early, float64(took[1])/float64(took[0]))
		apart = append(apart, float64(took[1])/float64(took[2]))
	}
	if !apperror.Is(errWrong, apperror.VaultWrongPasswordOrDamaged) || errDamaged == nil || errWrong.Error() != errDamaged.Error() {
		t.Errorf("different errors: %v / %v", errWrong, errDamaged)
	}
	if r := median(early); r < 0.9 {
		t.Errorf("T04: a wrong password took %.2f of a right one's time: rejected early", r)
	}
	if r := median(apart); r < 0.9 || r > 1.1 {
		t.Errorf("T17: a wrong password took %.2f of a tampered file's time", r)
	}
	t.Logf("median ratios: wrong/right %.3f, wrong/tampered %.3f", median(early), median(apart))
}

// median is the middle value of xs.
func median(xs []float64) float64 {
	xs = slices.Clone(xs)
	slices.Sort(xs)
	return xs[len(xs)/2]
}

// T21: a vault made with someone else's password at the same place fails with the usual message.
func TestReplace_ForeignVault(t *testing.T) {
	dir := t.TempDir()
	loc := vault.Location(filestore.FileURI(filepath.Join(dir, "pwd.sandi")))
	attacker := vault_repository.New(filestore.Desktop{}, filestore.Files{})
	if err := attacker.Create(ctx, loc, []byte("attacker-test-only-password"), vault.Vault{Settings: vault.DefaultSettings}); err != nil {
		t.Fatal(err)
	}
	attacker.Close()
	repo := vault_repository.New(filestore.Desktop{}, filestore.Files{})
	if _, err := repo.Open(ctx, loc, []byte(master)); !apperror.Is(err, apperror.VaultWrongPasswordOrDamaged) {
		t.Errorf("foreign vault: %v", err)
	}
}

// T22, a known limit (research R20): an older genuine copy put back in place opens without a warning.
func TestReplace_RollbackKnownLimit(t *testing.T) {
	repo, loc, dir := newVault(t)
	path := filepath.Join(dir, "pwd.sandi")
	old := readFile(t, path)
	if err := save(repo, vault.Vault{Settings: vault.DefaultSettings}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, old, 0o600); err != nil {
		t.Fatal(err)
	}
	v, err := repo.Open(ctx, loc, []byte(master))
	if err != nil || len(v.Entries) != 1 {
		t.Errorf("the rolled-back copy: %d entries, %v; if this now warns, update T22 and research R20", len(v.Entries), err)
	}
}

func TestInspect(t *testing.T) {
	repo, loc, dir := newVault(t)
	if name, err := repo.Inspect(ctx, loc); err != nil || name != "pwd.sandi" {
		t.Errorf("inspect: %q %v", name, err)
	}
	notVault := filepath.Join(dir, "notes.txt")
	_ = os.WriteFile(notVault, []byte("just some text, long enough to be a file"), 0o600)
	cases := map[string]apperror.Code{
		filestore.FileURI(notVault):                         apperror.VaultNotSandi,
		filestore.FileURI(filepath.Join(dir, "missing.op")): apperror.VaultNotFound,
		filestore.FileURI(dir):                              apperror.VaultUnreadable,
	}
	for l, want := range cases {
		if _, err := repo.Inspect(ctx, vault.Location(l)); !apperror.Is(err, want) {
			t.Errorf("%s: %v, want %s", filepath.Base(l), err, want)
		}
	}
}
