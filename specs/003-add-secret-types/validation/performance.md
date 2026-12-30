# Performance

**Date** 2026-12-30 · **Task** T076 · **Build** working tree on `1a15c8b`, Go 1.27.5

T076 stays open: no physical phone was available. An emulator on a fast laptop says nothing about a
mid-range phone.

The mixed vault holds 800 logins, 150 short texts and 50 files of 4 KB (312 KB on disk). The vault near the
limit holds 245 files of 256 KB (64.2 MB). Ten rounds each, every platform in a process of its own.

## Search, 1,000 mixed entries

| Measure | Result |
| --- | --- |
| `BenchmarkSearch1000`, four queries | 1.6 ms |
| Query change to drawn pixels, macOS, 100 searches, two runs, software renderer | median 22 and 23 ms, p95 26 and 39 ms, max 28 and 99.9 ms |

Every search was under 100 ms, one of them only just. With other jobs running the maximum was 262 ms.

## Unlock, save, backup, lock

| Vault | Machine | Unlock median / max | Save median / max | Backup median / max | Peak memory |
| --- | --- | --- | --- | --- | --- |
| Mixed | MacBook, Apple M3 Pro | 36 / 42 ms | 49 / 61 ms | 7 / 9 ms | not measured |
| Mixed | Linux container on it | 91 / 650 ms | 135 / 578 ms | 18 / 47 ms | 158 MB |
| Mixed | Android 15 emulator on it | 221 / 377 ms | 256 / 385 ms | 11 / 79 ms | 196 MB |
| Near the limit | MacBook, Apple M3 Pro | 208 / 602 ms | 401 / 928 ms | 114 / 177 ms | not measured |
| Near the limit | Linux container on it | 1.2 / 2.4 s | 2.8 / 5.2 s | 0.6 / 2.5 s | 719 MB |
| Near the limit | Android 15 emulator on it | 1.3 / 2.4 s | 2.0 / 3.7 s | 0.7 / 6.7 s | 569 MB |

A lock takes less than a millisecond everywhere. The container and the emulator were measured while other
jobs ran, the MacBook on its own.

- Unlock is faster than the 0.5–1 s that the plan aims at on a laptop. That time is the cost of one guess,
  and the key derivation settings did not change in this feature.
- A vault near the limit needs over half a gigabyte for a moment. A phone with little memory may end the app.
  The save is atomic, so the vault survives that, but it was not tried.
- On the emulator the app uses about 80% of one core while nothing happens. The build before this feature
  does the same (7.8 to 8.0 s against 7.7 to 8.7 s in ten seconds), so it is not new. It was not examined.
