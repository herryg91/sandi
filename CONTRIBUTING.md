# Contributing to Sandi

Thank you for helping. Sandi is a password manager, so every change is held to a high bar:
it must keep the vault safe, keep the app offline, and be easy to review.

**Found a security problem?** Do not open an issue. Follow [SECURITY.md](SECURITY.md).

## Before you start

- **Read the rules.** The [constitution](.specify/memory/constitution.md) is the project's
  binding rule set: offline only, one encrypted file, proven cryptography, tested security,
  clean architecture. [docs/CONVENTIONS.md](docs/CONVENTIONS.md) spells out how the Go code is
  written. A change that breaks a rule there is not merged, however useful.
- **Open an issue first** for anything bigger than a small fix, so we can agree on the approach
  before you spend time on it.
- **Some changes will not be accepted**: anything that opens a network connection (sync,
  accounts, telemetry, update checks, favicons), a database or extra files holding vault data,
  home-made cryptography, a recovery or backdoor for the master password, or a dependency whose
  license is not compatible with GPL-3.0-or-later.

## How work is done

Features follow a spec-driven flow. Each feature has a folder in [specs/](specs/) with its
spec (what and why), plan (how), tasks, and diagrams:

1. **Specify**: user stories, requirements, success criteria.
2. **Plan**: technical design, research decisions, a Constitution Check.
3. **Tasks**: an ordered task list.
4. **Implement**: code, tests and docs together.

Small fixes do not need a spec. A change to the vault format, the cryptography, key handling or
file saving always does, and its review names the constitution principles it was checked against.

## Setting up

You need Go 1.26.5 and a C toolchain (Fyne uses CGO). On Linux also
`libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev`.

```sh
make build   # ./sandi
make run     # run with a throwaway home folder
make test    # the tests, slow ones skipped
```

Every target: [docs/system/build.md](docs/system/build.md).

## Making a change

- **Branch** from `main`; never commit to `main` directly.
- **Tests come with the change.** Cryptography and vault-format code is written test-first: the
  test is written and seen to fail before the code. Domain and usecase code gets table-driven
  unit tests with fakes; each UI flow gets a test with Fyne's test driver.
- **Use fake data only.** Test vaults use throwaway master passwords marked as test-only. Never
  commit a real vault, a real password, personal data, or a local path.
- **Update `docs/` in the same change.** `docs/` describes the app as it is built today; if your
  change makes a page wrong, fix the page. New terms go in [docs/glossary.md](docs/glossary.md).
- **Write in English**, in plain words.
- **New dependencies** are rare. Say in the pull request why it is needed, pin an exact version,
  and check its license, its maintenance, its known vulnerabilities, and that it has no network
  code.

Before you open a pull request, all of these must pass:

```sh
go mod verify
make test
make lint     # golangci-lint with the layer rules
make nonet    # no new network code
```

CI runs them on Linux, macOS and Windows, plus a vulnerability scan and a license check.

## Commits and pull requests

- Commit messages start with a type and say what changed: `feat: …`, `fix: …`, `docs: …`,
  `test: …`, `chore: …`. Mention the spec number when there is one (`feat: 003 …`).
- Sign off every commit (`git commit -s`). The sign-off certifies the
  [Developer Certificate of Origin](https://developercertificate.org/): that you wrote the
  change, or have the right to submit it under the project's license.
- In the pull request, say what changed, why, how you tested it, and which constitution
  principles it touches.

## License of contributions

Sandi is licensed under GPL-3.0-or-later (see [LICENSE](LICENSE) and [NOTICE](NOTICE)). By
contributing, you agree that your contribution is licensed under the same terms.
