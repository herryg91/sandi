package vault_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
)

const master = "test-only-not-a-real-password"

var ctx = context.Background()

// unlocked returns a new vault in the Unlocked state over a fake repository.
func unlocked(t *testing.T) (vault.IVault, *fakeRepo) {
	t.Helper()
	repo := &fakeRepo{}
	v := vault.New(repo)
	if err := v.Create(ctx, "file:///tmp/pwd.sandi", []byte(master), []byte(master), true); err != nil {
		t.Fatal(err)
	}
	return v, repo
}

func TestCreate_MasterPasswordRules(t *testing.T) {
	cases := []struct {
		name            string
		master, confirm string
		ack             bool
		want            apperror.Code
	}{
		{"mismatch", master, master + "x", true, apperror.MasterPasswordMismatch},
		{"weak", "abc123", "abc123", true, apperror.MasterPasswordWeak},
		{"not acknowledged", master, master, false, apperror.MasterPasswordNotAcknowledged},
	}
	for _, c := range cases {
		v := vault.New(&fakeRepo{})
		err := v.Create(ctx, "file:///tmp/x.sandi", []byte(c.master), []byte(c.confirm), c.ack)
		if !apperror.Is(err, c.want) {
			t.Errorf("%s: %v, want %s", c.name, err, c.want)
		}
		if v.State() != vault.StateNoVault {
			t.Errorf("%s: state %s after a refused create", c.name, v.State())
		}
	}
	v, repo := unlocked(t)
	if v.State() != vault.StateUnlocked || repo.disk.Settings != vault.DefaultSettings {
		t.Errorf("after create: state %s, settings %+v", v.State(), repo.disk.Settings)
	}
}

type cancellableCreationRepository struct {
	vault.IRepositoryVault
	cancel context.CancelFunc
	wrote  bool
	closed bool
}

func (r *cancellableCreationRepository) Create(context.Context, vault.Location, []byte, vault.Vault) error {
	r.wrote = true
	r.cancel()
	return nil
}

func (r *cancellableCreationRepository) Close() { r.closed = true }

func TestCreate_CancelledSession(t *testing.T) {
	for _, beforeWrite := range []bool{true, false} {
		name := "during write"
		if beforeWrite {
			name = "before write"
		}
		t.Run(name, func(t *testing.T) {
			request, cancel := context.WithCancel(ctx)
			defer cancel()
			repo := &cancellableCreationRepository{cancel: cancel}
			v := vault.New(repo)
			if beforeWrite {
				cancel()
			}
			err := v.Create(request, "file:///tmp/test.sandi", []byte(master), []byte(master), true)
			if err == nil || v.State() != vault.StateNoVault || repo.wrote == beforeWrite || repo.closed != repo.wrote {
				t.Fatalf("create: %v, state: %s, wrote: %v, closed: %v", err, v.State(), repo.wrote, repo.closed)
			}
		})
	}
}

func TestAddItem_Rules(t *testing.T) {
	cases := []struct {
		name string
		in   vault.ItemInput
		want apperror.Code
	}{
		{"empty title", vault.ItemInput{Title: "   ", Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, Name: "User password"}}}, apperror.ItemTitleRequired},
		{"title 201", vault.ItemInput{Title: strings.Repeat("é", 201), Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, Name: "User password"}}}, apperror.ItemFieldTooLong},
		{"url 2049", vault.ItemInput{Title: "x", URL: strings.Repeat("u", 2049), Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, Name: "User password"}}}, apperror.ItemURLInvalid},
		{"username 201", vault.ItemInput{Title: "x", Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, Username: strings.Repeat("u", 201), Name: "User password"}}}, apperror.ItemFieldTooLong},
		{"password 1025", vault.ItemInput{Title: "x", Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, Password: make([]byte, 1025), Name: "User password"}}}, apperror.ItemFieldTooLong},
		{"notes 10001", vault.ItemInput{Title: "x", Notes: make([]byte, 10001), Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, Name: "User password"}}}, apperror.ItemFieldTooLong},
	}
	for _, c := range cases {
		v, repo := unlocked(t)
		if _, err := v.AddItem(ctx, c.in); !apperror.Is(err, c.want) {
			t.Errorf("%s: %v, want %s", c.name, err, c.want)
		}
		if len(repo.saved) != 0 {
			t.Errorf("%s: saved after a refused entry", c.name)
		}
	}

	v, repo := unlocked(t)
	before := time.Now().UTC()
	out, err := v.AddItem(ctx, vault.ItemInput{Title: "  GitHub ", Notes: []byte("fake note"), Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, Username: "sam@example.com", Password: []byte("fake-pw"), Name: "User password"}}})
	s := out.Item
	if err != nil || s.Title != "GitHub" {
		t.Fatalf("add: %+v %v", s, err)
	}
	e := repo.disk.Items[0]
	if e.CreatedAt.Before(before) || e.UpdatedAt != e.CreatedAt || e.CreatedAt.Location() != time.UTC {
		t.Errorf("timestamps: %v %v", e.CreatedAt, e.UpdatedAt)
	}
	if v.State() != vault.StateUnlocked {
		t.Errorf("state %s after save", v.State())
	}
	pw, err := v.Reveal(s.Credentials[0].ID, vault.SecretPassword)
	if err != nil || string(pw) != "fake-pw" {
		t.Errorf("reveal: %q %v", pw, err)
	}
	notes, err := v.Reveal(s.ID, vault.SecretNotes)
	if err != nil || string(notes) != "fake note" {
		t.Errorf("reveal notes: %q %v", notes, err)
	}
}

