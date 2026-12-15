# Threat Scenarios and Their Tests: Vault Basics

**Plan**: [plan.md](plan.md) · **How encryption works**: [diagrams/encryption-explained.html](diagrams/encryption-explained.html)

Every scenario below has an automated test, unless marked *manual*. `make test-threats` runs
them all, and CI runs it before every merge (Constitution VII). On implementation this file
seeds `docs/threat-model.md`.

Test vaults use only fake entries and the test-only master password
`test-only-not-a-real-password`. "Fixture secrets" means every title, URL, username, password
and note in the test vault.

## If `pwd.onepass` leaks, what does the attacker get?

| They learn | They do not learn |
|---|---|
| It is a OnePass vault, format version 1 | Any title, site, username, password or note |
| The KDF settings (64 MiB, 3 iterations) and this save's salt and nonce | How many entries there are, to within the 1 KiB padding |
| The file size, rounded to 1 KiB | When entries were made or changed (timestamps are inside the ciphertext) |

To read anything, they must guess the master password. The file holds no password hash, so each
guess costs one full Argon2id run: 64 MiB of memory and a fixed amount of work. The table below
is **illustrative**: it assumes an attacker with a GPU farm doing 10,000 guesses per second.

| Master password | Combinations | Time to try them all |
|---|---|---|
| A leaked or common password | in their list | seconds (the app refuses these, research R13) |
| 8 random lowercase letters | 26⁸ ≈ 2.1 × 10¹¹ | ≈ 240 days (the app refuses fewer than 12 characters) |
| 12 random lowercase letters | 26¹² ≈ 9.5 × 10¹⁶ | ≈ 300,000 years |
| 4 random common words | 7,776⁴ ≈ 3.7 × 10¹⁵ | ≈ 11,700 years |

**What the user should do after a leak**: if the master password is strong, nothing is
urgent. If the user suspects it was weak or reused elsewhere, they should change the passwords
of their most important accounts. Changing the master password does not protect a copy that
has already leaked, and that feature is a follow-up anyway.

## A. Leaked file: nothing readable

| ID | Scenario | Expected | Test |
|---|---|---|---|
| T01 | Search a leaked vault for its own contents | No fixture secret is found as UTF-8, lowercase, UTF-16LE or base64 | `TestLeak_NoPlaintextInFile` |
| T02 | The same for `.bak`, conflict copies and a `.tmp` left by a killed save | Same as T01 | `TestLeak_NoPlaintextInSiblings` |
| T03 | Look for a shortcut to check guesses | The file has no password hash or verifier; the header matches the v1 template except salt and nonce | `TestLeak_HeaderHasNoVerifier` |
| T04 | Every wrong guess costs a full KDF run | A wrong password takes at least 90% of a right password's unlock time | `TestLeak_NoEarlyReject` |
| T05 | Link two versions of the same vault | 1,000 saves of the same content give 1,000 different salts, nonces and ciphertexts | `TestLeak_FreshSaltNoncePerSave` |
| T06 | Guess the entry count from the size | Vaults with 1 and 3 short entries have the same size | `TestLeak_PaddingHidesCount` |
| T07 | Read KDF settings below the floor | The writer never writes less than 64 MiB / 3 iterations | `TestLeak_ParamsAtLeastFloor` |

## B. Tampered file: refuse, and say the same thing

| ID | Scenario | Expected | Test |
|---|---|---|---|
| T10 | Flip one bit at **every** header byte, and at sampled ciphertext and tag bytes | `VAULT_WRONG_PASSWORD_OR_DAMAGED`; no entry data | `TestTamper_BitFlips` |
| T11 | Cut the file at every length from 0 to full | `VAULT_NOT_ONEPASS` or damaged; never a panic | `TestTamper_Truncate` |
| T12 | Append bytes to the end | Damaged | `TestTamper_Append` |
| T13 | Lower the KDF settings in the header (downgrade) | Damaged, **before** the KDF runs | `TestTamper_DowngradeRejectedFast` |
| T14 | Raise them to 4 GiB / 2³² iterations (memory or CPU bomb) | Damaged in under 50 ms, with no large allocation | `TestTamper_ParamBombRejectedFast` |
| T15 | Set the version to 2 | `VAULT_NEWER_VERSION`; the file is not changed | `TestTamper_NewerVersionUntouched` |
| T16 | Splice: header from vault A, ciphertext from vault B (same password) | Damaged | `TestTamper_Splice` |
| T17 | Wrong password vs a tampered file | The same code and message; times within 10% of each other | `TestTamper_SameErrorSameTime` |
| T18 | Random bytes into the header and payload decoders | No panic; no allocation over 64 MiB | `FuzzDecodeHeader`, `FuzzDecodePayload` |

## C. Replaced file: never overwrite silently

| ID | Scenario | Expected | Test |
|---|---|---|---|
| T20 | A file is swapped while the vault is open (sync or an attacker) | The conflict dialog; nothing is overwritten | `TestReplace_ChangedOnDiskBlocksSave` |
| T21 | A file is swapped for a vault made with the attacker's password | The user's password fails with the usual message; no "create new" or "reset" is offered | `TestReplace_ForeignVault` |
| T22 | **Rollback**: a file is swapped for an older, genuine copy of the same vault | **Known limit** (research R20): the older copy opens normally. The test pins this behaviour, so a future fix is a deliberate change | `TestReplace_RollbackKnownLimit` |
| T23 | The `.bak` is swapped or deleted | The vault still opens; the next save writes a fresh `.bak` | `TestReplace_BackupTampered` |

