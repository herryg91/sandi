# Unlock

**Packages**: `internal/usecase/access`, `internal/domain/vault`, `vault_repository` · **Why**: [research R4–R6](../../specs/001-vault-basics/research.md)

## Steps

1. **Start**: OnePass reads the last vault's location from the device preferences. If the file
   is there, it reads only the header (`Inspect`, no key work) and shows the unlock screen with
   the file's name. If the file is gone, Welcome says "Vault file not found".
2. **Open vault**: a file from the system picker is also only inspected first. A file that is
   not a vault is refused before any password is asked for.
3. **Unlock**: the master password is taken from the field as bytes, and the field is cleared.
   Then, off the main thread:
   - the file is read and decrypted into locked memory ([encryption](encryption.md));
   - a new session key is made, and the payload is decoded with every password and note sealed
     at once ([sealing](sealing.md));
   - the master password is sealed too, because every save needs it again for a fresh salt
     (research R5);
   - a SHA-256 fingerprint of the file is kept, to spot a change made on another device
     ([save](save.md)).
4. The vault becomes the device's last vault, and the entry list is shown.

## What the user sees

- The window title is "OnePass — *file name*". Before unlock the screen shows only the file name
  and its folder.
- One message for every failure that could help an attacker: "Wrong master password or damaged
  vault file".
- The unlock screen always says once: "Forgot it? There is no recovery."
