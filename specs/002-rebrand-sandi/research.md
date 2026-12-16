# Research: Rebrand to Sandi, and GPL-3.0-or-later

Each item: **Decision**, **Rationale**, **Alternatives considered**. Inputs:
[spec.md](spec.md), constitution v2.0.0, and a survey of the code at commit `6e49f07`
(737 case-insensitive matches of the old name across 120+ files).

## R1. The Sandi signature bytes

- **Decision**: `53 41 4E 44 49 00 00 00` (`SANDI\0\0\0`), at offset 0, 8 bytes, as before.
  Format version stays `1`.
- **Rationale**: Same length and position as the old signature (FR-004), so no other header
  offset moves and the reader rules are unchanged. ASCII plus NUL padding keeps the file easy to
  recognise in a hex dump, as the old signature was. Format version 1 was never released
  (constitution, Development Workflow: never-released formats MAY change in place), so no bump
  and no migration.
- **Alternatives considered**: `SANDIVLT` (no padding; less readable, no benefit). A PNG-style
  signature with line-ending and EOF bytes to catch text-mode corruption (useful for formats
  sent through text pipes; vault files are always written as binary, so not worth the oddity).
  Bumping to version 2 (would imply a version 1 that newer builds must open, which Sandi
  deliberately does not).

## R2. What happens to a file with the old signature

- **Decision**: Nothing special. `ReadHeader` compares the first 8 bytes to the Sandi signature;
  any mismatch, including the old one, gives `VAULT_NOT_SANDI`. No code, test or string spells
  the old signature.
- **Rationale**: FR-006 and FR-012. The existing "wrong magic" table test already covers a
  foreign signature; one more case uses an arbitrary 8-byte ASCII signature that is not Sandi's.
- **Alternatives considered**: A dedicated "this is an old pre-release file" message (needs the
  old bytes in the code, which FR-012 forbids, and no user has such a file).

## R3. File names: default, picker, conflict copy

- **Decision**:
  - The create screen suggests `Passwords.sandi` and appends `.sandi` when the typed name has
    no dot.
  - The conflict copy keeps the original's extension: `base + " (conflict …)" + ext`, where
    `ext = filepath.Ext(name)` (empty if the name has none). Today the code strips and appends a
    fixed extension, which would turn `x.sandi` into `x.sandi (conflict …).<old>`.
  - Backups (`<name>.bak`) and temporaries (`.<name>.tmp-…`) already derive from the vault's own
    name; no change.
  - The open flow uses the system file picker with no extension filter today; it stays that way,
    since the signature, not the name, decides (spec Edge Cases).
- **Rationale**: FR-007, FR-008, and the spec's rule that the extension decides nothing.
- **Alternatives considered**: Adding a `.sandi` filter to the open picker (blocks a vault that
  was renamed or synced with a changed name; Android's picker filters by MIME type, which a
  custom extension does not have).

## R4. Module path and every code identifier

- **Decision**: One mechanical rename, then targeted edits:
  - `github.com/herryg91/onepass` → `github.com/herryg91/sandi` in `go.mod`, every import,
    `.golangci.yml` (depguard rules), `scripts/nonet` (allow-list edges).
  - Identifiers and strings per [contracts/naming.md](contracts/naming.md): error code, messages,
    theme color and size names, the cgo function in `syslock`, the crash-test environment
    variable, window titles, the welcome wordmark, comments.
  - Fyne preferences are keyed by app ID, so the new ID starts with empty preferences; no code.
- **Rationale**: FR-011, FR-012. Import groups stay sorted: only the suffix after
  `github.com/herryg91/` changes and every internal import shares it.
- **Alternatives considered**: A `replace` directive or vanity import path that keeps the old
  path working (leaves the old name in `go.mod`; nobody imports this module).

## R5. App identity and build artifacts

- **Decision**: App ID `io.github.herryg91.sandi` in `FyneApp.toml`, `main.go`, `Makefile` and
  `AndroidManifest.xml`; `Name = "Sandi"`, `BuildName = "sandi"`; Android `android:label="Sandi"`
  and `android.app.lib_name = "sandi"`; binaries `sandi`, `Sandi.app`, `Sandi.apk`.