## D. Leaks outside the file

| ID | Scenario | Expected | Test |
|---|---|---|---|
| T30 | Logs and stderr during a full UI session | No fixture secret appears | `TestSideLeak_Logs` |
| T31 | Error messages | No path, title or secret in any `apperror` message | `TestSideLeak_ErrorMessages` |
| T32 | The preferences file | Only the vault location | `TestSideLeak_Preferences` |
| T33 | Files in the vault's folder after saves and killed saves | Only `name.onepass`, `name.onepass.bak`, and an encrypted `.tmp` after a crash | `TestSideLeak_FolderContents` |
| T34 | **Memory scan** of the running app after unlock, after reveal, and after lock (Linux: the parent reads the child's `/proc/<pid>/mem`; the child is a test helper without process hardening, which T70 checks) | No fixture **password or note** anywhere in memory; after lock, no titles either | `TestSideLeak_ProcessMemory` |
| T35 | Core dumps | `RLIMIT_CORE` is 0 at start; on Linux and Android the process is also not dumpable | `TestSideLeak_NoCoreDump` |
| T36 | Clipboard after the timeout, on lock, on quit | Cleared (SC-007) | `TestSideLeak_ClipboardCleared` |
| T37 | Window title and notifications | Only the vault's file name | `TestSideLeak_WindowTitle` |
| T38 | Android: screenshots, recent apps, backup | `FLAG_SECURE` set, no permissions, `allowBackup=false` | `make apk-check` + *manual* (quickstart §3) |

## E. Leaking over the network

| ID | Scenario | Expected | Test |
|---|---|---|---|
| T40 | A dependency or our code adds network code | `make nonet` fails on the new import edge | `scripts/nonet` |
| T41 | Something calls `http.Get` at runtime | It fails with `network disabled` | `TestNetguard_BlocksHTTP` |
| T42 | A full session under a network monitor | No connections other than `AF_UNIX` | *manual*, quickstart §4 |

## F. Weak secrets created by the app or the user

| ID | Scenario | Expected | Test |
|---|---|---|---|
| T50 | Bias in generated passwords | Chi-square over 100,000 characters per set: p > 0.001 | `TestPassgen_Unbiased` |
| T51 | A generated password misses an enabled set | Never, over 10,000 runs | `TestPassgen_EverySetPresent` |
| T52 | Weak master passwords: 1,000 from the common list, short ones, `aaaa…`, `1234…`, `qwerty…` | All rejected, with a reason | `TestStrength_RejectsWeak` |

## G. Supply chain

| ID | Scenario | Expected | Test |
|---|---|---|---|
| T60 | A dependency with a known vulnerability | `govulncheck ./...` fails the build | CI |
| T61 | A dependency changed without review | Exact versions in `go.mod`; `go.sum` committed; `go mod verify` | CI |
| T62 | A copyleft license enters | A license check fails on GPL or AGPL | CI |

## H. Reading the running app

Research R21. T34 checks what memory holds; these check who can read it.

| ID | Scenario | Expected | Test |
|---|---|---|---|
| T70 | Linux: another process of the same user reads `/proc/<pid>/mem` or calls `ptrace(PTRACE_ATTACH)` after unlock | `EACCES` or `EPERM`; nothing read | `TestHarden_LinuxNoSameUserRead` |
| T71 | Windows: another process of the same user calls `OpenProcess(PROCESS_VM_READ)` | Access denied | `TestHarden_WindowsDACL` (Windows CI) |
| T72 | macOS: the release app's signature | Hardened runtime flag set; no `get-task-allow` entitlement | `make mac-check` (`codesign --display`) |
| T73 | Pages that hold the session key and an opened field, after unlock and during a reveal | Linux: `Locked` > 0 and `dd` in `VmFlags` (`/proc/self/smaps`); Windows: `VirtualLock` succeeded | `TestMemseal_LockedPages` |
| T74 | A sealed value moved to another entry, or from Password to Notes | It does not open; an error, no plaintext | `TestMemseal_BoundToOwner` |
| T75 | Lock, then open a sealed value kept from before the lock | It does not open; the session key's pages are zero | `TestMemseal_DestroyZeroes` |

## Not covered (stated in the threat model)

- **Rollback**: someone with write access to the vault's folder can put back an older genuine
  copy. It opens without a warning, and changes made since then are lost (research R20, T22).
  Users should protect their cloud account with a strong password and two-factor login.
- Malware running as admin or root, a kernel driver, or a rooted phone: it can read the
  temporary key or record the master password as it is typed (R21).
- On Windows, malware written to target OnePass can change the process DACL back and read its
  memory. The DACL stops generic memory scrapers only (R21).
- Hibernation files, and physical attacks on RAM (cold boot, DMA).
- Keyloggers: the master password is captured before it reaches OnePass.
- A master password the user reuses on another site that leaks.
- Someone who watches the screen while a password is revealed.