func TestSave_FailureKeepsChangeConflictHoldsIt(t *testing.T) {
	v, repo := unlocked(t)
	repo.saveErr = apperror.New(apperror.VaultNoWritePermission, "")
	if _, err := v.AddItem(ctx, vault.ItemInput{Title: "A", Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, Name: "User password"}}}); !apperror.Is(err, apperror.VaultNoWritePermission) {
		t.Fatal(err)
	}
	if got, _ := rowsOf(v.ListItems("", nil)); len(got) != 1 || v.State() != vault.StateUnlocked {
		t.Errorf("after a failed save: %d entries, state %s; the change stays in memory", len(got), v.State())
	}

	// Nothing written, such as a file that could not be read first: the change is dropped, so
	// saving again does not add the entry twice.
	v, repo = unlocked(t)
	repo.saveErr = apperror.New(apperror.VaultUnreadable, "")
	if _, err := v.AddItem(ctx, vault.ItemInput{Title: "A", Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, Name: "User password"}}}); !apperror.Is(err, apperror.VaultUnreadable) {
		t.Fatal(err)
	}
	if got, _ := rowsOf(v.ListItems("", nil)); len(got) != 0 || v.State() != vault.StateUnlocked {
		t.Errorf("after a save that wrote nothing: %d entries, state %s", len(got), v.State())
	}

	v, repo = unlocked(t)
	repo.saveErr = apperror.New(apperror.VaultChangedOnDisk, "")
	if _, err := v.AddItem(ctx, vault.ItemInput{Title: "Mine", Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, Name: "User password"}}}); !apperror.Is(err, apperror.VaultChangedOnDisk) {
		t.Fatal(err)
	}
	if v.State() != vault.StateConflict {
		t.Fatalf("state %s, want Conflict", v.State())
	}
	if _, err := v.AddItem(ctx, vault.ItemInput{Title: "B", Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, Name: "User password"}}}); !apperror.Is(err, apperror.VaultChangedOnDisk) {
		t.Errorf("a change during a conflict: %v", err)
	}
	if got := v.PendingChange(); got != "Added Mine" {
		t.Errorf("pending change %q", got)
	}
	repo.saveErr = nil
	repo.disk = vault.Vault{Settings: vault.DefaultSettings, Items: []vault.Item{{ID: vault.ID{9}, Title: "Theirs", Credentials: []vault.Credential{{ID: vault.ID{9}, Kind: vault.KindLogin}}}}}
	dropped, err := v.ReloadTheirs(ctx)
	if err != nil || dropped != "Added Mine" {
		t.Errorf("reload: %q %v", dropped, err)
	}
	if v.PendingChange() != "" {
		t.Error("the pending change outlived the conflict")
	}
	if got, _ := rowsOf(v.ListItems("", nil)); len(got) != 1 || got[0].Title != "Theirs" || v.State() != vault.StateUnlocked {
		t.Errorf("after reload: %+v %s", got, v.State())
	}
}

