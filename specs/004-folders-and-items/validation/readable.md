# One readable secret

2026-12-31 · T056

T056 stays open for the phone. Step 5 passes on the desktop in Fyne's test window: `TestReadable_*` takes every pair of types, in both
directions, on pages, in Add item and with the generator. On the emulator, Reveal showed one credential. A second one was not revealed there.

| Principle VI | Finding |
| --- | --- |
| Reveal | The app keeps one reference to what is readable and wipes the old one before it shows the next |
| Memory | `TestSideLeak_ProcessMemory` passes in a Linux container. Titles and the names of folders, credentials and files stay in freed memory, as the [threat model](../../../docs/threat-model.md) says |
| Merge, order | Only notes are opened, and wiped after use |
