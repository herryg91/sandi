# Implementation Plan: Folders and items with several credentials

**Branch** `feat/folders-and-items` · **Date** 2026-12-30 · **Spec Kit feature** `004-folders-and-items`

**Input** [Requirements](spec.md) · [Mockups](mockups/requirements.html)

## Summary

An entry becomes an **item** with 1–20 **credentials**, and items can be in a **folder**. Everything stays in one
encrypted file, now in format version 3. Versions 1 and 2 are read but no longer written.

| Question | Decision | Why |
| --- | --- | --- |
| New domain? | No. `vault` holds Folder, Item and Credential. | One file, one key, one save ([R1](research.md#r1--one-domain)) |
| New usecase? | One, `tidy`: folders, moving, merging | Its own business case ([R2](research.md#r2--one-new-usecase-tidy)) |
| Old formats | Converted while reading. The rest of the code knows one model. | One writer ([R3](research.md#r3--older-formats-are-read-never-written)) |
| Upgrade | Asked at the first saved change, with the URL texts it removes | [R4](research.md#r4--when-to-ask-for-the-upgrade), [R5](research.md#r5--cleaning-the-url-field) |
| Secrets | Sealed for their own credential. A merge moves them unopened. | [R6](research.md#r6--ids-and-sealed-secrets) |
| Keeping it tidy | Rename first, with no change of behaviour, then five steps that each leave a working app | [Order of work](#order-of-work) |

### Design views

| Area | Before | After |
| --- | --- | --- |
| Layers | [003](../003-add-secret-types/diagrams/architecture.html) | [Layers](diagrams/architecture.html) |
| File | [Version 2](../003-add-secret-types/diagrams/vault-format.html) | [Version 3](diagrams/vault-format.html) |
| Open | [003](../003-add-secret-types/diagrams/seq-open.html) | [Any version](diagrams/seq-open.html) |
| Save | [003](../003-add-secret-types/diagrams/seq-save.html) | [Save and upgrade](diagrams/seq-save.html) |
| Conflict | [003](../003-add-secret-types/diagrams/seq-conflict.html) | [Both choices can ask](diagrams/seq-conflict.html) |
| Merge | None | [Merge](diagrams/seq-merge.html) |

Create writes version 3 and is otherwise [as before](../003-add-secret-types/diagrams/seq-open.html). Upload, download, reveal, copy and backup keep their
flows ([003](../003-add-secret-types/plan.md#design-views), [002](../002-drive-backup/diagrams/seq-save.html)) and work on a credential instead of an entry.

## Technical Context

| Topic | Decision |
| --- | --- |
| Language | Go 1.27.5, one module, one GUI app |
| Platforms | macOS, Windows, Linux, Android, with Fyne v2.8.4 |
| Dependencies | None added ([R15](research.md#r15--dependencies)) |
| Storage | One encrypted vault file, atomic save, `.bak`, and one kept copy for each upgrade |
| Scale | 10,000 items, 20 credentials per item, 100 folders, 64 MiB per vault |
| Performance | Search of 1,000 items with 3,000 credentials under 100 ms. Unlock 0.5–1 s on a laptop and at most 2 s on a mid-range phone. Measured with `make bench` and on [devices](quickstart.md#4-record). |
| Tests | Table tests with fakes, fixtures, fuzzing, crash and race runs, Fyne headless flows, device walkthroughs |
| Open questions | None |

## Constitution Check

[Constitution v2.0.1](../../.specify/memory/constitution.md). Checked before research and again after design.

| Principle | Before | After | Note |
| --- | --- | --- | --- |
| I · Offline | Pass | Pass | No new dependency or permission. `net/url` and `net/netip` only parse text. |
| II · One file | Pass | Pass | Folders are inside the vault. Nothing new in the preferences. |
| III · Untrusted storage | Pass | Pass | Folder and credential names, counts and order are encrypted. The header is unchanged. |
| IV · Cryptography | Pass | Pass | Same algorithms, parameters and fresh salt and nonce |
| V · Durability | Pass | Pass | Upgrade is asked, the old file is kept and verified, every version still opens |
| VI · Runtime secrets | One deviation | One deviation | The known Android clipboard deviation now also covers a short secret text ([below](#complexity-tracking)) |
| VII · Tests | Pass | Pass | Codec and upgrade tests are written first. Round trips of versions 1 and 2 use test-only writers. |
| VIII · Layers | Pass | Pass | `tidy` joins the usecase map. No usecase calls another. |
| IX · Functions | Pass | Pass | One shared `save` step as today. UI parts are kit types, not chains of private functions. |
| X · Visuals | Pass | Pass | Six diagrams, before and after |
| XI · Open source | Pass | Pass | English, sample data only, no new license |

**Result** Pass. The deviation concerns a principle that is not marked non-negotiable.

## Order of work

Each step ends with all checks green and an app that works. Each is at least one commit of its own.

| Step | Content | Stories | Done when |
| --- | --- | --- | --- |
| 0 · Rename | `Entry` → `Item` in code, no other change ([R14](research.md#r14--names-in-code-and-error-codes)) | | The same tests pass, only renamed |
| 1 · Model and format | Item with one credential, version 3, conversion, upgrade question, URL rule. Tests first. | 3 | An old vault opens, upgrades and compares equal. The screens look as before, with new words. |
| 2 · Several credentials | List rows, pages, the four form parts, file slots, one readable secret, leaving a form, Android copy | 1, 2 | A login, a PIN and a file live in one item |
| 3 · Folders | Folder menu, field in the form, search across folders | 4 | |
| 4 · Tidy up | Selection, move, merge | 5 | |
| 5 · Release | Freeze the version 3 fixture, devices, screen readers, release notes | all | [Quickstart](quickstart.md) is recorded |

`docs/` changes in the same commit as the behaviour it describes, not at the end. Steps 1 and 2 carry the most risk and need the closest review:
step 1 for III, V and VII, step 2 for VI.

**Do not release between step 1 and step 5.** The format may still change in place until then, and a vault written by a build in between might not open later.

## Project Structure

### Documentation (this feature)

| File | Content |
| --- | --- |
| [research.md](research.md) | Decisions and what was rejected |
| [data-model.md](data-model.md) | Entities, limits, operations, merge |
| [contracts/vault-format.md](contracts/vault-format.md) | Version 3, byte by byte |
| [contracts/operations.md](contracts/operations.md) | Methods, save step, errors |
| [contracts/ui.md](contracts/ui.md) | What the mockups cannot show |
| [quickstart.md](quickstart.md) | How to prove that it works |
| `diagrams/`, `diagrams/src/` | Diagrams and their sources |

### Source Code (repository root)

| Path | Change |
| --- | --- |
| `internal/domain/vault/` | `entity.go` gets the new model and the URL rule. `entry.go` becomes `item.go`, with new `credential.go`, `folder.go` and `merge.go`. `upload.go` gets slots, `helpers.go` the cleaned copy and the new question. |
| `internal/domain/vault/repository/vault_repository/` | `codec.go` writes and reads version 3. `codec_old.go` reads 1 and 2. Their writers move to test files. `save.go` compares both formats. |
| `internal/usecase/safekeeping/`, `transfer/` | Items and credentials, copy rule, file slots |
| `internal/usecase/tidy/` | New |
| `internal/pkg/cryptobox/`, `apperror/` | Version 3, new codes and messages |
| `internal/ui/` | `list.go`, `details.go` and `form.go` built from parts. New files for the parts, folders, selection and merge. `app.go` gets the readable secret and the leaving step. |
| `main.go`, `docs/CONVENTIONS.md` | `tidy` in the wiring and in the usecase map |
| `testdata/`, `tests/` | `vault-v3.sandi` and the new flows. Versions 1 and 2 stay as they are. |
| `docs/` | `features/entries.md` becomes `items.md` with its links, new `features/folders.md`, and search, conflicts, backup, save, sealing, clipboard, screen readers, architecture, glossary, threat model and format |

**Structure decision** Same app, same two domains, one usecase more.

## Risks

| Risk | What is done |
| --- | --- |
| `form.go` already has 354 lines and gets several blocks | It is split into the kit parts **before** the second block is added (step 2) |
| A row in the reused list keeps the action of another item | All parts of a row are set together, with a test that scrolls and copies |
| Fyne's list with rows of different kinds on a phone | Tried first in step 2. If scrolling is not smooth, credential rows get the height of item rows. |
| The upgrade removes a text the user wanted | It is listed first, and the kept copy has it |
| One device upgraded, the other still on 0.3.0 | The old app refuses the vault and changes nothing. The dialog and the release notes say to update every device. |
| Memory near the 64 MiB limit | Same buffers as today. Measured in step 5. |

## Complexity Tracking

| Deviation | Why needed | Simpler alternative rejected because |
| --- | --- | --- |
| **VI** On Android the clipboard is cleared **without checking** that it still holds Sandi's value. Known for passwords since [001](../001-vault-basics/plan.md#complexity-tracking), now also for a secret text of one line and at most 1,024 bytes. | Android 10 and later do not let an app in the background read the clipboard. The owner wants to copy a PIN like a password (spec, Clarifications). | Refusing the copy, as today, makes the user read a PIN from the screen and type it. The cost stays the same: something copied elsewhere in the meantime may be cleared. Longer texts stay refused. |