func TestConflict_KeepMineAndSaveCopy(t *testing.T) {
	v, repo := unlocked(t)
	repo.saveErr = apperror.New(apperror.VaultChangedOnDisk, "")
	_, _ = v.AddItem(ctx, vault.ItemInput{Title: "Mine", Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, Name: "User password"}}})
	repo.saveErr = nil
	if _, err := v.KeepMine(ctx); err != nil {
		t.Fatal(err)
	}
	if len(repo.savedOver) != 1 || repo.savedOver[0].Items[0].Title != "Mine" || v.State() != vault.StateUnlocked {
		t.Errorf("keep mine: %+v %s", repo.savedOver, v.State())
	}

	v, repo = unlocked(t)
	repo.saveErr = apperror.New(apperror.VaultChangedOnDisk, "")
	repo.copyLoc = "file:///tmp/pwd (conflict).sandi"
	_, _ = v.AddItem(ctx, vault.ItemInput{Title: "Mine", Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, Name: "User password"}}})
	copied, err := v.SaveCopy(ctx)
	if err != nil || copied.Moved != repo.copyLoc || v.Location() != copied.Moved {
		t.Errorf("save copy: %q %v, location %q", copied.Moved, err, v.Location())
	}
	if _, err := v.ReloadTheirs(ctx); err == nil {
		t.Error("ReloadTheirs outside a conflict")
	}
}

func TestSummaries_SearchRule(t *testing.T) {
	v, _ := unlocked(t)
	for _, in := range []vault.ItemInput{
		{Title: "GitHub", URL: "https://github.com", Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, Username: "sam@example.com", Password: []byte("needle"), Name: "User password"}}},
		{Title: "github", Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, Username: "alex@example.com", Name: "User password"}}},
		{Title: "Bank", URL: "https://bank.example", Notes: []byte("github"), Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, Username: "sam", Name: "User password"}}},
		{Title: "Alpha", Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, Name: "User password"}}},
	} {
		if _, err := v.AddItem(ctx, in); err != nil {
			t.Fatal(err)
		}
	}
	cases := map[string][]string{
		"":             {"Alpha", "Bank", "GitHub", "github"},
		"GIT":          {"GitHub", "github"},
		"git sam":      {"GitHub"},
		"bank.example": {"Bank"},
		"needle":       {},
		"sam":          {"Bank", "GitHub"},
		"   alpha   ":  {"Alpha"},
	}
	for q, want := range cases {
		got, err := rowsOf(v.ListItems(q, nil))
		if err != nil {
			t.Fatal(err)
		}
		var titles []string
		for _, s := range got {
			titles = append(titles, s.Title)
		}
		if fmt.Sprint(titles) != fmt.Sprint(want) && (len(titles) != 0 || len(want) != 0) {
			t.Errorf("query %q: %v, want %v", q, titles, want)
		}
	}
}

func TestUpdateDeleteItem(t *testing.T) {
	v, repo := unlocked(t)
	out, _ := v.AddItem(ctx, vault.ItemInput{Title: "A", Notes: []byte("n"), Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, Password: []byte("old-pw"), Name: "User password"}}})
	s := out.Item
	created := repo.disk.Items[0].CreatedAt
	time.Sleep(2 * time.Millisecond)
	if _, err := v.UpdateItem(ctx, s.ID, vault.ItemEdit{Title: "B", Notes: []byte("n2"), Credential: &vault.CredentialInput{Kind: vault.KindLogin, Name: "User password"}}); err != nil {
		t.Fatal(err)
	}
	e, _ := v.Item(s.ID)
	pw, _ := v.Reveal(s.Credentials[0].ID, vault.SecretPassword)
	if e.Title != "B" || string(pw) != "old-pw" || !e.UpdatedAt.After(created) || e.CreatedAt != created {
		t.Errorf("update keeping the password: %+v %q", e, pw)
	}
	if _, err := v.UpdateItem(ctx, s.ID, vault.ItemEdit{Title: "B", Credential: &vault.CredentialInput{Kind: vault.KindLogin, Password: []byte("new-pw"), PasswordChanged: true, Name: "User password"}}); err != nil {
		t.Fatal(err)
	}
	if pw, _ := v.Reveal(s.Credentials[0].ID, vault.SecretPassword); string(pw) != "new-pw" {
		t.Errorf("changed password: %q", pw)
	}
	if _, err := v.DeleteItem(ctx, s.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := v.Item(s.ID); !apperror.Is(err, apperror.ItemNotFound) {
		t.Errorf("after delete: %v", err)
	}
	if _, err := v.DeleteItem(ctx, s.ID); !apperror.Is(err, apperror.ItemNotFound) {
		t.Errorf("delete twice: %v", err)
	}
}

