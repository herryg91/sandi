# Implementation Plan: Vault Backup

**Branch** `feat/drive-backup` · **Date** 2026-12-19 · [Specification](spec.md) · [Visual requirements](mockups/overview.html) · [Preview](mockups/requirements.html)

## Summary

Add manual backup to Settings for a clean, unlocked vault. Read the saved
ciphertext once, compare it to the authenticated session's fingerprint and deliver
those exact bytes. Leave the active file, previous version, password and last-used
selection alone. Users can open a separate working copy through existing Open vault.

| Surface | Action | Sandi's responsibility ends at |
| --- | --- | --- |
| Desktop | Save backup as… | Create a new file in a folder supporting atomic no-replace moves. Offer another local folder and browser guidance if unsupported. |
| Android | Share backup | Launch of the system chooser with a temporary read grant for one encrypted snapshot. |
| Android | Save to device | Create a new encrypted file in Downloads → Sandi, even offline. |

Drive is one possible recipient. No Drive SDK, OAuth, remote status tracking,
background synchronization, entry conversion or in-place replacement.

| Design view | Purpose |
| --- | --- |
| [Before](../001-vault-basics/diagrams/architecture.html) → [Proposed backup path](diagrams/architecture.html) | Add one usecase and platform output adapters within the existing layers. |
| [Local save sequence](diagrams/seq-save.html) | Shared snapshot check and exclusive publication on desktop or Android. |
| [Android share sequence](diagrams/seq-share.html) | Private staging, chooser and an independent read by the receiving app. |
| [Existing file layout](../001-vault-basics/diagrams/vault-format.html) | Format and cryptography remain unchanged. |

## Technical Context

| Topic | Decision |
| --- | --- |
| Language and project | One Go GUI module, installed and pinned toolchain go1.26.5. Desktop macOS, Windows, Linux and Android. |
| Dependencies | Existing Fyne v2.8.4, x/sys v0.51.0, x/crypto v0.61.0 and godbus/dbus v5.2.2. Use the platform SDK and existing JNI bridge. No new runtime dependency or bundled third-party asset. |
| Storage | Portable encrypted vault, dated independent copy, short-lived Android private staging. No new saved preferences or format changes. |
| Scale | One request per session at a time. Bound reads by the existing 64 MiB file limit. Stop on overflow. Exercise small, typical, 10,000-entry and near-limit fixtures. |
| Performance | Measure laptop unlock with BenchmarkUnlock and 1,000-entry search with BenchmarkSearch1000 via `make bench`. Target 0.5–1 s laptop unlock, ≤2 s mid-range phone unlock and <100 ms search on both. Repeat on phone with a timing build around unlock and search using synthetic data. |
| Backup responsiveness | Measure elapsed time and peak memory on small and near-limit files. Keep I/O off the UI thread, check cancellation between stages and verify lock while I/O stalls. Evaluate user-facing timing separately under SC-001 and SC-004. |
| Testing | Table-driven Go fakes, temporary filesystem, race and crash tests, Fyne headless flows, APK checks, test receiver and physical-device Drive round trips. |

## Constitution Check

[Constitution v2.0.1](../../.specify/memory/constitution.md) · The checks below assess
the proposed design. Runtime and device results are implementation gates.

| Principle | Before research | After design |
| --- | --- | --- |
| I. Offline | Local fallback required | Existing Fyne network imports remain fenced by netguard and `make nonet`. CI builds and inspects the APK. Check native glue and process traffic separately. Only external apps transfer. |
| II. Portable file | One independent vault | Pass. One ordinary encrypted file and no index. Share staging is temporary. |
| III. Untrusted storage | Ciphertext only | Pass. Generic names, no new plaintext, password, key or entry metadata. |
| IV. Cryptography | Existing format | Pass. Copy verified bytes. No encryption operation, new algorithm or change to ordinary save. |
| V. Durability | No working-file changes | Pass by design. Separate exclusive publication, no replacing rename, retain existing previous version. Fail closed on unsupported storage. |
| VI. Runtime hygiene | Lock stays active | Pass. Cancellable request, no key capture, scoped read grant and bounded staging. Existing clipboard behavior unchanged. |
| VII. Tests | Test-first coverage required | Pass by design. See [validation guide](quickstart.md) for fakes, UI, crash, lock and leak cases. |
| VIII. Layers | Reuse vault domain | Pass. UI calls one usecase per action. Domain owns policy, repository owns snapshot, adapters own I/O. Extend depguard coverage. |
| IX. Functions | No wrapper-only methods | Pass. Keep action logic inline and shared helpers one level deep. |
| X. Visuals | Keep platform mockups and flow diagrams | [Local requirements page](mockups/overview.html) brings stories, flows, acceptance criteria and both previews together. Before/after and both proposed file sequences are linked above. |
| XI. Open source | Retain GPL-3.0-or-later | Pass. No added libraries or bundled assets. Use synthetic fixtures and check notices, licenses and vulnerabilities. |

