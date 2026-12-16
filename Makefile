GO        ?= go
PKGS      := ./...
THREATS   := 'Test(Leak|Tamper|Replace|SideLeak|Netguard|Passgen|Strength|Harden|Memseal)_'
RUN_PREFS := $(shell mktemp -d 2>/dev/null || echo /tmp/sandi-run)

.PHONY: test test-crypto test-threats test-crash lint nonet notices notices-check bench run build apk apk-check mac-app mac-sign mac-check

test:
	$(GO) test -short $(PKGS)

test-crypto:
	$(GO) test -run 'Test(KAT|Header|Cryptobox|Codec|Fixture)' ./internal/pkg/cryptobox/... ./internal/domain/vault/repository/...
	$(GO) test -run '^$$' -fuzz FuzzDecodeHeader -fuzztime 10s ./internal/pkg/cryptobox
	$(GO) test -run '^$$' -fuzz FuzzDecodePayload -fuzztime 10s ./internal/domain/vault/repository/vault_repository

test-threats:
	$(GO) test -run $(THREATS) $(PKGS)

test-crash:
	$(GO) test -run 'TestCrash_' -count=1 ./internal/domain/vault/repository/vault_repository

lint:
	golangci-lint run $(PKGS)
	$(GO) vet $(PKGS)

nonet:
	$(GO) run ./scripts/nonet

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
	$(GO) build -trimpath -ldflags=-buildid= -o sandi .

apk:
	fyne package -os android -release -app-id io.github.herryg91.sandi -name Sandi

apk-check:
	@out="$$(aapt2 dump permissions Sandi.apk | grep -i 'uses-permission' || true)"; \
	if [ -n "$$out" ]; then echo "APK declares permissions:"; echo "$$out"; exit 1; fi; \
	echo "apk-check: no permissions"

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
