# Android local save

Android 15 arm64 emulator with a disposable profile and the repository's
encrypted fixture. The ordinary SAF rename implementation chooses a filename
before renaming. Vault Backup uses a pending MediaStore Downloads item instead.
See [R4](../research.md#r4-android-local-storage).

- Two saves with identical proposed names returned distinct files in Downloads → Sandi.
- Two further saves after disabling Wi-Fi and mobile data returned distinct files.
- All four files had the same SHA-256 as the encrypted test fixture.
- The adapter publishes only after writing, flushing, and verifying its pending
  item. It leaves the working SAF folder and grants in place.

Deterministic tests inject a short write, interrupted flush, full-storage
error, changed staged data, cancellation and uncertain publication. Each
test checks that writes, publication and removal refer only to the pending
row created by that request. The fake provider also returns a renamed file on
a name collision and an unverifiable name on a separate attempt.

A separate probe used the production adapter and Android 15 MediaStore Downloads
on the primary emulated volume. After Sandi staged the encrypted fixture, an
independent ADB shell writer created the planned final name with a different
encrypted vault. MediaStore published Sandi's backup with a `(1)` suffix. Both
files matched their own SHA-256 digests. Cancellation after staging returned
`context canceled` and left no file under the cancelled name.

With 16,376 KiB free, an attempt to save a 41,290,848-byte encrypted vault
returned `BACKUP_SAVE_FAILED` and no destination. After freeing space, the same
name saved without a suffix and its SHA-256 matched the input. No pending file
was visible in the folder after the failures. The Android URI grant dump was
unchanged across the trial. The probe and space-filler files were temporary.

The native Settings flow was also exercised in a temporary screenshot-enabled
test APK. It opened a local fixture, displayed the Save to device confirmation
and wrote a dated file. The source and output digests matched. The normal APK
continues to use the secure window flags.
