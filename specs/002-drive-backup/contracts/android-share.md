# Android encrypted file sharing contract

[Sequence](../diagrams/seq-share.html) · [Research](../research.md) · [Device tests](../quickstart.md)

## Request and recipient

1. Create one private cache directory per share with at least 128 random bits
   from the OS. Stage only validated ciphertext, close the file, then mark it
   ready atomically. Keep the dated display name separate from the opaque token.
2. Use the foreground activity scoped to the current JNI call. Dispatch
   `Intent.createChooser` for `ACTION_SEND` with `application/octet-stream`.
   Set both `EXTRA_STREAM` and a single ClipData item to the same content URI.
   Set only `FLAG_GRANT_READ_URI_PERMISSION` for access. No package pinning,
   write, prefix or persistable grant. No absolute path, password or vault name.
3. A launch result can say only that the chooser opened. If launch fails, clean
   the pending cache entry and offer Save to device. After launch the chooser
   may be dismissed without selecting any app. Do not assume an app name or
   completion. The mockup's Drive screens depict an example external receiver.

## Provider

| Property | Required behavior |
| --- | --- |
| Authority | `io.github.herryg91.sandi.backups`, declared once, exported false, grantUriPermissions true. |
| URI | `content://io.github.herryg91.sandi.backups/<token>` with exactly one fixed-length lowercase hex token. Reject unexpected encoding, extra segments, query or fragment. |
| File resolution | Resolve only the token's fixed payload under a dedicated private cache root. Refuse traversal, symlinks, non-files, incomplete and expired objects. No caller-supplied filenames. |
| Metadata | For a valid grant, query returns one row with requested display name and size fields only. Use a generic binary type. No data paths, directory enumeration or sensitive information through type queries. |
| Access | Android enforces exact URI grants. Open only in read mode, using a read-only descriptor. Deny all mutations and reject unknown tokens without exposing internal paths. |

Keep policy, snapshot creation and chooser orchestration in Go. The Android class
is limited to translating the provider contract and enforcing access on every
open, including after process recreation. No extra application permissions.

## Lifetime and limits

- Before commit, cancellation or lock removes owned staging data. After chooser
  launch, keep the snapshot independent from the vault session. Never retain keys
  or a reference to a live activity. A delayed reader can access only that snapshot.
- The OS may expire a grant earlier. For each ready snapshot, store the creation
  reading from [SystemClock.elapsedRealtime()](https://developer.android.com/reference/android/os/SystemClock#elapsedRealtime%28%29)
  and the current [BOOT_COUNT](https://developer.android.com/reference/android/provider/Settings.Global#BOOT_COUNT)
  as private expiry metadata. Include sleep. Wall-clock and time-zone changes
  never affect eligibility. Use wall time only for the suggested filename.
- Allow queries and new opens only with a valid OS grant, the same boot count,
  and elapsed age in the range `0 <= age < 3,600,000 ms`. Reject invalid, missing
  or decreasing readings and changed boot count. Reuse the original readings
  across process recreation. Never renew on access. If a trustworthy boot count
  is unavailable at creation, skip Share and offer Save to device.
- Sweep expired and incomplete cache entries on startup, foreground and next share
  without disturbing active staging. Revoke expired grants and remove only owned
  entries. Physical cleanup can occur later if Sandi is suspended.
- A descriptor already opened or bytes already copied cannot be recalled. Eviction
  can cause an earlier failure. Never regenerate from a newer working vault for
  the same token. Repeated shares must have distinct URIs.
- Verify both APK variants include the provider class and the intended manifest
  declaration, no extra permissions, and the original Fyne activity. Inspect the
  platform glue separately from the Go import check.
