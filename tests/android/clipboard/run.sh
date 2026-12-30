#!/bin/sh
# Builds and installs the clipboard probe and its observer on an explicitly selected disposable device.
set -eu
: "${ANDROID_SERIAL:?select a disposable test device}"
: "${ANDROID_HOME:?}"
: "${JAVA_HOME:?}"
tools=${SANDI_ANDROID_BUILD_TOOLS:-"$ANDROID_HOME/build-tools/35.0.1"}
android_jar=${SANDI_ANDROID_JAR:-"$ANDROID_HOME/platforms/android-35/android.jar"}
source_dir=$(cd "$(dirname "$0")" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
"$JAVA_HOME/bin/keytool" -genkeypair -keystore "$work/test.jks" -storepass android -alias probe -keyalg RSA -dname CN=SandiClipboardProbe >/dev/null 2>&1
for app in probe observer; do
	mkdir -p "$work/$app/classes" "$work/$app/dex"
	"$tools/aapt2" link -o "$work/$app/unsigned.apk" --manifest "$source_dir/$app/AndroidManifest.xml" -I "$android_jar" --min-sdk-version 28 --target-sdk-version 35
	"$JAVA_HOME/bin/javac" -nowarn -source 8 -target 8 -classpath "$android_jar" -d "$work/$app/classes" "$source_dir/$app"/*.java
	find "$work/$app/classes" -name '*.class' -exec "$tools/d8" --min-api 28 --lib "$android_jar" --output "$work/$app/dex" {} +
	(cd "$work/$app/dex" && zip -q "$work/$app/unsigned.apk" classes.dex)
	"$tools/zipalign" -f 4 "$work/$app/unsigned.apk" "$work/$app/aligned.apk"
	"$tools/apksigner" sign --ks "$work/test.jks" --ks-pass pass:android --out "$work/$app.apk" "$work/$app/aligned.apk"
	"$ANDROID_HOME/platform-tools/adb" install -r "$work/$app.apk"
done
