# Open a separate working copy

The macOS headless test creates a vault, saves it with a custom timeout, opens
a separate copy through the existing access flow and confirms a wrong password
does not update the last vault. A damaged duplicate returns the same generic unlock error. Unlocking with the backup-time password restores
the earlier entry and the saved timeout. After editing and restarting, the
working copy is remembered. The archive and more recent original stay intact.
Moving the original out of its folder still allows the working copy to open
with both entries.

The Android 15 emulator used Wi-Fi and mobile data off for the independence
checks. The native Open vault picker selected a working copy made from the
Downloads archive. Saving a synthetic edit changed only the working file's
SHA-256. After removing the original from its normal path and restarting,
Sandi remembered the working copy and displayed its new entry. A second run
placed the newer version at the original path and used a fresh working copy
from the archive. The earlier entries opened offline. The original and archive
digests stayed unchanged during that run. Screens were inspected on a temporary
screenshot-enabled APK with synthetic fixtures.

The six-direction device matrix is tracked separately in T052.
