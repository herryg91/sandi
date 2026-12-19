# Android Sharesheet

An isolated Android 15 emulator installed a temporary APK with the production
backup adapters and an entry point restricted to the committed test fixture.
The checkout's production entry point contains no probe.

- Sharesheet displayed Drive and the test receiver. No Drive account was used.
- Selecting the test receiver returned the dated display name, size and exact
  fixture digest. A second read 35 seconds later returned the same bytes.
- Attempts to open with write access, read a descendant URI or read from another
  UID without a grant were denied.

A separate Settings run on the emulator opened the Sharesheet from the unlocked fixture and delivered the same verified bytes. Returning to Sandi showed the prompt to check the receiving app.

The [Android quickstart](android.md) records a successful test APK run with
clock changes in both directions and a separate reboot trial. The project owner
confirmed the physical-phone Drive round trip for T004.
