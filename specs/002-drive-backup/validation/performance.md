# Backup performance

The Apple M3 Pro macOS run used synthetic vaults and five measured operations
per size. It measured repository snapshot read, fingerprint verification and
local publication. It excluded vault creation and backup removal.

| Fixture | File bytes | Time per backup | Go heap allocated per backup | Peak process RSS |
| --- | ---: | ---: | ---: | ---: |
| 2 entries | 1,120 | 8.0 ms | 4,545 bytes | 136 MiB |
| 250 entries | 59,488 | 6.8 ms | 140,385 bytes | 137 MiB |
| 10,000 entries | 2,289,760 | 10.6 ms | 4,900,865 bytes | 151 MiB |
| 6,500 entries with 10,000-byte notes | 65,493,088 | 97.7 ms | 163,736,926 bytes | 260 MiB |

Run `go test -run '^$' -bench '^BenchmarkBackup$' -benchtime=5x ./internal/domain/vault/repository/vault_repository`
to reproduce these measurements. The allocation column records allocations over
one operation. Peak RSS comes from separate benchmark processes and includes
vault creation and fixture preparation.

`make bench` measured approximately 135 ms per unlock and 0.11 ms per
1,000-entry search on the same laptop. The blocked-read test confirmed that
locking completes while the repository read stays blocked and the cancelled
operation leaves no output.

The Android 15 arm64 emulator ran the same repository and search benchmarks
as standalone Linux arm64 Go test executables, with five measured operations
each. Unlock took 71.9 ms and 1,000-entry search took 0.111 ms. These measure
the repository and search code on the host-backed emulator. The project owner accepted
T053 with this evidence. Mid-range physical phone timing was not measured.