- **Rationale**: FR-002. The Android `lib_name` must match the native library the fyne tool
  builds from the build name; both change together, and `make apk` plus `aapt2 dump` proves it
  (quickstart Q6).
- **Alternatives considered**: Keeping the old app ID to preserve preferences (the old name
  would stay in the code and on the device; nothing to preserve, spec Assumptions).

## R6. Dependency and asset licenses against GPL-3.0-or-later

- **Decision**: Compatible. Every module linked into the macOS, Linux, Windows or Android build
  (`go list -deps` for each target) and every bundled asset was checked:

| License | Modules and assets |
|---|---|
| BSD-3-Clause | `fyne.io/fyne/v2`, `FyshOS/fancyfs`, `fsnotify`, `fyne-io/image`, `fyne-io/oksvg`, `go-gl/glfw` (Go part), `go-text/render`, `go-text/typesetting`, `srwiley/oksvg`, `srwiley/rasterx`, `golang.org/x/{crypto,image,net,sys,text}`, Go standard library |
| BSD-2-Clause | `godbus/dbus/v5` |
| MIT | `BurntSushi/toml`, `anthonynsimon/bild`, `clipperhouse/uax29`, `go-gl/gl`, `jeandeaual/go-locale`, `jsummers/gobmp`, `mattn/go-runewidth`, `nicksnyder/go-i18n`, `yuin/goldmark`; the zxcvbn password list; Fyne's EmojiOne font |
| ISC | `nfnt/resize` |
| Apache-2.0 | `fyne.io/systray`, `rymdport/portal` (compatible with GPL-3.0, not with GPL-2.0) |
| zlib | GLFW C sources compiled by `go-gl/glfw` |
| SIL OFL 1.1 | IBM Plex Sans and Mono (ours); Noto Sans and Inter Symbols (embedded by Fyne) |
| Bitstream Vera | DejaVu Sans Mono Powerline (embedded by Fyne) |

  No GPL-2.0-only, AGPL or proprietary component. The fonts need R7.
- **Rationale**: FR-015, FR-016, constitution XI.
- **Alternatives considered**: none needed.

## R7. Fonts inside a GPL executable

- **Decision**: Add a GPL-3.0 section 7 **additional permission** in `NOTICE` that allows
  combining Sandi with fonts under the SIL OFL 1.1 or the Bitstream Vera Fonts license and
  conveying the result. `LICENSE` stays the unmodified GPL-3.0 text.
