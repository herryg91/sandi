# Contract: Names (old → new)

Every name a user, tester, log reader or contributor can see. After the change, the left column
appears nowhere in the code (FR-012). "Old" values are written here, in the 002 spec folder,
which FR-012 allows.

## Product and identity

| What | Old | New | Where |
|---|---|---|---|
| Product name | OnePass | Sandi | window titles, welcome wordmark, docs, README |
| App ID | `io.github.herryg91.onepass` | `io.github.herryg91.sandi` | `main.go`, `FyneApp.toml`, `Makefile`, `AndroidManifest.xml` |
| Go module path | `github.com/herryg91/onepass` | `github.com/herryg91/sandi` | `go.mod`, every import, `.golangci.yml`, `scripts/nonet` |
| Desktop binary | `onepass` | `sandi` | `Makefile`, `FyneApp.toml` `BuildName`, `.gitignore` |
| macOS bundle | `OnePass.app` | `Sandi.app` | `Makefile` (`mac-app`, `mac-sign`, `mac-check`) |
| Android package file | `OnePass.apk` | `Sandi.apk` | `Makefile` (`apk`, `apk-check`) |
| Android label and lib | `OnePass` / `onepass` | `Sandi` / `sandi` | `AndroidManifest.xml` |

## Window titles and screen text

| Screen | New text |
|---|---|
| Welcome, Create, Unlock (no vault name yet) | `Sandi` |
| Unlock and List with a vault | `Sandi — <vault name>` |
| Welcome wordmark | `Sandi` |

## Vault files

| What | Old | New |
|---|---|---|
| Signature, offset 0, 8 bytes | old ASCII name + NUL | `53 41 4E 44 49 00 00 00` (`SANDI\0\0\0`) |
| Default new file name | `Passwords.<old>` | `Passwords.sandi` |
| Extension added when the typed name has no dot | `.<old>` | `.sandi` |
| Conflict copy | `<base> (conflict YYYY-MM-DD HHMM).<old>` | `<base> (conflict YYYY-MM-DD HHMM)<ext of the original>` |
| Backup / temporary | `<name>.bak` / `.<name>.tmp-<hex>` | unchanged (derived from the vault's own name) |
| Test vault | `testdata/vault-v1.onepass` | `testdata/vault-v1.sandi` (regenerated, same test-only password) |

## Errors

| Go identifier | Code | Message |
|---|---|---|
| `VaultNotOnePass` → `VaultNotSandi` | `VAULT_NOT_ONEPASS` → `VAULT_NOT_SANDI` | "This file is not a Sandi vault" |
| `VaultNewerVersion` (unchanged) | `VAULT_NEWER_VERSION` | "This vault needs a newer version of Sandi" |
| `VaultNoWritePermission` (unchanged) | unchanged | "Can't save: Sandi has no permission to write to this folder" |

## Internal names a contributor sees

| What | Old | New |
|---|---|---|
| Theme color and size names | `onepass-ink-muted`, `onepass-display`, … (14) | `sandi-ink-muted`, `sandi-display`, … |
| macOS cgo function | `onepassScreenLocked` | `sandiScreenLocked` |
| Crash-test child variable | `ONEPASS_SAVER_VAULT` | `SANDI_SAVER_VAULT` |
| Memory-scan child variable | `ONEPASS_MEMSCAN_CHILD` | `SANDI_MEMSCAN_CHILD` |
| `make run` fallback folder | `/tmp/onepass-run` | `/tmp/sandi-run` |
| Design system title, namespace, token name | `OnePass` | `Sandi` |
| Design system CSS class prefix | `op-` | `sd-` |
| Agent notes title | "OnePass: notes for agents" | "Sandi: notes for agents" |
