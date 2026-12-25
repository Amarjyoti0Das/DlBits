SHELL := bash

VERSION ?= $(shell jq -r '.app.version' deps.json)
BUILD_NAME ?= $(VERSION)
BUILD_NUMBER ?= $(shell jq -r '.app.build_number' deps.json)
OUT_DIR ?= dist
GOOS := $(if $(GOOS),$(GOOS),$(shell go env GOOS))
GOARCH := $(if $(GOARCH),$(GOARCH),$(shell go env GOARCH))
EXE := $(if $(filter windows,$(GOOS)),.exe,)
PLATFORM ?=
ARCH ?=

.PHONY: default tui tui-all install gui setup bootstrap check verify clean

default: tui

PUB_GET_IF_STALE := if [ ! -f .dart_tool/package_config.json ] || [ pubspec.yaml -nt .dart_tool/package_config.json ]; then flutter pub get; fi

tui:
	@out="$(OUT_DIR)/tui/$(GOOS)/$(GOARCH)"; \
	mkdir -p "$$out"; \
	CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) go build -trimpath -ldflags "-s -w -X main.version=$(VERSION)" -o "$$out/dlbits$(EXE)" ./cmd/dlbits; \
	CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) go build -trimpath -ldflags "-s -w -X main.version=$(VERSION)" -o "$$out/dlb$(EXE)" ./cmd/dlb; \
	printf 'Built TUI: %s\n' "$$out"

tui-all:
	@set -eu; \
	for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64; do \
	  $(MAKE) --no-print-directory tui GOOS="$${target%/*}" GOARCH="$${target#*/}" VERSION="$(VERSION)" OUT_DIR="$(OUT_DIR)"; \
	done

install:
	CGO_ENABLED=0 go install -trimpath -ldflags "-s -w -X main.version=$(VERSION)" ./cmd/dlbits ./cmd/dlb

