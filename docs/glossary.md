# Glossary

| Term | Meaning |
|---|---|
| AAD (associated data) | Data an AEAD cipher authenticates without encrypting. The vault file's 80-byte header is the AAD of its ciphertext, so changing the header breaks the tag |
| Adaptive icon | Android's app icon format since Android 8: a background and a foreground layer that the launcher cuts to its own shape |
| Additional permission | An extra permission the copyright holders add to the GPL (section 7). Sandi's allows combining it with fonts under the SIL OFL 1.1 or the Bitstream Vera license |
| AEAD | Authenticated encryption with associated data: encryption plus a tag that proves nothing was changed. Sandi uses XChaCha20-Poly1305 |
| Argon2id | The key derivation function that turns the master password into the file key. It needs 64 MiB of memory and three passes per guess, so guessing is slow |
| `.bak` | `<name>.sandi.bak`: the previous version of the vault, kept by every save |
| Business case | What a usecase package is named after: a job the user gets done (`access`, `safekeeping`, `setting`). Never a domain's name |
| Backup | A dated, independent copy of the saved encrypted vault |
| Working copy | A file copied from an archive for use with Open vault |
| Conflict | The state of a vault whose file changed on another device after it was opened. A save waits until the user picks Reload theirs, Keep mine or Save mine as a copy |
| Default folder | `~/.sandi`, the hidden folder that Sandi suggests for a new vault on a Mac and makes when the vault is created |
| Document provider | An Android app that offers files to other apps through the Storage Access Framework: the device's own storage, Dropbox, Google Drive. Sandi supports local vaults and writable Google Drive folders with safe save operations |
| Domain | One business thing with its rules (`vault`, `preference`), behind an `I<Name>` interface |
| Item | One app, site or thing saved in the vault: a title, an optional URL, folder and notes, and 1–20 credentials |
| Credential | A login, secret text or secret file in an item, with its own name. Its type is fixed once saved |
| Format version | The number in the header that says which payload layout to read: 1 for logins, 2 for typed records, and 3 for items, credentials and folders |
| Fingerprint | The SHA-256 of the vault file as last opened or saved. A different fingerprint at save time means the file changed elsewhere |
| Folder | An optional group of items in one vault, with one level. Not a security boundary: one master password opens all |
| First save | How a Mac writes a new vault: to a temporary file, then to its name with a move that cannot replace a file ([save](howitwork/save.md#the-first-save-of-a-new-vault-on-a-mac)) |
| Folder grant | The read and write access to one folder that Android keeps for Sandi across restarts, after the user picks the folder and allows access |
| Header | The first 80 bytes of the vault file, in plain text: signature, version, key derivation settings, salt, cipher id and nonce |
| Journal (save) | How Android saves: write `.tmp`, delete `.bak`, rename the vault to `.bak`, rename `.tmp` to the vault. Opening finishes a save that stopped after the third step |
| Kept copy | `<name>.pre-v3-<date>-<time>.bak`: an exact copy of the version 1 or 2 file kept before its replacement |
| KDF | Key derivation function; see Argon2id |
| Last vault | The vault this device opened last. Its location is the only thing Sandi keeps in the device preferences |
| Lock | Dropping every item and key from memory and clearing the clipboard; the file on disk is not touched |
| Locked memory | Memory pages the system may not swap to disk (`mlock`, `VirtualLock`). The session key and opened secrets live there |
| Master password | The one password the user remembers. It is never stored; there is no recovery |
| Mock-ups | `specs/001-vault-basics/mockups/requirements.html`: every screen as designed. The UI follows it screen by screen |
| Nonce | A number used once per encryption. The file's nonce is new on every save |
| Owner | What a sealed secret is bound to: the item ID for notes, the credential ID for its secret fields, or `master` for the master password. A sealed value opens only for its owner |
| Payload | The vault's contents before encryption: settings and vault records, padded to a multiple of 1,024 bytes |
| Pending change | During a conflict, the change that waits unsaved, named in the conflict dialog: "Your change: added GitHub" |
| Process hardening | Settings applied at start so that other programs cannot read Sandi's memory or a core file: not dumpable, no core dumps, and on Windows a restrictive process DACL |
| Play Protect | Android's built-in app check. At install it warns about an app whose target SDK is more than two versions below the newest Android |
| Readable path | Where a vault is, as a file manager shows it: "Internal storage › Documents › Passwords.sandi" |
| Repository | The storage of one domain's data. In Sandi it is the encrypted vault file, or the device preferences; there is no database |
| Relink (APK) | `scripts/apk-relink.sh`: keeps only the code of the APK the fyne tool builds, and links the manifest, the app icon and the target SDK with `aapt2` |
| Rollback | Putting back an older genuine copy of a vault file. Sandi cannot tell it from the current one (a known limit) |
| SAF (Storage Access Framework) | Android's way for apps to reach files outside their own storage, through document providers and the system pickers |
| Salt | Random bytes mixed into the key derivation so the same password gives a different key per file. New on every save |
| Screen reader bridge | The part of Sandi that tells VoiceOver, Orca, TalkBack or Narrator what is on screen |
| Sealed secret | A password, note, text, file or file name kept encrypted in memory under the session key while the vault is unlocked |
| Secure window | An Android window with `FLAG_SECURE`: screenshots and screen recordings are black, and the recent-apps preview is blank |
| Session key | A random key made at unlock and destroyed at lock. It seals secrets in memory; it is never written anywhere |
| Signature | The first 8 bytes of every vault file, `SANDI\0\0\0`. A file that does not start with them is not opened |
| Staged file | A file that was uploaded in a form and is sealed in memory, but not saved with an item yet |
| Target SDK | The Android version an app says it was built and tested for. Android applies the newer rules (exact alarms, edge-to-edge windows) only to apps that target them. Sandi targets SDK 35 |
| Third-party notices | `THIRD_PARTY_NOTICES.txt`: the license texts of every module linked into the app, including those in the folders of linked packages, generated by `make notices` |
| Toast | The note after a copy, just above the buttons at the bottom of the window: what was copied and a ring that counts down to the clipboard clear |
| Type tile | The small icon in front of an item that shows its type: a key, lines of text or a file |
| Upgrade | Writing version 3 on the first save of an older vault, with the user’s approval |
| Vault | One `.sandi` file holding every item and the vault's settings, encrypted with a key from the master password |
