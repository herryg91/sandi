#!/bin/sh
set -eu

aapt2=$1
apk=$2
tools_dir=$(dirname "$aapt2")
manifest=$("$aapt2" dump xmltree "$apk" --file AndroidManifest.xml)
if ! printf '%s\n' "$manifest" | awk '
	/E: / {
		if (provider && name && authority && private && grants) matches++
		provider = ($0 ~ /E: provider /)
		name = authority = private = grants = 0
	}
	provider && /:name.*="io.github.herryg91.sandi.BackupProvider"/ {name=1}
	provider && /:authorities.*="io.github.herryg91.sandi.backups"/ {authority=1}
	provider && /:exported.*=(false|\(type 0x12\)0x0)$/ {private=1}
	provider && /:grantUriPermissions.*=(true|\(type 0x12\)0xffffffff)$/ {grants=1}
	/:name.*="org.golang.app.GoNativeActivity"/ {activity=1}
	END {
		if (provider && name && authority && private && grants) matches++
		exit !(matches == 1 && activity)
	}
'; then
	echo "apk-check: backup provider flags or GoNativeActivity are missing" >&2
	exit 1
fi
if ! printf '%s\n' "$manifest" | awk '
	/E: / {
		if (activity && picker && private) matches++
		activity = ($0 ~ /E: activity /)
		picker = private = 0
	}
	activity && /:name.*="io.github.herryg91.sandi.TransferPicker"/ {picker=1}
	activity && /:exported.*=(false|\(type 0x12\)0x0)$/ {private=1}
	END {
		if (activity && picker && private) matches++
		exit !(matches == 1)
	}
'; then
	echo "apk-check: the private TransferPicker activity is missing or can be opened by other apps" >&2
	exit 1
fi
if printf '%s\n' "$manifest" | grep 'E: uses-permission' >/dev/null; then
	echo "apk-check: the APK asks for a permission" >&2
	exit 1
fi
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
unzip -p "$apk" classes.dex > "$work/classes.dex"
descriptors=$("$tools_dir/dexdump" "$work/classes.dex" | awk '/Class descriptor/ {print $NF}')
if ! printf '%s\n' "$descriptors" | grep -Fx "'Lio/github/herryg91/sandi/BackupProvider;'" >/dev/null ||
	! printf '%s\n' "$descriptors" | grep -Fx "'Lio/github/herryg91/sandi/TransferPicker;'" >/dev/null ||
	! printf '%s\n' "$descriptors" | grep -Fx "'Lio/github/herryg91/sandi/SecureInput;'" >/dev/null ||
	! printf '%s\n' "$descriptors" | grep -Fx "'Lio/github/herryg91/sandi/ScreenReader;'" >/dev/null ||
	! printf '%s\n' "$descriptors" | grep -Fx "'Lorg/golang/app/GoNativeActivity;'" >/dev/null; then
	echo "apk-check: a class of Sandi or GoNativeActivity is missing from DEX" >&2
	exit 1
fi
