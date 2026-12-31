# Performance

2026-12-31 · MacBook, Apple M3 Pro, Go 1.27.5 · T080

T080 stays open: no phone was available. The versions ran in turn, each in a process of its own, with ten rounds per run and an idle emulator beside them.

## Search (SC-006)

1,000 items with 3,000 credentials.

| Measure | Result |
| --- | --- |
| Four queries, without the screen | 1.5 ms |
| Query to drawn pixels, 100 searches, software renderer | median 24 ms, p95 46 ms, max 89 ms |

## Unlock, save and peak memory

Times are median / longest in ms. The macOS rows give both runs.

| Vault | Machine | Version | Unlock | Save | Peak memory |
| --- | --- | --- | --- | --- | --- |
| 1,000 mixed items | macOS | 0.3.0 | 36 / 40, 39 / 44 | 50 / 70, 80 / 98 | 274, 274 MB |
| | macOS | this one | 38 / 45, 39 / 45 | 50 / 59, 78 / 103 | 213, 220 MB |
| | Linux container | 0.3.0 | 39 / 63 | 53 / 71 | 206 MB |
| | Linux container | this one | 41 / 50 | 60 / 73 | 168 MB |
| 245 files, 64.2 MB | macOS | 0.3.0 | 197 / 212, 195 / 294 | 408 / 457, 373 / 489 | 687, 723 MB |
| | macOS | this one | 197 / 280, 204 / 351 | 486 / 712, 376 / 582 | 658, 688 MB |
| | Linux container | 0.3.0 | 386 / 1,028 | 777 / 1,622 | 797 MB |
| | Linux container | this one | 336 / 1,926 | 515 / 1,018 | 797 MB |

Median unlock times and peak memory are about the same as in 0.3.0. The longest times vary too much between runs to compare. 1,000 items with 3,000 credentials
unlock in 44 ms on macOS (one run).
