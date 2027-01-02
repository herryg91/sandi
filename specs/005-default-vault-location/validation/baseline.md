# Feature 005 baseline

| Check | Result |
| --- | --- |
| Revision | `5422835` |
| Environment | Go 1.27.5, darwin/arm64, macOS 14.7.2 |
| `go mod verify` | Passed |
| Focused quickstart suite | Passed in UI, filestore, vault domain, Access, vault repository and UI integration packages |
| Isolation | Prepared one disposable home with Documents and computed SHA-256 for the three frozen fixtures |
| Relaunch harness | `startIn` and `startOn` reuse the same Fyne app preferences and accept an explicit temporary home. The baseline relaunch test passed. |