- **Rationale**: The fonts are embedded in the executable (`go:embed`, ours and Fyne's). The
  FSF's GPL FAQ says modules "included in the same executable file … are definitely combined in
  one program", and the FSF's license list does not state that the OFL is GPL-compatible (it
  lists it only as a free font license). The FSF's own font exception covers documents, not
  programs. A section 7 additional permission, in the form the FSF recommends for
  GPL-incompatible libraries, removes the doubt; the copyright holder can grant it now, before
  any outside contribution. It also satisfies the constitution's "assets MAY use another free
  license" rule without depending on whether embedded fonts count as "separate data".
  Sources: gnu.org/licenses/gpl-faq.html (#MereAggregation, #GPLIncompatibleLibs, #FontException),
  gnu.org/licenses/license-list.html (#SILOFL).
- **Alternatives considered**: Relying on "aggregate" (contradicted by the same-executable
  sentence). Loading the fonts from separate files at run time (breaks the one-binary
  distribution, and Fyne's own fonts are embedded regardless). Replacing the fonts with
  GPL-compatible ones (design change, and Fyne's defaults stay).

## R8. Third-party notices in what we ship

- **Decision**: Generate `THIRD_PARTY_NOTICES.txt` at the repository root with a stdlib-only Go
  program `scripts/notices`: for each target it runs `go list -deps -json`, collects every
  non-standard module, and copies its license files from the module directory and from
  every folder between a linked package and the module root (a subfolder can carry another
  license, as `go-text/typesetting/harfbuzz` does), plus the font license files that Fyne
  keeps under `theme/font/` and GLFW's C license. The Go version is not written into the
  file, so the output is the same on any patch release. `make notices` writes it;
  `make notices-check` (and CI) fails if it is out of date. `NOTICE` keeps our own notices
  (IBM Plex, zxcvbn list) and points to the generated file. Release artifacts ship `LICENSE`,
  `NOTICE` and `THIRD_PARTY_NOTICES.txt`.
- **Rationale**: FR-015. BSD and MIT require their notices in binary distributions; today only
  two components are credited, which was already a gap and becomes visible in a license
  review. Generating it keeps it correct when dependencies change.
- **Alternatives considered**: `go-licenses save`/`report` (a third-party tool whose template
  fields for full license text are not documented well enough to rely on; we already run it in
  CI only as a checker). A hand-written list (goes stale).

## R9. The CI license check

- **Decision**: Replace `go-licenses check --disallowed_types=forbidden,restricted` with an
  allow-list: `--allowed_licenses=Apache-2.0,BSD-2-Clause,BSD-3-Clause,ISC,MIT,Zlib,`
  `LGPL-2.1,LGPL-3.0,GPL-3.0,MPL-2.0`, and pin the tool to an exact version instead of
  `@latest` (constitution, Dependencies: pinned).
- **Rationale**: The old check fails on GPL, which is now our own license; an allow-list states
  the constitution's rule directly and rejects GPL-2.0-only. The exact version is chosen when
  the task runs and recorded in `docs/system/build.md`.
- **Alternatives considered**: Dropping the check (loses the guard). A deny-list of
  GPL-2.0-only and proprietary (misses unknown licenses).

## R10. Per-file license headers

- **Decision**: None. `LICENSE`, `NOTICE` and README state GPL-3.0-or-later for the whole
  repository.
- **Rationale**: The GPL does not require per-file notices; one statement at the root is
  unambiguous for "or later". It avoids a line of boilerplate in 150 files, in line with the
  comment rule in `docs/CONVENTIONS.md`.
- **Alternatives considered**: One `// SPDX-License-Identifier: GPL-3.0-or-later` line per file
  (helps files copied out of the repository; can be added later in one mechanical change).

## R11. Copyright holder line

- **Decision**: `Copyright (C) 2026 The Sandi Authors` in `NOTICE` and README.
- **Rationale**: Covers future contributors without editing the line, and keeps personal names
  out of the files (the Go project uses the same form).
- **Alternatives considered**: The owner's personal name (needs an update per contributor).

## R12. History, design system and visuals

- **Decision**:
  - `specs/001-vault-basics/` is rewritten as if the product had always been Sandi: the old name
    becomes Sandi, the signature becomes `SANDI\0\0\0`, file names become `.sandi`, and the
    error code `VAULT_NOT_SANDI`. Diagram sources (`diagrams/src/*.json`,
    `encryption-explained.archify.md`) are edited and the diagrams rendered again with archify;
    `mockups/requirements.html` is edited directly. The link to the published claude.ai Artifact
    is removed: outsiders cannot open it, and it shows the old name.
  - Nothing outside `specs/002-rebrand-sandi/` says the product was renamed (FR-012); the license
    reasoning for outside readers goes in `docs/system/licensing.md`.
  - `design-system/project/`: rename the product to Sandi in titles, tokens, samples and the
    cover, and the CSS class prefix `op-` to `sd-` (the prefix was the old name's initials).
  - Plan visuals: one archify diagram of the vault format with the Sandi signature
    (`diagrams/vault-format.html`), the format "before and after" shown in it. The layer
    architecture and every crypto and file flow are unchanged, so no new architecture or
    sequence diagrams.
- **Rationale**: FR-012, FR-011, constitution X.
- **Alternatives considered**: Keeping 001 as written with a "now called Sandi" note (reveals the
  rename, which the owner does not want public). Keeping `op-` (an outside reader cannot tell where it comes from).
