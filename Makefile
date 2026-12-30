# Short names for the commands of the client. The work is done by MyGo's tool
# (go tool mygo, pinned in go.mod); README.md says what each target needs.
# Written for macOS, where every platform can be built.

MYGO := go tool mygo

# The server's long connection, ws(s)://<host>/ws. The dev targets default to
# the local server (xiaoju: make run); the Android emulator reaches the host's
# localhost at 10.0.2.2. The build targets have no default: SERVER is required.
SERVER  ?=
# The production server, which make release writes in.
PRODUCTION := wss://api.xiaoj.space/ws
LOCAL   := ws://localhost:8080/ws
ANDROID := ws://10.0.2.2:8080/ws

# An optional simulator, emulator or device for dev-ios and dev-android
# (make devices lists them), and the version of a build in place of mygo.json's.
DEVICE  ?=
VERSION ?=

# An optional language for one run of a dev target, such as zh-Hans, en or
# zh-Hant; without it the app follows the system's.
LOCALE  ?=
lang     = $(if $(LOCALE),-lang $(LOCALE))

# mygo dev on a desktop reads the address from the environment; the phone and
# production builds have it written in.
dev_env   = XIAOJU_SERVER_URL='$(1)' MYGO_LDFLAGS='-X main.serverURL=$(1)'
build_env = $(if $(SERVER),MYGO_LDFLAGS='-X main.serverURL=$(SERVER)',$(error SERVER is required, e.g. make $@ SERVER=wss://example.com/ws))
comma     := ,
build     = $(build_env) $(MYGO) build -platform $(1) $(if $(VERSION),-version $(VERSION))

# A release takes the production address and no other, and always a version.
release_ok = $(if $(SERVER),$(error make release always uses $(PRODUCTION): drop SERVER, or use make build-*))$(if $(VERSION),,$(error VERSION is required, e.g. make $@ VERSION=1.0.0))
signed_ok  = $(if $(shell grep '"keystore"' mygo.json),,$(error mygo.json names no android.keystore, so the package would have the debug key: release the other platforms one by one))

.PHONY: release release-macos release-windows release-linux release-ios release-android release-android-arm64
.PHONY: dev dev-ios dev-android build build-macos build-windows build-linux build-ios build-android build-android-arm64 build-all \
	check test clean doctor devices

dev: ## run on this Mac, rebuilding as the code changes
	$(call dev_env,$(or $(SERVER),$(LOCAL))) $(MYGO) dev $(lang)

dev-ios: ## run on the iOS simulator
ifeq ($(DEVICE),)
	@xcrun simctl list devices booted | grep -q Booted || { \
		echo "no simulator is booted: start one in DeviceHub (open -a DeviceHub), or pass DEVICE=<name or UDID> (make devices lists them)"; exit 1; }
endif
	$(call dev_env,$(or $(SERVER),$(LOCAL))) $(MYGO) dev -platform ios $(lang) $(if $(DEVICE),-device '$(DEVICE)')

dev-android: ## run on the Android emulator
	$(call dev_env,$(or $(SERVER),$(ANDROID))) $(MYGO) dev -platform android $(lang) $(if $(DEVICE),-device '$(DEVICE)')

build: build-macos ## the package of this Mac

build-macos: ## .app and .dmg, for Intel and Apple silicon
	$(call build,darwin/universal)

build-windows: ## .exe, for x64 and ARM; add the installers by installing makensis
	$(call build,windows/amd64$(comma)windows/arm64)

build-linux: ## .deb, .rpm and .tar.gz, for x86-64 and ARM; GTK 4.14 or later on the target
	$(call build,linux/amd64$(comma)linux/arm64)

build-ios: ## .ipa; needs the team's certificate and profile
	$(call build,ios)

build-android: ## .apk and .aab; the debug key signs unless mygo.json names a keystore
	$(call build,android)

build-android-arm64: ## the same for ARM64 phones alone, a third of the size; it replaces build-android's files
	$(call build,android/arm64)

build-all: build-macos build-windows build-linux build-ios build-android

release: ## every platform for the production server; VERSION is required
	$(release_ok)$(signed_ok)$(MAKE) build-all SERVER=$(PRODUCTION)

release-macos release-windows release-linux release-ios: ## one platform of it
	$(release_ok)$(MAKE) build-$(@:release-%=%) SERVER=$(PRODUCTION)

release-android release-android-arm64: ## the same, only with the release key
	$(release_ok)$(signed_ok)$(MAKE) build-$(@:release-%=%) SERVER=$(PRODUCTION)

check: ## gofmt, vet, MyGo's check of the UI code and of the catalogs
	@test -z "$$(gofmt -l .)" || { gofmt -l .; echo "gofmt: the files above need formatting"; exit 1; }
	go vet ./...
	$(MYGO) vet
	@# i18n check only warns of a missing message; a warning fails here too.
	@out="$$($(MYGO) i18n check -generated 2>&1)"; st=$$?; echo "$$out"; \
		test $$st -eq 0 && ! echo "$$out" | grep -q ': warning:'

test:
	go test ./...

clean: ## remove the builds
	rm -rf build .mygo

doctor: ## check that this machine can build each platform
	$(MYGO) doctor

devices: ## list the simulators, emulators and devices
	$(MYGO) devices
