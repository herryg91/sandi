# Local and Drive portability

| Direction | Local result | Drive result |
| --- | --- | --- |
| Android 15 emulator to macOS arm64 | Copied a Downloads backup to macOS. The desktop repository opened a duplicate, matched every fixture field and setting, saved a synthetic edit and reopened that edit. The original and archive digests stayed intact. | Pending physical-phone Drive transfer. |
| macOS arm64 to Android 15 emulator | Saved a desktop backup of the same fixture and transferred it over ADB. An offline unlock of the working copy displayed both fixture entries. The original fixture, desktop archive and working copy digests matched. | Pending browser or Drive client transfer. |
| Android 15 emulator to Debian 13 arm64 | Transferred a MediaStore backup over ADB. The Linux repository matched all fields, passwords, notes and settings to the fixture. The native Sandi window opened a separate copy offline, saved an edit and reopened it with the edit present. The archive and original digests stayed unchanged. | Pending. |
| Debian 13 arm64 to Android 15 emulator | Transferred the backup made by the Linux GUI over ADB. The archive and separate working copy matched the fixture before editing. Android opened the working copy offline, saved a synthetic entry and reopened with that entry after process restart. Only the working copy digest changed. UI screenshots used a temporary build with screen capture enabled. | Pending. |
| Android to Windows | Pending Windows runtime. | Pending. |
| Windows to Android | Pending Windows runtime. | Pending. |

The four local transfers used the committed vault fixture. The broader
independence scenarios, including a newer original and a missing original,
are in [open a separate working copy](open-copy.md). The six-direction matrix
requires each platform route and actual Drive transfers.
