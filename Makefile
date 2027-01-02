GO        ?= go
PKGS      := ./...
THREATS   := 'Test(Leak|Tamper|Replace|SideLeak|Netguard|Passgen|Strength|Harden|Memseal)_'
# Fyne's bridge to Windows screen readers is behind a build tag. The other systems have Sandi's own, and
# Fyne's must stay out of them (spec 003 research R6).
BUILD_TAGS := $(if $(filter windows,$(shell $(GO) env GOOS)),-tags accessibility)
RUN_PREFS := $(shell mktemp -d 2>/dev/null || echo /tmp/sandi-run)

.PHONY: test test-crypto test-threats test-crash lint logscan nonet licenses-check notices notices-check bench run build apk apk-check emulator apk-install mac-app mac-sign mac-check \
	release release-check release-mac release-windows release-android release-sums

test:
	$(GO) test -short $(BUILD_TAGS) $(PKGS)

test-crypto:
	$(GO) test -run 'Test(KAT|Header|Cryptobox|Codec|Fixture)' ./internal/pkg/cryptobox/... ./internal/domain/vault/repository/...
	$(GO) test -run '^$$' -fuzz FuzzDecodeHeader -fuzztime 10s ./internal/pkg/cryptobox
	$(GO) test -run '^$$' -fuzz FuzzDecodePayload -fuzztime 10s ./internal/domain/vault/repository/vault_repository

test-threats:
	$(GO) test -run $(THREATS) $(PKGS)

test-crash:
	$(GO) test -run 'TestCrash_' -count=1 ./internal/domain/vault/repository/vault_repository ./internal/pkg/filestore

lint:
	golangci-lint run $(PKGS)
	$(GO) vet $(PKGS)

# No line of Java or Objective-C logs or prints; forbidigo in .golangci.yml checks the Go code.
logscan:
	@if grep -rnE '\b(Log\.[a-z]+|System\.(out|err)|printStackTrace|NSLog|os_log|printf|fprintf)\b' scripts/android internal --include='*.java' --include='*.m' --include='*.c' --include='*.h'; then \
		echo "logscan: native code must not log or print: secrets must never reach logs (Principle VI)"; exit 1; fi
	@echo "logscan: native code neither logs nor prints"

nonet:
	$(GO) run ./scripts/nonet

licenses-check:
	$(GO) run ./scripts/licenses

# THIRD_PARTY_NOTICES.txt: the license files of every linked module (research R8 of spec 002).
notices:
	$(GO) run ./scripts/notices

notices-check:
	$(GO) run ./scripts/notices -check

bench:
	$(GO) test -run '^$$' -bench 'Benchmark(Unlock|Search1000)' -benchtime 5x ./internal/...

# Runs the app with a throwaway preferences folder, so a real last-vault setting is never touched.
run: build
	HOME=$(RUN_PREFS) XDG_CONFIG_HOME=$(RUN_PREFS) APPDATA=$(RUN_PREFS) ./sandi

build:
	$(GO) build $(BUILD_TAGS) -trimpath -ldflags=-buildid= -o sandi .

# A test APK, signed with the debug key; `make release-android` builds the signed ones.
# APK_ARCH: arm64 (default, phones and Apple Silicon emulators), arm, amd64, 386, or "" for all in one.
APK_ARCH ?= arm64
# Like a release APK it is relinked (RELINK) and checked (apk-check). The debug key is
# DEBUG_KEYSTORE, made the way Android Studio makes it if it is missing.
DEBUG_KEYSTORE ?= $(HOME)/.android/debug.keystore
apk:
	@$(ANDROID_TOOLS_CHECK)
	@mkdir -p $(WORK)
	$(FYNE_KEEP_TOML); $(ANDROID_BUILD) "$(FYNE)" package -os android$(if $(APK_ARCH),/$(APK_ARCH)) -app-id $(APP_ID) -name Sandi; s=$$?; $(FYNE_RESTORE); exit $$s
	$(RELINK) Sandi.apk $(WORK)/relinked.apk
	$(MAKE) --no-print-directory apk-check APK=$(WORK)/relinked.apk
	"$(AAPT2_DIR)zipalign" -P 16 -f 4 $(WORK)/relinked.apk $(WORK)/aligned.apk
	@test -f "$(DEBUG_KEYSTORE)" || { mkdir -p "$(dir $(DEBUG_KEYSTORE))" && "$(JAVA_HOME)/bin/keytool" -genkeypair -keystore "$(DEBUG_KEYSTORE)" \
		-storepass android -keypass android -alias androiddebugkey -keyalg RSA -keysize 2048 -validity 10000 -dname "CN=Android Debug,O=Android,C=US"; }
	JAVA_HOME="$(JAVA_HOME)" "$(AAPT2_DIR)apksigner" sign --ks "$(DEBUG_KEYSTORE)" --ks-pass pass:android --out Sandi.apk $(WORK)/aligned.apk
	@rm -f Sandi.apk.idsig $(WORK)/relinked.apk $(WORK)/aligned.apk