func TestUpdateSettings_Ranges(t *testing.T) {
	v, repo := unlocked(t)
	good := vault.DefaultSettings
	good.AutoLock = time.Minute
	good.ClipboardClear = 10 * time.Second
	if _, err := v.UpdateSettings(ctx, good); err != nil {
		t.Fatal(err)
	}
	if got, _ := v.Settings(); got != good || repo.disk.Settings != good {
		t.Errorf("settings not applied and saved: %+v", got)
	}
	bad := []func(*vault.Settings){
		func(s *vault.Settings) { s.AutoLock = 61 * time.Minute },
		func(s *vault.Settings) { s.AutoLock = 90 * time.Second },
		func(s *vault.Settings) { s.ClipboardClear = 9 * time.Second },
		func(s *vault.Settings) { s.ClipboardClear = 31 * time.Second },
		func(s *vault.Settings) { s.Generator.Length = 7 },
		func(s *vault.Settings) { s.Generator.Length = 129 },
	}
	for i, edit := range bad {
		s := vault.DefaultSettings
		edit(&s)
		if _, err := v.UpdateSettings(ctx, s); !apperror.Is(err, apperror.SettingsOutOfRange) {
			t.Errorf("case %d: %v", i, err)
		}
	}
	none := vault.DefaultSettings
	none.Generator = vault.GeneratorSettings{Length: 20}
	if _, err := v.UpdateSettings(ctx, none); !apperror.Is(err, apperror.GeneratorNoCharset) {
		t.Errorf("no charset: %v", err)
	}
}

func TestLockAndInspect(t *testing.T) {
	v, repo := unlocked(t)
	_, _ = v.AddItem(ctx, vault.ItemInput{Title: "A", Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, Name: "User password"}}})
	v.Lock()
	if v.State() != vault.StateLocked || repo.closed == 0 {
		t.Errorf("lock: %s, closed %d", v.State(), repo.closed)
	}
	if _, err := rowsOf(v.ListItems("", nil)); !apperror.Is(err, apperror.VaultLocked) {
		t.Errorf("summaries while locked: %v", err)
	}
	if _, err := v.AddItem(ctx, vault.ItemInput{Title: "B", Credentials: []vault.CredentialInput{{Kind: vault.KindLogin, Name: "User password"}}}); !apperror.Is(err, apperror.VaultLocked) {
		t.Errorf("add while locked: %v", err)
	}
	if err := v.Open(ctx, v.Location(), []byte(master)); err != nil || v.State() != vault.StateUnlocked {
		t.Errorf("open: %v %s", err, v.State())
	}
	name, err := v.Inspect(ctx, "file:///tmp/other.sandi")
	if err != nil || name == "" || v.State() != vault.StateLocked || v.Location() != "file:///tmp/other.sandi" {
		t.Errorf("inspect: %q %v %s", name, err, v.State())
	}
	fresh := vault.New(&fakeRepo{})
	fresh.Lock()
	if fresh.State() != vault.StateNoVault {
		t.Errorf("lock with no vault: %s", fresh.State())
	}
}

// BenchmarkSearch1000 searches a thousand items with three credentials each.
func BenchmarkSearch1000(b *testing.B) {
	disk := vault.Vault{Settings: vault.DefaultSettings}
	for i := range 1000 {
		e := vault.Item{ID: vault.ID{byte(i), byte(i >> 8)}, Title: fmt.Sprintf("Site %d", i), Credentials: []vault.Credential{{ID: vault.ID{byte(i), byte(i >> 8)}, Kind: vault.KindLogin}}}
		switch {
		case i%20 == 0:
			e.Credentials[0].Kind, e.Credentials[0].FileName, e.Credentials[0].File, e.Credentials[0].FileSize = vault.KindFile, vault.Secret("name"), vault.Secret("file"), 4
		case i%20 < 4:
			e.Credentials[0].Kind, e.Credentials[0].Text = vault.KindText, vault.Secret("text")
		default:
			e.URL, e.Credentials[0].Username, e.Credentials[0].Password = fmt.Sprintf("https://site%d.example", i), "sam@example.com", vault.Secret("password")
		}
		e.Credentials = append(e.Credentials,
			vault.Credential{ID: vault.ID{byte(i), byte(i >> 8), 1}, Kind: vault.KindText, Name: "PIN", Text: vault.Secret("sealed")},
			vault.Credential{ID: vault.ID{byte(i), byte(i >> 8), 2}, Kind: vault.KindText, Name: "Recovery codes", Text: vault.Secret("sealed")})
		disk.Items = append(disk.Items, e)
	}
	v := vault.New(&fakeRepo{disk: disk})
	if err := v.Open(ctx, "file:///tmp/pwd.sandi", []byte(master)); err != nil {
		b.Fatal(err)
	}
	queries := map[string]int{"site 99": 19, "sam example": 800, "Site": 1000, "nowhere to be found": 0}
	b.ResetTimer()
	for range b.N {
		for q, want := range queries {
			start := time.Now()
			got, err := rowsOf(v.ListItems(q, nil))
			if d := time.Since(start); d > 100*time.Millisecond {
				b.Fatalf("search took %v, budget 100 ms", d)
			}
			if err != nil || len(got) != want {
				b.Fatalf("%q finds %d, want %d (%v)", q, len(got), want, err)
			}
		}
	}
}