**Gate result.** Proceed to task breakdown. No non-negotiable deviation.
Carry forward the toolchain exception and review the Android glue below. A failed
no-overwrite, lock, URI isolation or no-network test blocks the affected implementation.

## Project Structure

### Documentation

| Deliverable | Location |
| --- | --- |
| Requirements and acceptance | [Spec](spec.md) · [Checklist](checklists/requirements.md) · [Screens](diagrams/screen-flow.html) · [User flows](diagrams/user-flows.html) · [States](diagrams/vault-states.html) |
| Phase 0 decisions | [Research](research.md) |
| Phase 1 design | [Data model](data-model.md) · [Actions, files and errors](contracts/backup.md) · [Android sharing](contracts/android-share.md) |
| Validation after implementation | [Quickstart](quickstart.md) |

### Source code

| Path | Planned change |
| --- | --- |
| `main.go`, `internal/ui/app.go` | Wire the backup usecase alongside existing cases. |
| `internal/ui/settings.go`, `internal/ui/platform_*.go` | Preserve Settings controls, expose the platform actions, collect draft state and folder choice, handle late results on the UI thread. |
| `internal/usecase/backup/` | Coordinate local request, confirmation, cancellation and Android share. Return display-safe outcomes. |
| `internal/domain/vault/` | Track retained edits and operation lifetime, bind authorization to a clean, current session and invalidate it on changes. |
| `internal/domain/vault/repository/vault_repository/` | Compare bounded source bytes with session fingerprint without opening secrets. Dispatch the verified copy to storage. |
| `internal/pkg/filestore/`, `internal/pkg/saf/` | Add read-only source access, no-replace desktop publication and Android MediaStore pending downloads. Keep working-file journal semantics. |
| `internal/pkg/androidx/`, `scripts/android/BackupProvider.java` | Foreground chooser bridge, private snapshot access and minimal Android provider and MediaStore bridge. |
| `AndroidManifest.xml`, `scripts/apk-relink.sh`, `Makefile`, `.github/workflows/ci.yml` | Package the provider in both variants. Keep the arm64 APK job on pull requests and main pushes. Reject extra permissions or inspection errors and extend the check to the provider and DEX. |
| `internal/pkg/apperror/`, `tests/`, package tests | Stable backup errors, headless flows, failure injection, lifecycle and security regressions. |
| `docs/` | At implementation update feature guide, threat model, platform/build notes and index with observed behavior and limits. |

## Delivery order and evidence

1. Prove the two platform boundaries with synthetic data first. Test competing
   creator and interrupted publication on supported storage, then signed APK
   launch, restricted URI access and a physical phone Drive transfer. Record
   device, OS and results. Do not weaken safety to accommodate a provider.
2. Add failing tests for retained edits, byte fidelity, source changes, cancelled
   requests and lock races. Build the common snapshot path behind the domain.
3. Deliver desktop local save, then Android local save and Share. Exercise every
   visible action through Fyne and verify new error handling avoids the ordinary
   save-conflict flow.
4. Run [the complete matrix](quickstart.md), including all six cross-platform
   directions, and update documentation. Review file handling explicitly against
   I–VII, layer boundaries against VIII–IX, and visuals and licensing against X–XI.
5. Verify the finished wiki against those results. Correct discrepancies in
   existing pages and check the index and links. Draft pages during implementation.

## Complexity Tracking

| Decision | Why needed | Alternative considered |
| --- | --- | --- |
| Existing Go 1.26.5 pin below latest stable | Preserve the [owner's toolchain decision](../001-vault-basics/research.md#r1-go-version) and reproducible baseline. | Upgrade separately with platform compatibility and security review. |
| Minimal Android provider class outside Go | Android requires a manifest-resolvable component for private file access. All vault logic stays in Go. | Jetpack packaging brings more dependencies. Sharing the working file would violate isolation. |
| Separate file publication path | An archive must never replace another file or rotate working-vault siblings. | The ordinary save and conflict-copy paths have different side effects. See [research](research.md). |