# Start the Android emulator AVD (default: the first one Android Studio made) and wait until it
# has booted. It keeps running after make ends; close its window to stop it.
ADB ?= $(ANDROID_HOME)/platform-tools/adb
AVD ?= $(firstword $(shell "$(ANDROID_HOME)/emulator/emulator" -list-avds 2>/dev/null))
emulator:
	@test -n "$(AVD)" || { echo "emulator: no AVD found; make one in Android Studio (Device Manager)"; exit 1; }
	@if "$(ADB)" devices | grep -q '^emulator-'; then echo "emulator: already running"; else \
		mkdir -p $(WORK); \
		echo "emulator: starting $(AVD) (log in $(WORK)/emulator.log)"; \
		nohup "$(ANDROID_HOME)/emulator/emulator" -avd "$(AVD)" >$(WORK)/emulator.log 2>&1 & \
	fi; \
	"$(ADB)" wait-for-device; \
	until [ "$$("$(ADB)" shell getprop sys.boot_completed 2>/dev/null | tr -d '\r')" = 1 ]; do sleep 2; done; \
	echo "emulator: $(AVD) is ready"

# Install Sandi.apk (from `make apk`) on the running emulator or a phone on USB, then open it.
apk-install:
	@test -f Sandi.apk || { echo "apk-install: no Sandi.apk; run make apk first"; exit 1; }
	"$(ADB)" install -r Sandi.apk
	"$(ADB)" shell am start -n $(APP_ID)/org.golang.app.GoNativeActivity

# Checks APK (default Sandi.apk): no permission at all, target SDK TARGET_SDK, the app's name and
# icon, not debuggable.
APK ?= Sandi.apk
apk-check:
	@out="$$("$(AAPT2_DIR)aapt2" dump permissions "$(APK)")" || { echo "apk-check: cannot inspect permissions"; exit 1; }; \
	if echo "$$out" | grep -qi 'uses-permission'; then echo "APK declares permissions:"; echo "$$out"; exit 1; fi; \
	badging="$$("$(AAPT2_DIR)aapt2" dump badging "$(APK)")" || exit 1; \
	echo "$$badging" | grep -q "^targetSdkVersion:'$(TARGET_SDK)'" || { echo "apk-check: target SDK is not $(TARGET_SDK)"; exit 1; }; \
	echo "$$badging" | grep -q "^application: label='Sandi' icon='res/mipmap" || { echo "apk-check: the app name or icon is missing"; exit 1; }; \
	if echo "$$badging" | grep -q application-debuggable; then echo "apk-check: the APK is debuggable"; exit 1; fi; \
	echo "apk-check: no permissions, target SDK $(TARGET_SDK), name and icon, not debuggable"
	@sh scripts/check-android-backup.sh "$(AAPT2_DIR)aapt2" "$(APK)"

# A macOS release: package the app, then sign it with the hardened runtime (research R21, T72).
# SIGN_ID is a "Developer ID Application" identity from the keychain.
mac-app:
	fyne package -os darwin -name Sandi -release

mac-sign:
	@test -n "$(SIGN_ID)" || { echo "mac-sign: set SIGN_ID to a Developer ID Application identity"; exit 1; }
	codesign --force --deep --timestamp --options runtime --entitlements build/darwin/entitlements.plist --sign "$(SIGN_ID)" Sandi.app