// An edit never dates an item before its creation, even when another device's clock was ahead:
// the file format refuses updated < created, and such a vault would not open again.
func TestUpdateItem_ClockBehindCreation(t *testing.T) {
	ahead := time.Now().UTC().Add(10 * time.Minute)
	id := vault.ID{7}
	repo := &fakeRepo{disk: vault.Vault{Settings: vault.DefaultSettings, Items: []vault.Item{{ID: id, Title: "X", CreatedAt: ahead, UpdatedAt: ahead, Credentials: []vault.Credential{{ID: id, Kind: vault.KindLogin}}}}}}
	v := vault.New(repo)
	if err := v.Open(ctx, "file:///tmp/pwd.sandi", []byte(master)); err != nil {
		t.Fatal(err)
	}
	if _, err := v.UpdateItem(ctx, id, vault.ItemEdit{Title: "Y", Credential: &vault.CredentialInput{Kind: vault.KindLogin, Name: "User password"}}); err != nil {
		t.Fatal(err)
	}
	if e := repo.disk.Items[0]; e.UpdatedAt.Before(e.CreatedAt) {
		t.Errorf("updated %v is before created %v", e.UpdatedAt, e.CreatedAt)
	}
}

// The key derivation does not hold the vault: State answers while Open runs, as the UI asks every
// second on its main thread; a lock meanwhile wins over the Open.
func TestOpen_StateAnswersDuringKeyDerivation(t *testing.T) {
	repo := &fakeRepo{inOpen: make(chan struct{}), gate: make(chan struct{})}
	v := vault.New(repo)
	done := make(chan error, 1)
	go func() { done <- v.Open(ctx, "file:///tmp/pwd.sandi", []byte(master)) }()
	<-repo.inOpen
	answered := make(chan vault.State, 1)
	go func() { answered <- v.State() }()
	select {
	case <-answered:
	case <-time.After(2 * time.Second):
		close(repo.gate)
		t.Fatal("State waited for the key derivation")
	}
	v.Lock()
	close(repo.gate)
	if err := <-done; !apperror.Is(err, apperror.VaultLocked) {
		t.Errorf("an Open that finished after a lock: %v", err)
	}
	if v.State() == vault.StateUnlocked || repo.closed != 2 {
		t.Errorf("after a lock during Open: state %s, repository closed %d times", v.State(), repo.closed)
	}
}

func TestListing_SearchAcrossCredentials(t *testing.T) {
	v, _ := unlocked(t)
	_, err := v.AddItem(ctx, vault.ItemInput{Title: "Demo bank", URL: "https://example.com", Notes: []byte("private note"),
		Credentials: []vault.CredentialInput{
			{Kind: vault.KindLogin, Name: "User password", Username: "alice", Password: []byte("private password")},
			{Kind: vault.KindText, Name: "PIN", Text: []byte("private text")},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	for query, want := range map[string]int{"demo pin": 1, "alice pin": 1, "USER PASSWORD": 0, "private": 0, "demo example": 1} {
		list, err := v.ListItems(query, nil)
		if err != nil || len(list.Rows) != want {
			t.Errorf("%q found %d items, %v", query, len(list.Rows), err)
			continue
		}
		if want == 1 && list.Rows[0].Open != (query != "demo example") {
			t.Errorf("%q chose the wrong open state", query)
		}
	}
}
