# How vault backup works

[User guide](../features/backup.md) · [Design](../../specs/002-drive-backup/plan.md)

| Step | What Sandi does |
| --- | --- |
| Check | Require an unlocked vault with saved edits. Tie the request to the current vault session. |
| Read | Read the saved file once and compare its fingerprint to the version last opened or saved in that session. |
| Copy | Pass the exact encrypted bytes to the destination. Sandi never decrypts or re-encodes the snapshot. |
| Publish | Desktop flushes staging and moves exclusively to a fresh name. Android writes a pending Downloads item, verifies the bytes and then publishes it. |
| Share | Android gives the selected app a temporary read grant to a separate encrypted snapshot in private cache. |

The active vault and its [.bak previous version](save.md) stay in place.
A matching fingerprint confirms that the copy contains the file the session knows.
An external change or a retained failed save blocks backup. Once published, the
dated copy and the working vault can change independently.

Leaving Settings, locking or changing the vault invalidates pending requests.
If publication has already started, that system call may complete. Sandi discards
late interface results. A cancelled or failed request can leave an identifiable
staging file if the process stops before cleanup. An uncertain publication tells
the user to check the destination.

On Android, a share can outlive the vault session. New reads require an OS grant
and expire within one hour of elapsed device time on the same boot. The cache can
be evicted earlier. Work already done by the receiving app is outside Sandi.
