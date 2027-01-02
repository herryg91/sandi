# Offline macOS acceptance

Apple M3 Pro, macOS 14.7.2, Go 1.27.5. The build used the working tree
based on `5422835`.

| Evidence | SHA-256 |
| --- | --- |
| Rebuilt Sandi executable | `5aaf1f657de6eff47ff6ff484af5c93f378f91a626f40d2c27cc4aec0edc5392` |
| Native Fyne walkthrough executable | `ad79d27ed07635a7b7487c7863c17970968045a314952f7faabfafaf258c7cca` |

The Sandi executable was launched with TCP and UDP denied to the process.
Its eight startup and idle samples contained zero TCP or UDP sockets. The computer
control connection to the window timed out. For the interactive walkthrough,
a temporary Go test overlay drove the current Sandi UI through Fyne's native
macOS driver. The walkthrough executable used the same feature code, on-disk
preferences and storage adapter. Each row launched a new process against one
disposable home. The macOS sandbox denied each process network access. PID-scoped
`nettop` observations covered all nine launches. This exercised native rendering
and actions programmatically.

| Quickstart step | Observation | Samples | TCP | UDP |
| --- | --- | ---: | ---: | ---: |
| 1 | Create preview showed `~/.sandi/Passwords.sandi`. Back left the folder absent. | 14 | 0 | 0 |
| 2 | Password mismatch left the folder absent. Valid Create wrote the vault and an edit made its adjacent backup. | 13 | 0 | 0 |
| 3 | Relaunch offered the new vault. Unlock restored the synthetic item in about 136 ms. | 12 | 0 | 0 |
| 4–5 | Duplicate name was refused. Reset kept the edited name, Cancel kept the confirmed path and Create wrote `~/.sandi/Personal.sandi`. | 13 | 0 | 0 |
| 6 | Choosing Documents and entering `Work.sandi` created `~/Documents/Work.sandi`. | 12 | 0 | 0 |
| 7 | Relaunch offered Work. Open started in Documents. Sandi folder navigated directly and waited for explicit file selection. | 12 | 0 | 0 |
| 8 | Browse opened `~/Passwords.sandi` in place and Unlock restored the item. | 12 | 0 | 0 |
| 8, relaunch and cancel | Relaunch offered the former path. Back from Create returned to it. | 12 | 0 | 0 |
| 8, verify persistence | Relaunch still offered the former path and the vault unlocked. | 12 | 0 | 0 |

Both original SHA-256 checks passed after the final launch. The two new files
occupied their confirmed paths. SC-001 through SC-004 passed with the native
walkthrough and the focused UI suite, which also covered missing home, blocked
paths, unreadable folders, the preexisting-directory case and duplicate names.