mac-check:
	@if grep -q "<key>com.apple.security.get-task-allow</key>" build/darwin/entitlements.plist; then echo "mac-check: get-task-allow in build/darwin/entitlements.plist"; exit 1; fi
	@codesign --display --verbose=2 Sandi.app 2>&1 | grep -q 'flags=.*runtime' || { echo "mac-check: hardened runtime missing"; exit 1; }
	@if codesign --display --entitlements - Sandi.app 2>/dev/null | grep -q get-task-allow; then echo "mac-check: get-task-allow present"; exit 1; fi
	@echo "mac-check: hardened runtime, no get-task-allow"

# ---------------------------------------------------------------------------------------------
# Release: `make release` builds every platform into release/v$(VERSION)/ (git ignores release/).
# Runs on macOS. The version comes from FyneApp.toml; the tag v$(VERSION) must point at HEAD.
#   KEYSTORE          Android signing keystore (default release/sandi-release.jks; git ignores release/ and *.jks)
#   KEY_NAME          its key alias (default sandi); apksigner asks for the password on the terminal
#   SIGN_ID           optional "Developer ID Application" identity; without it the .app is signed ad hoc
#   MINGW_CC          C cross-compiler for Windows (brew install mingw-w64)
#   ANDROID_HOME      Android SDK (default ~/Library/Android/sdk)
#   ANDROID_NDK_HOME  NDK r27 (default: the newest NDK in the SDK)
#   ANDROID_ARCHS     one APK per CPU type, so each is small (default: arm64 arm)
#   TARGET_SDK        the Android target SDK of the APKs (default 35)
#   ANDROID_JAR       android.jar of an installed SDK platform, to link with (default: the newest)
#   JAVA_HOME         a Java runtime for apksigner (default: the system's, else Android Studio's)
# ---------------------------------------------------------------------------------------------
VERSION          := $(shell sed -n 's/^[[:space:]]*Version[[:space:]]*=[[:space:]]*"\(.*\)"/\1/p' FyneApp.toml)
DIST             := release/v$(VERSION)
WORK             := build/release
APP_ID           := io.github.herryg91.sandi
KEYSTORE         ?= release/sandi-release.jks
KEY_NAME         ?= sandi
MINGW_CC         ?= x86_64-w64-mingw32-gcc
FYNE             ?= $(firstword $(shell command -v fyne) $(shell $(GO) env GOPATH)/bin/fyne)
ANDROID_HOME     ?= $(HOME)/Library/Android/sdk
ANDROID_NDK_HOME ?= $(lastword $(sort $(wildcard $(ANDROID_HOME)/ndk/*)))
ANDROID_ARCHS    ?= arm64 arm
AAPT2_DIR        := $(dir $(lastword $(sort $(wildcard $(ANDROID_HOME)/build-tools/*/aapt2))))
ANDROID_JAR      ?= $(lastword $(sort $(wildcard $(ANDROID_HOME)/platforms/android-*/android.jar)))
# Play Protect warns at install about an app whose target SDK is more than two below the newest
# Android ("built for an older version of Android").
TARGET_SDK       ?= 35
# Native code aligned for 16 KB memory pages, which newer phones use (as fyne's release mode does).
ANDROID_BUILD    = CGO_LDFLAGS="-Wl,-z,max-page-size=16384" ANDROID_HOME="$(ANDROID_HOME)" ANDROID_NDK_HOME="$(ANDROID_NDK_HOME)"
# Of the fyne tool's APK only the code is kept: scripts/apk-relink.sh links the manifest, the icon
# and TARGET_SDK with aapt2. The fyne tool writes target SDK 29, and its icon and name do not show.
RELINK           = JAVA_HOME="$(JAVA_HOME)" AAPT2="$(AAPT2_DIR)aapt2" ANDROID_JAR="$(ANDROID_JAR)" TARGET_SDK=$(TARGET_SDK) sh scripts/apk-relink.sh
ANDROID_TOOLS_CHECK = test -x "$(AAPT2_DIR)aapt2" || { echo "no aapt2 in the Android build-tools of $(ANDROID_HOME)"; exit 1; }; \
	test -f "$(ANDROID_JAR)" || { echo "no android.jar: install an SDK platform (Android Studio, SDK Manager)"; exit 1; }; \
	test -x "$(JAVA_HOME)/bin/java" || { echo "no Java runtime for apksigner; set JAVA_HOME (Android Studio has one)"; exit 1; }