gui:
	@set -eu; \
	case "$(PLATFORM):$(ARCH)" in \
	  linux:amd64|linux:arm64|windows:amd64|windows:arm64|android:arm64|android:amd64) ;; \
	  *) printf 'usage: make gui PLATFORM=<linux|windows|android> ARCH=<amd64|arm64>\n' >&2; exit 1 ;; \
	esac; \
	host_os="$$(uname -s)"; \
	host_arch="$$(uname -m)"; \
	case "$$host_os" in \
	  MINGW*|MSYS*|CYGWIN*) \
	    win_arch="$${PROCESSOR_ARCHITEW6432:-}"; \
	    if [ -z "$$win_arch" ] && command -v reg >/dev/null 2>&1; then \
	      win_arch="$$(MSYS_NO_PATHCONV=1 reg query 'HKLM\SYSTEM\CurrentControlSet\Control\Session Manager\Environment' /v PROCESSOR_ARCHITECTURE 2>/dev/null | awk '/PROCESSOR_ARCHITECTURE/ {print $$NF}' | tr -d '\r')"; \
	    fi; \
	    if [ -z "$$win_arch" ]; then win_arch="$${PROCESSOR_ARCHITECTURE:-}"; fi; \
	    if [ -n "$$win_arch" ]; then host_arch="$$win_arch"; fi ;; \
	esac; \
	case "$$host_arch" in \
	  x86_64|amd64|AMD64) host_arch=amd64 ;; \
	  aarch64|arm64|ARM64) host_arch=arm64 ;; \
	  *) printf 'unsupported host architecture: %s\n' "$$host_arch" >&2; exit 1 ;; \
	esac; \
	case "$(PLATFORM)" in \
	  linux) \
	    case "$$host_os" in Linux*) ;; *) printf 'make gui PLATFORM=linux requires a Linux host\n' >&2; exit 1 ;; esac; \
	    if [ "$$host_arch" != "$(ARCH)" ]; then printf 'make gui PLATFORM=linux ARCH=%s requires a matching Linux host (found %s)\n' "$(ARCH)" "$$host_arch" >&2; exit 1; fi ;; \
	  windows) \
	    case "$$host_os" in MINGW*|MSYS*|CYGWIN*) ;; *) printf 'make gui PLATFORM=windows requires a Windows host\n' >&2; exit 1 ;; esac; \
	    if [ "$$host_arch" != "$(ARCH)" ]; then printf 'make gui PLATFORM=windows ARCH=%s requires a matching Windows host (found %s)\n' "$(ARCH)" "$$host_arch" >&2; exit 1; fi ;; \
	esac; \
	if [ ! -d "app/$(PLATFORM)" ]; then ./scripts/app_bootstrap.sh; fi; \
	if [ "$(PLATFORM)" = "android" ]; then ./scripts/build_android_daemon.sh "$(ARCH)" "$(BUILD_NAME)"; fi; \
	( cd app && $(PUB_GET_IF_STALE) && \
	  case "$(PLATFORM):$(ARCH)" in \
	    linux:amd64) flutter build linux --release --no-pub --target-platform linux-x64 --build-name "$(BUILD_NAME)" --build-number "$(BUILD_NUMBER)" ;; \
	    linux:arm64) flutter build linux --release --no-pub --target-platform linux-arm64 --build-name "$(BUILD_NAME)" --build-number "$(BUILD_NUMBER)" ;; \
	    windows:*) flutter build windows --release --no-pub --build-name "$(BUILD_NAME)" --build-number "$(BUILD_NUMBER)" ;; \
	    android:arm64) flutter build apk --release --no-pub --target-platform android-arm64 --build-name "$(BUILD_NAME)" --build-number "$(BUILD_NUMBER)" ;; \
	    android:amd64) flutter build apk --release --no-pub --target-platform android-x64 --build-name "$(BUILD_NAME)" --build-number "$(BUILD_NUMBER)" ;; \
	  esac \
	); \
	out="$(OUT_DIR)/gui/$(PLATFORM)/$(ARCH)"; \
	if [ -z "$(OUT_DIR)" ]; then printf 'OUT_DIR cannot be empty\n' >&2; exit 1; fi; \
	rm -rf "$$out"; \
	mkdir -p "$$out"; \
	case "$(PLATFORM):$(ARCH)" in \
	  linux:*) \
	    $(MAKE) --no-print-directory tui GOOS=linux GOARCH="$(ARCH)" VERSION="$(BUILD_NAME)" OUT_DIR="$(OUT_DIR)"; \
	    mkdir -p "$$out/bin"; \
	    cp "$(OUT_DIR)/tui/linux/$(ARCH)/dlbits" "$(OUT_DIR)/tui/linux/$(ARCH)/dlb" "$$out/bin/"; \
	    ./scripts/package_linux_appimage.sh "$(ARCH)" "$(BUILD_NAME)" "$$out/dlbits-gui_$(BUILD_NAME)_linux_$(ARCH).AppImage" "$$out/bin" ;; \
	  windows:*) \
	    win_dir="$(ARCH)"; if [ "$(ARCH)" = "amd64" ]; then win_dir="x64"; fi; \
	    $(MAKE) --no-print-directory tui GOOS=windows GOARCH="$(ARCH)" VERSION="$(BUILD_NAME)" OUT_DIR="$(OUT_DIR)"; \
	    cp -a "app/build/windows/$$win_dir/runner/Release/." "$$out/"; \
	    mkdir -p "$$out/bin"; \
	    cp "$(OUT_DIR)/tui/windows/$(ARCH)/dlbits.exe" "$(OUT_DIR)/tui/windows/$(ARCH)/dlb.exe" "$$out/bin/" ;; \
	  android:*) \
	    cp app/build/app/outputs/flutter-apk/app-release.apk "$$out/dlbits-gui_$(BUILD_NAME)_android_$(ARCH).apk" ;; \
	esac; \
	printf 'Built GUI: %s\n' "$$out"

setup:
	./scripts/app_setup.sh "$(if $(PLATFORM),$(PLATFORM),all)"

bootstrap:
	./scripts/app_bootstrap.sh

check:
	cd app && ( $(PUB_GET_IF_STALE) ) && flutter analyze --no-pub && flutter test --no-pub

verify:
	gofmt -w . && ./scripts/verify.sh

clean:
	rm -rf "$(OUT_DIR)"
