# Android quickstart validation

The Android 15 arm64 emulator used a synthetic vault and an isolated test
recipient. The native Settings flow shared a snapshot, then the recipient read
the same 1,120 bytes again after 35 seconds while Sandi was in the background.
Between those reads, the emulator time zone changed and the Sandi process
exited. The provider restarted on the delayed read. The recipient could not
write or read a descendant URI. A callback test separately covers screen lock.

After a reboot from boot count 2 to 3, the prior URI was denied when queried
without a grant. Unit tests separately exercise expiry, missing boot evidence,
reboot cleanup and cache eviction.

A later run used the normal test APK and the system alarm service to shift the
emulator wall clock two hours forward, then to two hours before the original
baseline. A test receiver read immediately and at two delayed checkpoints. All
three reads matched the original name, 1,120-byte size, and SHA-256. Write and
descendant access were denied at each checkpoint. The emulator clock was restored.

With Drive disabled on the disposable emulator, the chooser excluded Drive.
After dismissing the chooser, Save to device still published a byte-identical
backup with Wi-Fi and mobile data off. See [Android local save](storage-probe.md).
The project owner confirmed the physical-phone Drive upload and download
checks for T004 and T043.
