#!/bin/sh
# Build and install only on the explicitly selected disposable emulator or test device.
set -eu
: "${ANDROID_SERIAL:?select a disposable test device}"
: "${ANDROID_HOME:?}"
: "${JAVA_HOME:?}"
tools=${SANDI_ANDROID_BUILD_TOOLS:-"$ANDROID_HOME/build-tools/35.0.1"}
android_jar=${SANDI_ANDROID_JAR:-"$ANDROID_HOME/platforms/android-35/android.jar"}
source_dir=$(cd "$(dirname "$0")" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir -p "$work/classes" "$work/dex"
"$tools/aapt2" link -o "$work/unsigned.apk" --manifest "$source_dir/AndroidManifest.xml" -I "$android_jar" --min-sdk-version 24 --target-sdk-version 35
"$JAVA_HOME/bin/javac" -source 8 -target 8 -classpath "$android_jar" -d "$work/classes" "$source_dir/ReceiverActivity.java"
"$tools/d8" --min-api 24 --lib "$android_jar" --output "$work/dex" "$work/classes/io/github/herryg91/sandi/backuptest/ReceiverActivity.class"
(cd "$work/dex" && zip -q "$work/unsigned.apk" classes.dex)
"$tools/zipalign" -f 4 "$work/unsigned.apk" "$work/aligned.apk"
"$JAVA_HOME/bin/keytool" -genkeypair -keystore "$work/test.jks" -storepass android -alias receiver -keyalg RSA -dname CN=SandiTestReceiver >/dev/null 2>&1
"$tools/apksigner" sign --ks "$work/test.jks" --ks-pass pass:android --out "$work/receiver.apk" "$work/aligned.apk"
"$ANDROID_HOME/platform-tools/adb" install "$work/receiver.apk"
