# Feature 005 automated verification

Run on Apple M3 Pro, macOS 14.7.2, with Go 1.27.5.

| Command | Outcome |
| --- | --- |
| `go mod verify` | All modules verified |
| `make test` | Full short suite passed |
| `make test-crypto` | Known-answer, header, codec and format fixture cases passed. Both existing fuzz targets completed their 10-second runs. |
| `make test-threats` | Passed |
| `make test-crash` | Passed in the repository and filestore packages. The new process exits before or after publication and checks the encrypted fixture bytes and unrelated sibling. |
| `GORACE=atexit_sleep_ms=0 go test -race -count=1 -short ./...` | Passed |
| `GORACE=atexit_sleep_ms=0 GOMAXPROCS=3 go test -race ./...` | Passed, including the upgraded crash test and full integration suite |
| `go test -race -short ./internal/domain/vault ./internal/usecase/access ./internal/ui ./tests` | Passed on the final cancellation change, including the UI integration package. |
| `make lint` | Zero lint issues, vet passed. Used golangci-lint built with Go 1.27.5. |
| `make nonet logscan` | No new networking import edges across darwin/arm64, windows/amd64, linux/amd64 and android/arm64. Native log scan passed. |
| `make licenses-check notices-check` | Passed. The Homebrew Go distribution keeps its license one directory above GOROOT, so the notice check used a temporary toolchain view with that license. All 28 module notices matched. |
| `go run golang.org/x/vuln/cmd/govulncheck@latest ./...` | No reachable vulnerabilities reported. One advisory affected a required module without an affected import or call in Sandi. |
| `make bench` | Passed. Per-query search limit checked inside the benchmark. Four queries averaged 2.39 ms together. Unlock averaged 92 ms on the login fixture and 117 ms on the 1,000-item fixture. |
| Frozen v1, v2 and v3 fixture checksums | All matched the pre-implementation hashes. |
| Focused offline UI integration | 14 top-level cases passed with process networking denied, including the macOS Create, Change and Open journeys. |
| Native offline walkthrough | All eight steps passed over nine app processes. See [acceptance](acceptance.md) for monitoring and the observed 136 ms Unlock-to-list time. |

The first full race run exposed a timing assumption in the existing upgrade
crash test. All 60 children were killed before completing an upgrade on the
instrumented build. The test now exercises a completed upgrade and a fixed
pre-publication interruption alongside 58 timed trials. The test continues to
verify the exact retained old file and the full contents of each reopened vault.

No dependency, vault format or fixture changes. Windows manual checks are
deferred. The existing Android performance budget was retained in the plan.
No new Android timing run was needed for the Mac behavior.
