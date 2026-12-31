# Android list probe

2026-12-31 · Android 15 API 35 emulator · Apple M3 Pro host · Fyne 2.8.4

A disposable app outside the repository ran 180 scroll offsets for each of two 1,000-row lists. The probe measured time from scheduling a scroll to completing its UI callback. Mixed rows alternated between 48 and 72 units. The emulator used software graphics.

| Rows | Callback p95 | Maximum |
| --- | ---: | ---: |
| Fixed height | 70.7 ms | 400.7 ms |
| Mixed heights | 26.2 ms | 88.2 ms |

Both runs missed a 60 Hz frame interval. The fixed-height run went first and includes warmup, so this probe does not establish a relative performance ranking. Use one row height for the initial app. Physical phone validation remains open.
