# Desktop publication

| Runtime | Evidence |
| --- | --- |
| macOS arm64 | Exclusive publication preserves an existing file against a competing creator. A cancelled retry leaves only the competing file. Crash probe covers termination during staging and after publication. |
| Linux arm64 | On Debian 13 the full filestore and staging/after-publish crash suites passed on the container overlay. The backup-specific suite also passed on a Docker Desktop host bind mount. The general read-only directory test failed on that mount because its mode changes did not prevent a write. |
| Windows amd64 | The current GUI and filestore test binaries cross-compile. Runtime filesystem, picker and Drive tests are pending. |

The Desktop Settings tests save through the Fyne folder picker, display the path
and upload guidance and compare the backup against the source. They also cover
repeated taps, dismissing the picker and retrying after the selected folder
disappears. File store tests cover a symlink collision, read-only and missing
directories, bounded collision retries, unsupported volumes and uncertain
publication. External browser and synced folder trials remain open.
