# OnePass

An offline password manager. You remember one master password; OnePass keeps every other
password in **one encrypted file** that you can store anywhere, including a synced Google Drive,
Dropbox or OneDrive folder. There is no account, no server and no database, and the app never
opens a network connection.

Desktop (macOS, Windows, Linux) works today. Android is in progress.

## What it does

- Create a vault file in any folder, locked with a master password. There is no recovery if you forget it.
- Open a vault from any folder, and unlock it.
- Add, view, edit and delete logins: title, URL, username, password, notes.
- Search as you type; copy a username or password, and the clipboard clears itself after 10–30 seconds.
- Generate strong random passwords.
- Lock with one button, and automatically when idle, asleep or when the screen locks.
- If the file changed on another device, choose: reload theirs, keep mine, or save mine as a copy.

## Build and run

You need Go 1.26.5 and a C toolchain (Fyne uses CGO); on Linux also `libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev`.

```sh
make build   # a desktop binary, ./onepass
make run     # build and run with a throwaway home folder
make test    # the tests, slow ones skipped
```

Every target and check: [docs/system/build.md](docs/system/build.md).

## Security in short

- The file is encrypted with XChaCha20-Poly1305 under a key from Argon2id (64 MiB, 3 passes).
  The salt and nonce are new on every save.
- While unlocked, passwords and notes stay encrypted in memory, under a key that is destroyed on lock.
- What OnePass does and does not protect against: [docs/threat-model.md](docs/threat-model.md).

## Documentation

- [docs/](docs/README.md): how OnePass works, as it is built.
- [specs/](specs/): the design and the reasons behind it.

## License

Apache License 2.0; see [LICENSE](LICENSE). Bundled fonts and word lists: [NOTICE](NOTICE).
