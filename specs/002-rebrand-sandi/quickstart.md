# Quickstart: validating the rebrand

How to prove spec 002 is done. Each check names the requirement it proves. Commands run from the
repository root; build prerequisites are in [docs/system/build.md](../../docs/system/build.md).

## Q1. No old name in the code (FR-012, SC-003)

```sh
git grep -i -a -l -E 'onepass|formerly|former name|rebrand' -- . ':!specs/002-rebrand-sandi/' ':!.claude/skills/'
git ls-files | grep -v '^specs/002-rebrand-sandi/' | grep -i onepass
git grep -n -i -E "'O', *'N', *'E', *'P'|4F 4E 45 50 41 53 53|4f4e455041535300" -- . ':!specs/002-rebrand-sandi/'
```

Expected: no output from any of them. `-a` also searches binary files such as the test vault and
the rendered diagrams. `.claude/skills/` is left out because it holds the spec-kit tool's own
instructions, which use "formerly" in a generic sense. Also read README, `docs/README.md` and the constitution once for any sentence
that implies the product had another name.

## Q2. Build, tests, checks (FR-013, SC-004)

```sh
go mod verify && go build ./... && make test && make lint && make nonet && make notices-check
```

Expected: all pass. `go list -m` prints `github.com/herryg91/sandi`.

## Q3. Vault signature and test vault (FR-004 to FR-006, FR-010, SC-002)

```sh
xxd -l 16 testdata/vault-v1.sandi
go test ./internal/pkg/cryptobox/ ./internal/domain/vault/repository/vault_repository/ -run 'Header|Fixture|Tamper' -v
```

Expected: the dump starts `5341 4e44 4900 0000 0001`; the fixture opens with its test-only master
password; the "wrong signature" cases return `VAULT_NOT_SANDI` and leave the file unchanged.

## Q4. On screen (FR-001, User Story 1, SC-001)

`make run`, then walk the screen flow: welcome → create (suggested name `Passwords.sandi`) →
add an entry → lock → unlock → settings → force a conflict (edit the file from a second copy of
the app) → save as copy. Expected: every window title and the wordmark say Sandi; the copy is
named `Passwords (conflict … ).sandi`; opening any non-vault file says "This file is not a Sandi
vault".

## Q5. License files (FR-014 to FR-016, SC-005)

```sh
curl -s https://www.gnu.org/licenses/gpl-3.0.txt | diff - LICENSE && echo LICENSE ok
grep -l 'GPL-3.0-or-later' README.md NOTICE .specify/memory/constitution.md
make notices && git diff --exit-code THIRD_PARTY_NOTICES.txt
```

Expected: `LICENSE ok`; all three files listed; no diff. `NOTICE` has the section 7 font
permission ([contracts/license-files.md](contracts/license-files.md)). CI's license step passes
with the allow-list.

## Q6. Packages (FR-002)

```sh
make apk && aapt2 dump badging Sandi.apk | grep -E "package: name='io.github.herryg91.sandi'|application-label:'Sandi'"
make apk-check
make mac-app && ls -d Sandi.app
```

Expected: both lines match; `apk-check` passes (still no permissions); the app launches from
`Sandi.app` and shows "Sandi" in the menu bar.
