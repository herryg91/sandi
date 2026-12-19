# Licensing

Sandi is licensed under the **GNU General Public License, version 3 or (at your option) any later
version** (GPL-3.0-or-later). Rules: constitution Principle XI.

## Why the GPL

- **Every shared copy stays auditable.** Anyone who distributes Sandi, or a modified Sandi, must
  publish its full source under the same license. For a password manager that is the point: a
  closed fork could hide what it does with your passwords; under the GPL it cannot legally be
  distributed that way.
- **Patent grant.** Contributors grant a patent license for their contributions (GPL-3.0
  section 11), as permissive licenses such as Apache-2.0 do and MIT does not.
- **"Or later"** lets the project move to a future GPL version without asking every contributor.
- **What it costs, on purpose**: the code cannot be reused in closed-source products, and Sandi
  is not distributed through the Apple App Store, whose terms conflict with the GPL. Builds ship
  as direct downloads, and on Android through channels that allow the GPL (Google Play, F-Droid).
- AGPL would add nothing: Sandi has no network service.

## The license files

| File | Holds | Kept current by |
|---|---|---|
| `LICENSE` | The full, unmodified text of GPL-3.0, as published at gnu.org | never edited |
| `NOTICE` | Copyright line ("The Sandi Authors"), the GPL-3.0-or-later statement, the font permission below, and the notices of material in this repository (IBM Plex fonts, the zxcvbn password list) | by hand |
| `THIRD_PARTY_NOTICES.txt` | The license files of the Go toolchain and of every module linked into any release build, including those in the folders of linked packages, plus the licenses of the fonts Fyne embeds and of GLFW's C code | `make notices` |

Release artifacts ship all three next to the binaries and the APK, with a pointer to the source at
the release tag.

## Fonts inside the program

The app embeds fonts in its executable: IBM Plex (ours), and Noto Sans, Inter Symbols and DejaVu
Sans Mono (Fyne's). They are under the SIL Open Font License 1.1 or the Bitstream Vera Fonts
license. Because they are inside the same executable, `NOTICE` carries an **additional permission
under GPL-3.0 section 7**: anyone may combine Sandi with font software under those two licenses and
convey the result. This removes any doubt about combining them with GPL code.

## Third-party notices

`scripts/notices` (standard library only) runs `go list -deps` for `darwin/arm64`, `darwin/amd64`,
`linux/amd64`, `linux/arm64`, `windows/amd64` and `android/arm64`, collects every module outside
the standard library, and copies each module's `LICENSE*`, `LICENCE*`, `COPYING*` and `NOTICE*`
files into `THIRD_PARTY_NOTICES.txt`, sorted by module path. A module can carry code under another
license in a subfolder, so for every linked package it also looks in each folder from the package up
to the module root: this is how `go-text/typesetting/harfbuzz/LICENSE` and the two licenses of
`fyne-io/image/ico` are included. Folders that are not Go packages but ship in the binary are listed
by hand: Fyne's `theme/font/` and GLFW's `glfw/` (C code). It also copies the Go toolchain's license.

The output does not depend on who runs it: the Go version is not written into the file, so a newer
local Go patch release produces the same file as CI.

| Command | What it does |
|---|---|
| `make notices` | writes the file again; run it after changing a dependency, and commit the result |
| `make notices-check` | fails if the file on disk is not what `make notices` would write (CI runs it) |

## Dependency licenses

Every dependency must be compatible with GPL-3.0-or-later. CI runs `make licenses-check`
with `go-licenses` v2.0.1 and this allowlist.

`Apache-2.0, BSD-2-Clause, BSD-3-Clause, ISC, MIT, Zlib, LGPL-2.1, LGPL-3.0, GPL-3.0, MPL-2.0`

Anything else, including GPL-2.0-only, AGPL and proprietary licenses, fails the check (threat T62).
A new dependency is justified in its plan, with its license (CONTRIBUTING.md).

`go-text/render` v0.2.1 and `go-text/typesetting` v0.3.5 offer BSD-3-Clause or
Unlicense. Sandi selects BSD-3-Clause. The check matches the reviewed root
license file, module and version. It also checks licenses in subdirectories.

The modules linked today, by license:

| License | Modules |
|---|---|
| BSD-3-Clause | `fyne.io/fyne/v2`, `FyshOS/fancyfs`, `fsnotify`, `fyne-io/image` (and its ICO writer), `fyne-io/oksvg`, `go-gl/glfw` (Go part), `go-text/render`, `go-text/typesetting`, `srwiley/oksvg`, `srwiley/rasterx`, `golang.org/x/{crypto,image,net,sys,text}`, the Go standard library |
| BSD-2-Clause | `godbus/dbus/v5` |
| MIT | `go-text/typesetting/harfbuzz`, `BurntSushi/toml`, `anthonynsimon/bild`, `clipperhouse/uax29`, `go-gl/gl`, `jeandeaual/go-locale`, `jsummers/gobmp`, `mattn/go-runewidth`, `nicksnyder/go-i18n`, `yuin/goldmark` |
| ISC | `nfnt/resize` |
| Apache-2.0 | `fyne.io/systray`, `rymdport/portal`, `fyne-io/image/ico` (ICO reader) |
| zlib | GLFW's C code |

## Contributions

Contributions are accepted under GPL-3.0-or-later, with a Developer Certificate of Origin
sign-off on each commit ([CONTRIBUTING.md](../../CONTRIBUTING.md)).
