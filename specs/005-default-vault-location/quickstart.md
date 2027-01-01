# Validate the macOS vault folder

[Spec](spec.md) · [UI](contracts/ui.md) · [Operations](contracts/operations.md) · [Data model](data-model.md)

Run from the repository root on a Mac with Go 1.27.5, Xcode Command Line
Tools and golangci-lint v2. See [build prerequisites](../../docs/system/build.md).
Run the focused tests and prepare the isolated home for the baseline. After
implementation, repeat the focused tests, finish the automated checks and build
the walkthrough binary from the code under review. See the [baseline evidence](research.md#r6--evidence-and-regression-scope).

The walkthrough and acceptance criteria apply to macOS. For Windows compatibility
changes, use lightweight automated checks if available. Defer manual Windows
testing and review until a device is available. No Windows sign-off is required.

## 1. Prepare an isolated home

Keep the same shell for setup and the walkthrough. Only disposable data belongs here.
The variable `demo` points to a new temporary directory. Set HOME for the
test process only. Never pass a password on the command line.

```sh
go version
go mod verify
demo="$(mktemp -d)" && test -n "$demo" || exit 1
case "$demo" in /*) ;; *) exit 1 ;; esac
home="$demo/Test Home"
mkdir -m 700 "$home" "$home/Documents"
shasum -a 256 testdata/vault-v1.sandi testdata/vault-v2.sandi testdata/vault-v3.sandi > "$demo/fixtures.sha256"
```

## 2. Automated checks

First run the existing focused tests. These protect current behavior and alone
cannot demonstrate the new feature.

```sh
go test -mod=readonly -p=3 -count=1 \
  -run '^(TestPickerStartsInLastFolder|TestDesktop_CompetingCreators|TestDesktop_WriteNewDoesNotFollowLinks|TestCreate_MasterPasswordRules|TestCreateOpenUnlock_RememberLastVault|TestCreateSaveOpen_RoundTrip|TestStory1_CreateRules|TestStory6_ConflictSaveCopy|TestBackupDesktopSettingsSave|TestKeyboard_DialogStaysInView|TestBackupDesktopCancelAndRetry|TestTypedBackup_AllTypes)$' \
  ./internal/ui ./internal/pkg/filestore ./internal/domain/vault ./internal/usecase/access ./internal/domain/vault/repository/vault_repository ./tests
```

Exercise the new cases in the same packages. Confirm each new behavior fails
against the original implementation and passes after its change. Use temporary
homes in UI tests, in-memory fakes in domain and usecase tests, and isolated
folders for repository and adapter tests. Keep process-wide home overrides serial.

| Check | Observable result |
| --- | --- |
| US1 · Missing parent, preexisting folder, home with spaces and Unicode | Preview, Back, rejected passwords and missing acknowledgment create nothing. Valid confirmation writes one file in the stated location. |
| US2 · Edit, cancel, reset and confirm | Run every [name example](data-model.md#validation). Assert the selected stem and separate suffix. A name-only edit invokes no picker. Verify reset with a missing default folder and with an already existing one. |
| US2 · Home unavailable | Simulate a missing home in an isolated test. No current-directory fallback. Select an absolute writable parent and complete creation. |
| US2 · Storage failures | Exercise a file or link at the default, read-only directory, vanished custom folder, unsupported exclusive move, failed flush, post-move uncertainty and competing publishers. Check all [failure results](contracts/operations.md#failure-boundaries). |
| US1 · Publication and cleanup | Use the [deterministic publication tests](contracts/operations.md#deterministic-publication-tests) for late collisions and interruption. Verify both crash suites run under `make test-crash` on macOS. Race multiple creators for a free name. Exactly one wins. No fallback call after an initial writer error. |
| US3 · Navigation | Verify last-picked, vault-parent and home precedence. Test unreadable, empty and removed shortcut destinations, stale results, cancellation and Browse. No automatic open or new preference. |
| US3 · Reopen and remember | Reuse the same preferences across app instances. Compare exact URIs after create, failed creation, inspection, refused unlock and successful unlock. Keep old-format fixtures and renamed vaults readable. |
| Shared behavior | Save as a copy keeps existing names. Conflict and backup files appear relative to the selected vault or backup folder. Secret upload and download still start at home. |

Run the standard checks after development. The race run and crash checks are
separate from the short suite. Run the dependency scan in the normal connected
development environment before switching off networking for the app.

```sh
make test test-crypto test-threats test-crash
go test -race ./...
make lint nonet logscan licenses-check notices-check
go run golang.org/x/vuln/cmd/govulncheck@latest ./...
make bench
shasum -a 256 -c "$demo/fixtures.sha256"
```

Verify actual test names and counts in verbose output when adding tests.
`BenchmarkSearch1000` times each query against 1,000 items and three credentials
per item. Each query must take under 100 ms. Its aggregate time covers four
queries. Record `BenchmarkUnlock` for both datasets and measure from pressing
Unlock to a usable list on the test Mac. The typical laptop target is 0.5–1 s.
Keep the existing Android target of at most 2 s, measured with the same
Unlock-to-list interval on a mid-range phone in the existing performance process.
No new mobile behavior is introduced.

## 3. Offline walkthrough

After T033, build from the current checkout in the setup shell. Stop if the
build fails. Record the revision and binary checksum in the acceptance report.
If code changes, rebuild and repeat the walkthrough with a fresh disposable home.

```sh
test -n "$demo" && test -d "$home/Documents" && test ! -e "$home/.sandi" || exit 1
go build -trimpath -ldflags=-buildid= -o "$demo/Sandi" . || exit 1
git rev-parse HEAD
shasum -a 256 "$demo/Sandi"
```

Disable networking for the app walkthrough. For **every** launch, start the
rebuilt app in the background and immediately monitor that process in the same
terminal. Keep using the same home across launches.

```sh
env HOME="$home" XDG_CONFIG_HOME="$home" APPDATA="$home" "$demo/Sandi" &
sandi_pid=$!
nettop -n -p "$sandi_pid" -L 0
```

Check that the app and monitor are running before interacting. Watch the PID
through Create, Change, Open, Browse and Unlock as applicable. Quit Sandi
normally, then stop `nettop` with Control-C before the next launch. Record the
observed TCP and UDP socket counts for each launch without raw traces or addresses.
Expect zero socket rows for Sandi, including loopback. Any socket fails the check.
A failed monitor or unobserved launch is unverified and must be repeated before
merge. Sampling complements the import check and the HTTP guard test.

| Step | Action | Expected |
| --- | --- | --- |
| 1 | From Welcome open Create, check the suggested path, then Back and quit. In the terminal run `test ! -e "$home/.sandi"`. | `~/.sandi/Passwords.sandi` was visible. The check succeeds. |
| 2 | Relaunch. Try a mismatch. Correct it, accept the warning and create without choosing a folder. Add one synthetic item and quit. | No folder selection. The new vault is in `.sandi`, and the first saved edit leaves its adjacent encrypted backup. |
| 3 | Relaunch, check the full Unlock path, unlock and verify the item. Quit and run the copy commands below before step 4. | The new default is remembered and usable. |
| 4 | Relaunch and choose Open a different vault → Create new vault. Try the existing default name. | A collision explains how to recover. The previous vault stays intact. |
| 5 | On Change edit only `Personal`. Choose Documents, use **Use default folder**, and confirm. Reopen Change, pick another folder, then Cancel. Create. | The form keeps `~/.sandi/Personal.sandi`. Reset took one click. Only confirmed creation writes the new file. |
| 6 | From Welcome create `~/Documents/Work.sandi` by choosing Documents and entering `Work.sandi`. Quit and relaunch. | Exactly one suffix. Work is offered for unlock. |
| 7 | Choose Open a different vault → Open vault. Click **Sandi folder**, then explicitly select `Passwords.sandi`. | Picker starts in Documents. One click shows the default folder. No file is selected automatically. Unlock shows `~/.sandi/Passwords.sandi`. |
| 8 | Use Open vault and Browse to select `~/Passwords.sandi`. Unlock, quit, relaunch. Cancel another creation and relaunch again. | Both launches show the former path. Neither file moves or changes. |

After step 3, with the test app closed, prepare the former default using only
the disposable vault. The copy command refuses to replace a file.

```sh
test -f "$home/.sandi/Passwords.sandi" && test ! -e "$home/Passwords.sandi" || exit 1
cp -n "$home/.sandi/Passwords.sandi" "$home/Passwords.sandi"
shasum -a 256 "$home/.sandi/Passwords.sandi" "$home/Passwords.sandi" > "$demo/originals.sha256"
```

After step 8 quit and verify both files. Use paths to distinguish the two copies.

```sh
shasum -a 256 -c "$demo/originals.sha256"
test -f "$home/.sandi/Personal.sandi" && test -f "$home/Documents/Work.sandi"
```

Record pass, failure or unrun status per SC-001 through SC-004 with the Mac
model, OS, revision and timings. Keep the test home, file contents, secrets and
local account names out of the report. Delete only the disposable test directory
when finished.
