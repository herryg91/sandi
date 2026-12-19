# Desktop quickstart validation

| Environment | Local save | Browser transfer | Synced folder |
| --- | --- | --- | --- |
| macOS arm64 | Headless Settings run saved a byte-identical backup, showed the actual path and browser instructions, handled dismissal and repeated taps, and retried after the original destination disappeared. A separate APFS test preserved the competing file. | Pending signed-in and signed-out trials. | Pending client-connected and disconnected trials. |
| Linux arm64 | The native Sandi window ran on Debian 13 under Xvfb without networking or a Drive client. The picker saved twice in the same minute under distinct names. Both matched the source digest. Settings displayed the actual path and browser instructions. Removing the selected folder before confirming yielded a save error. A retry in the local folder succeeded. | Pending. | Pending. |
| Windows amd64 | The current GUI and filestore test binaries cross-compiled as amd64 Windows executables. Runtime and GUI quickstart pending. | Pending. | Pending. |

Deterministic file store tests cover unsupported storage and an uncertain move
result. Real unsupported writable volumes and Drive-synced storage remain to be
tested. See [desktop publication evidence](desktop-probe.md).
