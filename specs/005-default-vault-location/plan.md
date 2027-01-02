# Implementation Plan: Default vault folder on macOS

**Branch** `feat/macos-vault-folder` · **Date** 2027-01-01 · **Feature** `005-default-vault-location`

**Input** [Specification and clarifications](spec.md) · [Mockups](mockups/requirements.html) · **Baseline** `8d2debf`

## Summary

On macOS, propose `~/.sandi/Passwords.sandi` on every new Create form.
The folder can be absent until the user confirms valid creation details.
**Change** edits just the stem, with a fixed `.sandi` label. **Use default
folder** restores the proposed parent without losing the name. **Open vault**
keeps its previous starting order and offers **Sandi folder** for direct access.

The existing Access usecase remains the entry point. A new macOS initial
writer publishes the encrypted file at the selected name only if that name
is free. It can create one missing home child. Every other parent must exist.
The choice of storage location never changes an existing vault.

| View | Before | Proposed |
| --- | --- | --- |
| Layers | [004 architecture](../004-folders-and-items/diagrams/architecture.html) | [Create and Open on macOS](diagrams/architecture.html) |
| New file | [Original creation sequence](../001-vault-basics/diagrams/seq-create.html), now writing v3 | [Validate, stage, publish, verify](diagrams/seq-create.html) |
| Open and unlock | [004 open sequence](../004-folders-and-items/diagrams/seq-open.html) | [Navigate, select, inspect, unlock](diagrams/seq-open.html) |

The new diagrams describe the proposed behavior. The two storage symbols
in the architecture represent a preference and a folder. No database is added.
The [v3 layout](../../docs/vault-format.md), [subsequent saves](../004-folders-and-items/diagrams/seq-save.html)
and [conflict decisions](../004-folders-and-items/diagrams/seq-conflict.html) remain unchanged.

## Technical Context

