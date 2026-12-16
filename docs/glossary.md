# Glossary

| Term | Meaning |
|---|---|
| AAD (associated data) | Data an AEAD cipher authenticates without encrypting. The vault file's 80-byte header is the AAD of its ciphertext, so changing the header breaks the tag |
| AEAD | Authenticated encryption with associated data: encryption plus a tag that proves nothing was changed. Sandi uses XChaCha20-Poly1305 |
| Argon2id | The key derivation function that turns the master password into the file key. It needs 64 MiB of memory and three passes per guess, so guessing is slow |
| `.bak` | `<name>.sandi.bak`: the previous version of the vault, kept by every save |
| Business case | What a usecase package is named after: a job the user gets done (`access`, `safekeeping`, `setting`). Never a domain's name |
| Conflict | The state of a vault whose file changed on another device after it was opened. A save waits until the user picks Reload theirs, Keep mine or Save mine as a copy |
| Domain | One business thing with its rules (`vault`, `preference`), behind an `I<Name>` interface |
| Entry | One saved login: title, URL, username, password and notes |
| Fingerprint | The SHA-256 of the vault file as last opened or saved. A different fingerprint at save time means the file changed elsewhere |
| Header | The first 80 bytes of the vault file, in plain text: signature, version, key derivation settings, salt, cipher id and nonce |
| KDF | Key derivation function; see Argon2id |
| Last vault | The vault this device opened last. Its location is the only thing Sandi keeps in the device preferences |
| Lock | Dropping every entry and key from memory and clearing the clipboard; the file on disk is not touched |
| Locked memory | Memory pages the system may not swap to disk (`mlock`, `VirtualLock`). The session key and opened secrets live there |
| Master password | The one password the user remembers. It is never stored; there is no recovery |
| Mock-ups | `specs/001-vault-basics/mockups/requirements.html`: every screen as designed. The UI follows it screen by screen |
| Monogram | The tile with an entry's first letter that stands in for a site icon |
| Nonce | A number used once per encryption. The file's nonce is new on every save |
| Owner | What a sealed secret is bound to: the entry's ID and the field name, or `master`. A sealed value opens only for its owner |
| Payload | The vault's contents before encryption: settings, then entries, padded to a multiple of 1,024 bytes |
| Pending change | During a conflict, the change that waits unsaved, named in the conflict dialog: "Your change: added GitHub" |
| Process hardening | Settings applied at start so that other programs cannot read Sandi's memory or a core file: not dumpable, no core dumps, and on Windows a restrictive process DACL |
| Repository | The storage of one domain's data. In Sandi it is the encrypted vault file, or the device preferences; there is no database |
| Rollback | Putting back an older genuine copy of a vault file. Sandi cannot tell it from the current one (a known limit) |
| Salt | Random bytes mixed into the key derivation so the same password gives a different key per file. New on every save |
| Sealed secret | A password or note kept encrypted in memory under the session key while the vault is unlocked |
| Signature | The first 8 bytes of every vault file, `SANDI\0\0\0`. A file that does not start with them is not opened |
| Session key | A random key made at unlock and destroyed at lock. It seals secrets in memory; it is never written anywhere |
| Toast | The note at the bottom of the window after a copy: what was copied and a ring that counts down to the clipboard clear |
| Vault | One `.sandi` file holding every entry and the vault's settings, encrypted with a key from the master password |
