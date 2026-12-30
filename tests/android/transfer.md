# Secret files on an Android device

Use a disposable emulator or test phone, a synthetic vault and generated files. Build and install
with `make apk`. Replace `ADB` with `adb -s <device>`.

## Prepare

```sh
head -c 262144 /dev/urandom > big.bin; head -c 262145 /dev/urandom > over.bin; printf 'fake\0key' > small
ADB shell mkdir -p /sdcard/Documents/Src /sdcard/Documents/Out
for f in big.bin over.bin small; do ADB push $f /sdcard/Documents/Src/; done
```

`ADB shell dumpsys activity activities | grep Hist` shows the open activities, and
`ADB shell dumpsys activity permissions | grep externalst` the folder access.

## Steps

| # | Do | Expect |
| --- | --- | --- |
| 1 | Add a Secret File and pick `over.bin` | Refused with the size limit, Save disabled, no `TransferPicker` left |
| 2 | Pick `big.bin`, Save, Download into `Out` | While the name dialog is open: access to `Out` owned by `TransferPicker`, `persisted=0x0`. Afterwards it is gone and the vault folder's access is still there |
| 3 | `ADB pull` the copy and `cmp` it | Identical |
| 4 | Download again as `BIG.bin` | Refused, the first copy unchanged |
| 5 | Pick a file through the picker's Downloads shortcut | Refused; the same file through internal storage is accepted |
| 6 | Open the folder picker, press Home, wait over 30 seconds, return and choose a folder | Unlock screen, no file, no access left |
| 7 | At the name dialog press Home, wait over 30 seconds, return | Unlock screen, no file, no access left |
| 8 | Open the folder picker, press Home, `ADB shell am kill io.github.herryg91.sandi`, return and choose a folder | Unlock screen, no crash in `logcat`, no file |
| 9 | Save a vault with files on desktop, copy it over, download from it on the phone, and the other way round | Identical in both directions |
| 10 | After all steps, edit and save an entry | The vault still saves without picking its folder again |
