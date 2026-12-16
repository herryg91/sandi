# Contract: License files

What each license file holds after the change (FR-014 to FR-016, research R6 to R11).

| File | Holds | Kept current by |
|---|---|---|
| `LICENSE` | The full, unmodified text of the GNU General Public License version 3, as published at gnu.org/licenses/gpl-3.0.txt | never edited |
| `NOTICE` | See below | hand |
| `THIRD_PARTY_NOTICES.txt` | For every module linked into any target build: module path, version, and the full text of each of its license files; plus Fyne's embedded font licenses | `make notices` (generated), `make notices-check` in CI |
| `README.md` | A "License" section: GPL-3.0-or-later, link to `LICENSE`, `NOTICE`, `THIRD_PARTY_NOTICES.txt` | hand |

## `NOTICE`, in this order

1. `Sandi` and `Copyright (C) 2026 The Sandi Authors`.
2. The license statement: Sandi is free software under the GNU GPL as published by the Free
   Software Foundation, version 3 or (at your option) any later version; it comes with no
   warranty; see `LICENSE`.
3. **Additional permission under GNU GPL version 3 section 7**, in the FSF's form: if you modify
   this Program, or any covered work, by combining it with font software licensed under the SIL
   Open Font License 1.1 or the Bitstream Vera Fonts license (or a modified version of that font
   software), the licensors of this Program grant you additional permission to convey the
   resulting work.
4. Third-party material in this repository, as today: IBM Plex fonts (OFL 1.1, full text in
   `internal/ui/fonts/OFL.txt`) and the zxcvbn password list (MIT, full notice).
5. A pointer: notices of the Go modules and the fonts they embed are in
   `THIRD_PARTY_NOTICES.txt`.

## Release artifacts

Each release attaches `LICENSE`, `NOTICE` and `THIRD_PARTY_NOTICES.txt` next to the binaries and
APK, and points to the source at the release tag (GPL-3.0 section 6).
