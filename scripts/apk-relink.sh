#!/bin/sh
# apk-relink.sh IN.apk OUT.apk
#
# Rebuilds the manifest and resources of an APK that `fyne package` made, and keeps only its code
# (classes.dex and lib/). The fyne tool writes target SDK 29 into a debug APK and builds its own
# resource table, which recent launchers cannot read: the app showed Android's robot icon and the
# name org.golang.app.GoNativeActivity. aapt2 links the repository's AndroidManifest.xml with the
# app icon (@mipmap/icon) and the SDK versions below instead. The icon is the adaptive icon in
# scripts/android/res on Android 8 and later, and Icon.png on older versions.
#
# OUT.apk is not aligned or signed: run zipalign, then apksigner.
#
#   AAPT2        aapt2 from the Android build-tools (required)
#   JAVA_HOME    JDK used by javac and d8 (required)
#   ANDROID_JAR  android.jar of an installed SDK platform (required)
#   TARGET_SDK   target SDK version (default 35)
#   MIN_SDK      minimum SDK version (default 21, as the fyne tool)
set -eu

in=$1
out=$2
: "${AAPT2:?set AAPT2 to aapt2 from the Android build-tools}"
: "${ANDROID_JAR:?set ANDROID_JAR to the android.jar of an installed SDK platform}"
TARGET_SDK=${TARGET_SDK:-35}
MIN_SDK=${MIN_SDK:-21}

root=$(cd "$(dirname "$0")/.." && pwd)
in=$(cd "$(dirname "$in")" && pwd)/$(basename "$in")
case $out in /*) ;; *) out=$(pwd)/$out ;; esac

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir -p "$work/res" "$work/flat" "$work/code"

cp -R "$root/scripts/android/res/." "$work/res/"
mkdir -p "$work/res/mipmap-xxxhdpi"
cp "$root/Icon.png" "$work/res/mipmap-xxxhdpi/icon.png"
# The fyne tool refuses android:icon in the manifest (it adds its own), so it is added here.
grep -q 'android:icon=' "$root/AndroidManifest.xml" && { echo "apk-relink: remove android:icon from AndroidManifest.xml" >&2; exit 1; }
# It also refuses a second activity, so the file picker's comes from scripts/android/activity.xml.
sed 's|<application |<application android:icon="@mipmap/icon" |' "$root/AndroidManifest.xml" |
	awk -v extra="$root/scripts/android/activity.xml" '/<\/application>/ {while ((getline line < extra) > 0) print line} {print}' \
	> "$work/AndroidManifest.xml"
grep -q 'TransferPicker' "$work/AndroidManifest.xml" || { echo "apk-relink: no </application> in AndroidManifest.xml" >&2; exit 1; }
grep -q 'android:icon="@mipmap/icon"' "$work/AndroidManifest.xml" || { echo "apk-relink: no <application in AndroidManifest.xml" >&2; exit 1; }

for f in "$work"/res/*/*.png "$work"/res/*/*.xml; do
	"$AAPT2" compile -o "$work/flat" "$f"
done
rm -f "$out"
"$AAPT2" link -o "$out" --manifest "$work/AndroidManifest.xml" -I "$ANDROID_JAR" \
	--min-sdk-version "$MIN_SDK" --target-sdk-version "$TARGET_SDK" "$work"/flat/*.flat

(cd "$work/code" && unzip -q "$in" classes.dex 'lib/*')
mkdir -p "$work/classes" "$work/dex"
"$JAVA_HOME/bin/javac" -source 8 -target 8 -classpath "$ANDROID_JAR" -d "$work/classes" \
	"$root"/scripts/android/*.java
"$(dirname "$AAPT2")/d8" --release --min-api "$MIN_SDK" --lib "$ANDROID_JAR" --output "$work/dex" \
	"$work/code/classes.dex" "$work/classes/io/github/herryg91/sandi"/*.class
cp "$work/dex/classes.dex" "$work/code/classes.dex"
(cd "$work/code" && zip -qrD "$out" classes.dex lib)