| Topic | Decision |
| --- | --- |
| Language and dependencies | Go 1.27.5, Fyne v2.8.4 and golang.org/x/sys v0.51.0, as pinned in [go.mod](../../go.mod). No dependency changes. |
| Target and project | Existing offline GUI. Scope new behavior to macOS desktop. Keep other creation flows intact. Allow Windows compatibility changes and lightweight automated checks when available. Defer manual Windows testing and review. No Windows sign-off is required. Dedicated voice and screen reader development and testing are excluded. |
| Storage | One encrypted v3 vault, existing backup rules, existing last-vault preference. No schema changes, automatic moves, index or directory scan at startup. |
| Limits | One confirmed destination per request. Preserve existing vault size and item limits. List only the current folder and inspect only the selected file. |
| Performance | No key derivation on preview, navigation or header inspection. Check search under 100 ms per query for 1,000 items, laptop unlock around 0.5–1 s and the existing phone budget of at most 2 s as described in [validation](quickstart.md#2-automated-checks). |
| Tests | In-memory tables, isolated filesystem and repository tests, Fyne headless flows, a Mac walkthrough, race and interruption checks. |
| Constraints | No UI import of filestore, no platform calls in the domain, no secret logging, no plaintext staging. Keep the existing supported file formats and portability. |

## Constitution Check

[Constitution v2.0.1](../../.specify/memory/constitution.md) · [Conventions](../../docs/CONVENTIONS.md)

| Principle | Before research | After design | Basis for this change |
| --- | --- | --- | --- |
| I · Offline | Pass | Pass | Existing filesystem and UI libraries. Check imports and observe the rebuilt Mac app for TCP and UDP activity during the [offline walkthrough](quickstart.md#3-offline-walkthrough). |
| II · One file | Pass | Pass | Only the suggested location changes. Custom folders, renamed files and portable copies still work. |
| III · Untrusted storage | Pass | Pass | Only sealed bytes reach the initial writer. Published files retain the current protected payload. |
| IV · Cryptography | Pass | Pass | No changes to parameters, primitives, keys or header. The writer receives no master password. |
| V · Durability | Pass | Pass | Same-directory staging, exclusive publication, sync, verification and collision recovery. No new save or upgrade path. |
| VI · Runtime hygiene | Pass for 005 | Pass for 005 | Retain masking, wiping and lock guards. The [pre-existing Android clipboard exception](../004-folders-and-items/plan.md#complexity-tracking) remains outside this change. |
| VII · Verification | Pass | Pass | Test-first storage failures, deterministic interruption at publication and isolated Fyne flows. Require the [runtime network check](quickstart.md#3-offline-walkthrough) before merge. |
| VIII · Layers | Pass | Pass | Existing Access and Vault methods. Only repository Create selects the initial writer. UI handles location selection. |
| IX · Functions | Pass | Pass | Screens own callbacks. Use one level of genuinely shared helpers. No forwarding methods or private call chains. |
| X · Visuals | Pass | Pass | Existing story and screen views, before/after architecture and sequences for both changed flows. |
| XI · Open source | Pass | Pass | English artifacts, synthetic examples, no new module, asset license or private source required. |

**Gate result** Both design checks pass for 005. No new deviation requires
complexity tracking. The controls in this table are design requirements.
Before merging changes to file creation, document the review of III, IV, V,
VI and VII and run the [verification guide](quickstart.md).

## Project Structure

### Documentation (this feature)

| Artifact | Purpose |
| --- | --- |
| [research.md](research.md) | Evidence, decisions and alternatives for the pending parent, toolkit limitations and safe publication |
| [data-model.md](data-model.md) | Ownership, filename validation and transitions |
| [contracts/ui.md](contracts/ui.md) | Interaction rules, shortcut availability, keyboard and cancellation |
| [contracts/operations.md](contracts/operations.md) | Internal write contract, error boundaries and compatibility |
| [quickstart.md](quickstart.md) | Focused test commands, failure cases, isolated relaunch walkthrough and performance checks |
| `diagrams/` and `diagrams/src/` | Standalone HTML and editable Archify inputs for the three views above |

### Source Code (repository root)

| Proposed change area | Responsibility |
| --- | --- |
| `internal/ui/create.go` and Mac-specific UI files | Represent a proposed parent without listing it. Distinguish new creation from the shared Save as a copy dialog. Hold the confirmed URI and draft independently. |
| `internal/ui/platform_desktop.go`, `welcome.go` and a Mac chooser | Keep `startFolder` and `pickerStart` semantics. Route macOS Open through the Sandi chooser when possible and keep the full dialog for Browse. Both paths call the same selection callback. |
| `internal/domain/vault/entity.go` | One shared constant for the default folder name. No filesystem operation or additional persisted field. |
| `internal/domain/vault/repository/vault_repository/create.go` | At the existing initial write point, select the optional writer after encryption. Keep session setup, wiping and lock decisions. |
| `internal/pkg/filestore/store.go` and new `initial_darwin.go` | Define the capability and implement directory-relative initial publication. Restrict to desktop Darwin, excluding iOS. Reuse the primitive from `publish_darwin.go`. |
| `internal/pkg/apperror/apperror.go` | Stable create-specific failure messages. Existing callers retain their current codes. |
| `internal/ui/`, `internal/pkg/filestore/`, `internal/domain/vault/repository/vault_repository/` and `tests/` | New tests and corrected expectations for changed default destinations. |
| `Makefile` | Run both the existing repository crash suite and the new file adapter interruption test in `test-crash`. |
| `docs/` at implementation time | Update the Create and Open pages, picker order, save mechanics, build/test assumptions, architecture and threat model with the implemented behavior. |

**Structure decision** Retain the current single module and platform wiring.
Use a dedicated Mac creation dialog for the proposed directory and fixed
suffix. Keep the existing listable-folder dialog for copies and other platforms.
Use build-selected UI code at the existing platform boundary. Do not branch on
button labels. Keep the UI kit for Sandi controls and the existing Fyne dialog
for full filesystem navigation.

## Implementation sequence

1. **Storage boundary.** Start with local-volume, competing writer and failure
   tests. Introduce the initial writer and verify repository dispatch, including
   older stores and inherited methods on test doubles. Existing create checks
   must remain green with explicit parents. Use the [per-call filesystem operations](contracts/operations.md#deterministic-publication-tests)
   to exercise failure and interruption in the same writer used by the app.
2. **Create and Change.** Introduce the proposed location and Mac-only editing
   behavior together with the headless tests and fixture changes below. Keep the
   access contract and domain validations intact.
3. **Open and reopen.** Extend the picker with read-only directory navigation,
   one-click access and Browse. Verify same-named vaults, stale results and
   last-vault persistence. Finish the documentation and [acceptance checks](quickstart.md).

Detailed work items belong to `$speckit-tasks`.

## Regression risks and acceptance

| Risk | What proves it is handled |
| --- | --- |
| Missing default mistaken for an invalid choice | US1 / SC-001. Preview, Back and invalid input leave no folder. A valid first create and reuse each take zero folder selections. |
| Name changes affect copies or unrelated dialogs | US2 / SC-002. Cover the [name table](data-model.md#validation), independent draft fields, reset, cancel and the existing copy workflow. Locate the editable stem in `tests/keyboard_test.go` without assuming the old placeholder. |
| A competing file is replaced or a failed operation changes the remembered vault | US2 / SC-003. Verify original bytes, exact error and unchanged preference, including post-move uncertainty. |
| Hidden parent or equal filenames cause the wrong vault to open | US3 / SC-004. Assert the full URI at Unlock and after relaunch. A shortcut alone cannot inspect or remember a vault. |
| Test helpers expect every vault in the home root | Adapt `tests/helpers_test.go` and `tests/create_test.go` for the Mac creation target. In `tests/conflict_test.go`, `tests/backup_desktop_test.go` and `tests/typed_backup_test.go` assert against the actual vault or selected destination directory. Retain legacy home fixtures and picker precedence tests. |
| Folder browsing changes another feature | Compare ordinary backup, upgrade copy and secret transfer starting locations against [existing rules](../../docs/howitwork/file-picker.md). |