STUDIO_JAVA      := /Applications/Android Studio.app/Contents/jbr/Contents/Home
JAVA_HOME        ?= $(shell /usr/libexec/java_home 2>/dev/null || { test -d "$(STUDIO_JAVA)" && echo "$(STUDIO_JAVA)"; })
# fyne package -release rewrites FyneApp.toml (it bumps Build); every fyne call puts it back.
FYNE_KEEP_TOML   = cp FyneApp.toml $(WORK)/FyneApp.toml.bak
FYNE_RESTORE     = cp $(WORK)/FyneApp.toml.bak FyneApp.toml

release: release-check release-mac release-windows release-android release-sums
	@echo "release: $(DIST) is ready; upload its files to the GitHub Release of v$(VERSION)"
	@ls -lh $(DIST)

release-check:
	@test -n "$(VERSION)" || { echo "release-check: no Version in FyneApp.toml"; exit 1; }
	@test -z "$$(git status --porcelain)" || { echo "release-check: the working tree has changes; commit them first"; exit 1; }
	@test "$$(git rev-parse -q --verify 'v$(VERSION)^{commit}')" = "$$(git rev-parse HEAD)" || \
		{ echo "release-check: tag v$(VERSION) must point at HEAD (git tag -a v$(VERSION) -m v$(VERSION))"; exit 1; }
	@grep -q 'android:versionName="$(VERSION)"' AndroidManifest.xml || \
		{ echo "release-check: android:versionName in AndroidManifest.xml is not $(VERSION)"; exit 1; }
	@grep -q '^\*\*Latest version: $(VERSION)\*\*' README.md && ! grep -oE '(Sandi-|download/)v[0-9]+\.[0-9]+\.[0-9]+' README.md | grep -qvF 'v$(VERSION)' || \
		{ echo "release-check: the Install section of README.md is not all $(VERSION)"; exit 1; }
	@test -f Icon.png || { echo "release-check: Icon.png is missing"; exit 1; }
	@test -x "$(FYNE)" || { echo "release-check: fyne tool not found (go install fyne.io/tools/cmd/fyne@v1.7.5)"; exit 1; }
	@echo "release-check: v$(VERSION) at $$(git rev-parse --short HEAD)"

# macOS: one universal binary (Apple Silicon and Intel), packaged, signed, checked and put
# in a disk image beside a link to Applications, so installing is one drag.
release-mac:
	@mkdir -p $(DIST) $(WORK)
	CGO_ENABLED=1 GOOS=darwin GOARCH=arm64 $(GO) build -trimpath -ldflags=-buildid= -o $(WORK)/sandi-arm64 .
	CGO_ENABLED=1 GOOS=darwin GOARCH=amd64 $(GO) build -trimpath -ldflags=-buildid= -o $(WORK)/sandi-amd64 .
	lipo -create -output $(WORK)/sandi-darwin $(WORK)/sandi-arm64 $(WORK)/sandi-amd64
	rm -rf Sandi.app
	$(FYNE_KEEP_TOML); "$(FYNE)" package -os darwin -name Sandi -release --exe $(WORK)/sandi-darwin; s=$$?; $(FYNE_RESTORE); exit $$s
	codesign --force --deep --options runtime --entitlements build/darwin/entitlements.plist --sign "$(or $(SIGN_ID),-)" Sandi.app
	$(MAKE) --no-print-directory mac-check
	rm -rf $(WORK)/dmg
	mkdir -p $(WORK)/dmg
	ditto Sandi.app $(WORK)/dmg/Sandi.app
	ln -s /Applications $(WORK)/dmg/Applications
	hdiutil create -quiet -ov -volname Sandi -srcfolder $(WORK)/dmg -fs HFS+ -format UDZO $(DIST)/Sandi-v$(VERSION)-macos-universal.dmg
	hdiutil verify -quiet $(DIST)/Sandi-v$(VERSION)-macos-universal.dmg
	rm -rf Sandi.app $(WORK)/dmg

