# Version 3 foundation validation

2026-12-31 · macOS 14.7.2, Apple M3 Pro · Go 1.27.5

`make test-crypto test-threats test-crash test lint nonet logscan` passed, including both 10-second fuzz runs and the desktop interrupted-save and interrupted-upgrade tests. The version 1 and 2 checksums match the [baseline](baseline.md). Both fixtures open with their original values, and the new writer produces version 3.

| Principle | Review |
| --- | --- |
| III · Untrusted storage | The envelope contains the format version and the existing encryption parameters. Folder and credential records are inside the encrypted payload. The reader checks counts, bounds, IDs, folder references and padding after authentication. |
| IV · Cryptography | Version 3 keeps the existing KDF, cipher, authentication and fresh salt and nonce per write. The legacy formats have production readers and test-only payload writers. |
| VII · Tests | The new version tests rejected the old implementation before the format changed. Tests cover all three readers, fixtures, credential-specific sealing, field limits, damage, crash recovery and the existing single-credential app flows. |
