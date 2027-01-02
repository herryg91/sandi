# Feature 005 implementation review

| Principle | Evidence |
| --- | --- |
| I · Offline | The import check passed for all four target entries. TCP and UDP were denied for each native walkthrough process. PID-scoped monitoring observed zero sockets. |
| II · Portable vault | Location is selected per request. The chooser accepts renamed regular files and uses the existing header inspection. Fixture hashes and old/custom path tests passed. |
| III · Untrusted storage | Repository Create dispatches sealed v3 bytes to storage. No master password or key enters the file adapter. Error messages contain no underlying filesystem data. |
| IV · Cryptography | The existing v3 encode and seal calls and their parameters are unchanged. Fixture and known-answer suites passed. |
| V · Durability | The Darwin writer stages and syncs in the held directory, publishes the exact free name exclusively, syncs the parent and verifies the bytes. The deterministic failure and crash tests check winning bytes, cleanup ownership and both sides of publication. An uncertain write leaves the possible vault in place. Copies and subsequent saves keep their existing paths and writers. |
| VI · Secret hygiene | Password fields keep their normal masking and clearing behavior. The temporary request buffers are cleared on return. Lock and screen replacement cancel the Create request. The domain checks cancellation before writing and before installing a session. The UI ignores obsolete results. Create failure and inspection preserve the remembered URI. Paste normalization is attached to the filename entry alone. |
| VII · Tests | Baseline, focused macOS flows, new publication cases, and the eight-step native acceptance passed. The existing upgrade crash test now has deterministic controls alongside its timed interruption trials. See [automated checks](checks.md) and [acceptance](acceptance.md). |
| VIII · Layers | Access still owns the user actions and persistence, the repository chooses the optional writer, and the adapter holds the OS handles. The UI lists directory metadata and hands a single selected URI to Access for inspection. Lint and vet passed. |
| IX · Functions | The publication sequence is in one implementation shared by the adapter method and its fault tests. UI callbacks retain only the transient draft, chooser or request they need. Build-selected entries retain the existing non-Mac picker. |
| X · Visuals | The committed Create and Open visual flows and mockups describe the implemented actions. The native walkthrough verified the resulting visible paths and error messages. |
| XI · Open source | No new module or asset. License and notice checks passed, and validation used synthetic data and redacted paths. |

Windows remains covered by the existing CI configuration and static import check.
Manual Windows verification is deferred. This feature introduces no dedicated
voice or screen reader work.