# Windows (amd64), cross-compiled with MinGW-w64.
release-windows:
	@command -v $(MINGW_CC) >/dev/null || { echo "release-windows: $(MINGW_CC) not found (brew install mingw-w64)"; exit 1; }
	@mkdir -p $(DIST) $(WORK)
	rm -f Sandi.exe
	$(FYNE_KEEP_TOML); CGO_ENABLED=1 GOARCH=amd64 CC=$(MINGW_CC) "$(FYNE)" package --tags accessibility -os windows -name Sandi -release; s=$$?; $(FYNE_RESTORE); exit $$s
	mv Sandi.exe $(DIST)/Sandi-v$(VERSION)-windows-amd64.exe

# Android: one APK per CPU type in ANDROID_ARCHS. `fyne release` makes a Play Store bundle (.aab,
# it needs bundletool), so the APK is built with `fyne package` without debug info (-ldflags=-w,
# as fyne's release mode does), relinked with the manifest, the icon and TARGET_SDK (RELINK),
# checked (apk-check), then aligned and signed with the release keystore by apksigner. The
# password is asked once, not echoed, and handed to apksigner in an environment variable that
# ends with the recipe.
release-android:
	@test -f "$(KEYSTORE)" || { echo "release-android: keystore $(KEYSTORE) not found (set KEYSTORE=...)"; exit 1; }
	@test -f "$(ANDROID_NDK_HOME)/source.properties" || { echo "release-android: no NDK at '$(ANDROID_NDK_HOME)'; set ANDROID_NDK_HOME to an NDK r27"; exit 1; }
	@test -x "$(AAPT2_DIR)apksigner" || { echo "release-android: no apksigner in the Android build-tools"; exit 1; }
	@$(ANDROID_TOOLS_CHECK)
	@mkdir -p $(DIST) $(WORK)
	@printf "Keystore password for $(KEYSTORE): "; stty -echo 2>/dev/null; read -r SANDI_KS_PASS; stty echo 2>/dev/null; echo; \
	export SANDI_KS_PASS; \
	for arch in $(ANDROID_ARCHS); do \
		echo "release-android: $$arch"; \
		rm -f Sandi.apk $(WORK)/relinked.apk $(WORK)/aligned.apk; \
		$(FYNE_KEEP_TOML); GOFLAGS=-ldflags=-w $(ANDROID_BUILD) "$(FYNE)" package -os android/$$arch -app-id $(APP_ID) -name Sandi; s=$$?; $(FYNE_RESTORE); \
		[ $$s -eq 0 ] || exit $$s; \
		$(RELINK) Sandi.apk $(WORK)/relinked.apk || exit 1; \
		$(MAKE) --no-print-directory apk-check APK=$(WORK)/relinked.apk || exit 1; \
		"$(AAPT2_DIR)zipalign" -P 16 -f 4 $(WORK)/relinked.apk $(WORK)/aligned.apk || exit 1; \
		JAVA_HOME="$(JAVA_HOME)" "$(AAPT2_DIR)apksigner" sign --ks "$(KEYSTORE)" --ks-key-alias $(KEY_NAME) --ks-pass env:SANDI_KS_PASS --out $(DIST)/Sandi-v$(VERSION)-android-$$arch.apk $(WORK)/aligned.apk || exit 1; \
		JAVA_HOME="$(JAVA_HOME)" "$(AAPT2_DIR)apksigner" verify $(DIST)/Sandi-v$(VERSION)-android-$$arch.apk || exit 1; \
		rm -f Sandi.apk $(WORK)/relinked.apk $(WORK)/aligned.apk $(DIST)/Sandi-v$(VERSION)-android-$$arch.apk.idsig; \
	done

release-sums:
	cd $(DIST) && rm -f SHA256SUMS && shasum -a 256 Sandi-* > SHA256SUMS && cat SHA256SUMS
