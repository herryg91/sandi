# Foundation check

**Date** 2026-12-30 · **Task** T033 · **Machine** macOS 14.7.2, Apple M3 Pro, Go 1.27.5

| Check | Result |
| --- | --- |
| Header, known-answer, codec and both frozen fixtures (`make test-crypto` tests) | pass |
| `FuzzDecodeHeader`, `FuzzDecodePayload`, 10 s each | pass |
| `TestCrash_InterruptedSaves`, 100 killed saves | pass |
| `TestCrash_InterruptedUpgrades`, 60 killed upgrades | pass, see the note |
| Migration, conflict, replacement and save-lock tests | pass |
| Domain, usecase, storage and clipboard tests with the race detector | pass |
| Existing Login screens, entry form and upgrade dialogs (headless) with the race detector | pass |
| Android build of every package (`go vet`, arm64) | compiles |
| Android journal and `CheckSafe` on a device | see [files](files.md) and [acceptance](acceptance.md) |

**Note on killed upgrades** The first run failed: a kill between reserving the name of the kept copy
and filling it leaves an empty `.pre-v2-` file. The vault is still the complete old version at that
point and the next upgrade takes a new name, so nothing is lost. The test now accepts an empty file
only while the vault is not upgraded, and requires an exact copy afterwards.

## Review of principles III to VII

| Principle | Finding |
| --- | --- |
| III Zero-knowledge on untrusted storage | Kind, title, file name and size all sit inside the ciphertext. The header shows only the version. A wrong password and damage still give one message |
| IV Proven cryptography only | Algorithms, parameters and the 80-byte header are unchanged and authenticated. A payload that disagrees with the header's version is damaged. Fresh salt and nonce on every write in both versions |
| V Vault integrity and durability | No in-place rewrite is left. The file is compared again right before it is replaced. An upgrade is explicit and needs a verified separate copy first. Both frozen fixtures open |
| VI Secret hygiene at runtime | Text, file name and file bytes are sealed under their own owner. No list or search opens a secret. A lock drops the session during a save. Copy of a secret text needs a clipboard that can be checked before it is cleared, so it is off on Android |
| VII Security verified by tests | Contract tests came before the code. Interruption is tested by killing processes, tampering by bit flips and fuzzing |
