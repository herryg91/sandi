# Validate typed entries

[Requirements](spec.md) · [UI contract](contracts/ui.md) · [Operations](contracts/operations.md) · [Format](contracts/vault-format.md)

Run from the repository root. The v1 baseline works now. The remaining
scenarios are acceptance tests for the implemented feature. Use synthetic
data, an isolated desktop profile and a dedicated Android test device.
Never use a live vault, real credentials or an actual private key.

## 1. Prepare the baseline

Install the [desktop toolchain](../../docs/system/build.md) with Go 1.27.5,
Fyne build prerequisites and the project lint tools. For the Android pass,
follow [Android setup](../../docs/system/android.md) with a matching emulator
or phone. Cache dependencies before going offline. Keep a previous-release
Sandi build for compatibility checks. Do not regenerate the v1 fixture.

```sh
go version
go mod verify
go test -count=1 -run '^TestFixture_V1Opens$|^TestUsecasesAreBusinessCases$' ./internal/domain/vault/repository/vault_repository ./internal/usecase
git diff --exit-code HEAD -- testdata/vault-v1.sandi
```

Both packages pass. The v1 fixture is unchanged. Create disposable inputs
using Python 3 in a new directory on a test workstation.

```sh
python3 - <<'PY'
from pathlib import Path
from tempfile import mkdtemp
from shutil import copyfile
folder = Path(mkdtemp(prefix="sandi-003-"))
copyfile("testdata/vault-v1.sandi", folder / "legacy.sandi")
for n in (0, 1, 262144, 262145):
    (folder / f"sample-{n}.bin").write_bytes((bytes(range(256)) * 1025)[:n])
for n in (1, 1024, 1025, 4096, 65536, 65537):
    end = "\t演示\n\n  sample  \n".encode() if n > 1 else b""
    (folder / f"text-{n}.txt").write_bytes(b"x" * (n-len(end)) + end)
print(folder)
PY
```

Use the printed folder. Copy only samples and encrypted test vaults between
devices. Keep a separate folder for downloads. Use a plain-text editor with
automatic formatting and newline insertion disabled. Compare two files with
`cmp` on macOS/Linux or `fc.exe /b` on Windows. Exit code 0 means exact equality.

### Previous-release sample

Keep `legacy.sandi` for the original fixture checks. In a separate test folder,
use the previous-release app offline to create `optional-v1.sandi` with a
disposable test master and these fictional entries. Leave blank cells empty.

| Title | Website | Username | Password |
| --- | --- | --- | --- |
| Demo Portal | https://example.com | demo | Demo-Only-123 |
| Demo Application | | | Demo-Only-456 |
| Demo Empty | | | |

Record the app version and settings. Reopen in the old app, then work on a
duplicate. Edit only Demo Portal in the new app and reopen in both versions.
Check the other entries, empty fields and settings. Repeat after upgrade
using the retained v1 copy in the old app. Keep the generated vault and
test master out of Git. Never regenerate the committed fixture.

### Android clipboard feasibility

Before implementing Secret Text copy, use a disposable profile and synthetic
values on each supported Android version. Use an isolated probe for proposed
ownership checks. Observe the system clipboard from a separate foreground
test app without bringing Sandi back first. Repeat with the integrated build.

| Scenario | Required observation |
| --- | --- |
| Copy, then switch apps for 30 seconds | An unchanged sensitive clip clears by its configured deadline. Exercise both 10 and 30 seconds. |
| Copy, then lock before expiry | The unchanged clip clears on lock. Test manual and background lock. |
| Replace the clip before timer, lock or quit | The replacement survives, including an identical value copied by another owner. |
| Quit with an unchanged copy | The owned clip clears on quit. |

Record Android version, deadline, observed time, denied reads and pass/fail
without recording clipboard content. Missing evidence blocks the copy path
and release. A cleanup on return cannot turn a missed deadline into a pass.

## 2. Run the implementation checks

Write failing version, compatibility and boundary tests before the corresponding
codec and crypto changes. Confirm each targeted test actually ran. Then run
the normal gates, with fuzzing and crash tests on a supported desktop host.

```sh
make test
make test-crypto
make test-threats
make test-crash
go test -race ./...
make lint nonet licenses-check notices-check
make bench
make run
```

Run the [CI vulnerability check](../../.github/workflows/ci.yml) and
verify the leak tests and plaintext logging scan before merge. Run the
desktop scenarios on macOS and Linux. Windows verification is deferred. For an arm64 test device
with USB debugging enabled, build and install the debug APK separately.
Use the device's architecture for other targets.

```sh
make apk APK_ARCH=arm64
make apk-check APK=Sandi.apk
make apk-install
```

Verify that there is no internet permission, new exported picker component,
persisted transfer grant or network traffic. Disable networking on the OS for
the walkthrough. Exercise both the packaged accessibility configuration and
the Fyne headless integration tests.

## 3. Walk through each story

| Scenario | Steps and acceptance |
| --- | --- |
| Login and upgrade · FR-001, 002, 005, 012 | Open the disposable v1 copy using the [documented fixture credential](../../docs/vault-format.md#compatibility) in the UI. Compare it with the original after opening. Edit a login without changing its password. Confirm a v1 app still opens the saved copy. Add Secret Text, decline upgrade and compare with the immediately preceding v1 file. Retry, approve and open a copy of the retained backup in the old app. Confirm it survives a second v2 save. |
| Text · FR-003, 004, 005 | Paste each sample into Secret Text. Enter adds a line when typing. Accept through 65,536 bytes. Reject empty and 65,537 without truncation. Reopen, reveal, hide, copy from both list and details and compare exact pasted bytes. Repeat with spaces only, emoji, CRLF, tabs, long unbroken lines and a trailing newline. Test a title-only edit, invalid replacement, Cancel and a valid replacement. |
| File · FR-006, 007, 009 | Upload each binary sample. Accept 1 and 262,144 bytes. Reject 0 and 262,145. Cancel a replacement and confirm the prior file remains. Rename the source away, reopen the vault, enter the master again and download to an unused name. Compare bytes. Repeat with an extensionless file and a different replacement. |
| Portability · FR-008, 010 | Save a dated backup containing all three kinds. Open only a working copy offline on Android and back on desktop. Compare settings, titles, text and file bytes. Confirm safe name suggestions. Search for unique words confined to notes, text, passwords, file contents and filenames. Expect zero matches. Verify title, login username and website matching. Confirm delete and cancel delete independently. |
| Protection · FR-004, 007, 011 | Try a wrong master, destination cancel, lock, stale result, duplicate callback and existing target. No unauthorized copy or overwrite. Lock during a picker, restart, inspect the list, system previews, settings, logs, crash output and temp directories for synthetic markers. Confirm no secret or name leaks. Test expiry, manual lock and replacing the clip with unrelated text. |
| Layout · FR-001, 002, 008 | Use desktop split panes and narrow Android screens. Verify Title first, Login default, switch confirmation, title retention, adjacent Show and Generate, readable icon labels, row recycling and no file copy. Run the [UI checks](contracts/ui.md) with keyboard and IME. Dedicated screen reader checks are out of scope. |

## 4. Exercise controlled failures

Use table-driven fakes and temporary stores. Inject faults at named stages.
The checks below require test harnesses, not edits to personal files.

- v1 and v2 fixtures, unknown outer version, wrong password, corrupt header,
  ciphertext or tag, mismatched inner version, unknown kind, invalid UTF-8,
  impossible lengths, duplicate IDs and invalid padding. Reject with the
  specified errors and no partially populated vault. Exercise fuzz targets
  for both codecs. Verify ownership isolation and inaccessible bodies after lock.
- For v1 Login edits, settings, Keep mine, upgrades and v2 saves, interrupt
  each publication step. Recover an intact old or new revision. With rename
  denied assert zero in-place rewrites and an unchanged original. Without a
  conflict choose Save as a copy. Test picker cancel, stale callback, collision,
  failed write, read-back mismatch and success in another folder. Only verified
  success switches the active and remembered location. Check the draft after
  cancellation and failure, and open the original in the old app for v1.
- Exactly 10,000 entries and one too many, exact padded capacity and one raw
  byte beyond, plus a replacement freeing capacity. Verify both save paths and
  SaveCopy. Simulate full storage, interrupted backup, unsupported rename,
  interrupted journal and concurrent revisions before and after consent.
  Verify all three conflict choices. Recover a complete previous or next vault.
- Simulate inaccurate lengths, slow and short reads, mid-stream errors, stale
  selectors, unsafe names, existing links, concurrent creation, Android
  auto-renaming, failed sync/close and uncertain cleanup. Confirm no accidental
  target writes, plaintext staging, unauthorized output or false success.
- Reject an oversized first upload and check that Save is disabled. Then
  select a valid file, reject a larger one and save. Reopen and compare with
  the valid file. On edit, repeat without a staged selection and verify the
  original survives a title change.
- Lock before creation, after exclusive creation before the first byte and
  after a partial write. The first two cases must leave zero files. Inject
  failed removal and identity changes. Preserve unrelated files, require a
  generic warning on uncertain cleanup and never show success. An unverified
  pre-write cleanup fails acceptance even when the warning works.
- Repeat the [clipboard checks](#android-clipboard-feasibility) and verify
  that returning while locked cannot clear a replacement.

## 5. Record outcomes

- **SC-001** Observe one first-time user per platform choosing and saving all
  three kinds unaided. Capture only pass/fail and issues, never secret content.
- **SC-002–003** Require byte equality on all valid round trips, zero lost or
  partial entries on rejection and zero files on cancellation before confirmation,
  failed authorization or lock before the first byte.
- **SC-004** Check every released fixture and prior-version recovery. Extend
  `BenchmarkSearch1000` with 800 logins, 150 short texts and 50 small files.
  Measure 100 searches including no-match and multiword queries from query
  change to visible results. Record maximum and p95. Each must finish under
  100 ms on a typical laptop and mid-range Android device.
- Measure ten unlocks from submit to ready on each representative device
  with the mixed vault. Target 0.5–1 s on laptop and ≤2 s on phone. Record
  median and maximum. Repeat save, unlock, backup and lock with a near-limit
  vault, recording peak memory and responsiveness separately. Report device,
  OS, build, counts and timings without filenames or secret data.
