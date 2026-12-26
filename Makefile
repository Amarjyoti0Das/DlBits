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

.PHONY: default tui tui-all gui setup install gen lint check verify clean

default: tui

tui:
	@set -eu; \
	out="$(OUT_DIR)/tui/$(GOOS)/$(GOARCH)"; \
	mkdir -p "$$out"; \
	CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) go build -trimpath -ldflags "-s -w -X main.version=$(VERSION)" -o "$$out/dlbits$(EXE)" ./cmd/dlbits; \
	if [ "$(GOOS)" = "windows" ]; then \
	  cp "$$out/dlbits.exe" "$$out/dlb.exe"; \
	else \
	  ln -sf dlbits "$$out/dlb"; \
	fi; \
	printf 'Built TUI: %s\n' "$$out"

tui-all:
	@set -eu; \
	for target in linux/amd64 darwin/arm64 windows/amd64; do \
	  $(MAKE) --no-print-directory tui GOOS="$${target%/*}" GOARCH="$${target#*/}" VERSION="$(VERSION)" OUT_DIR="$(OUT_DIR)"; \
	done

gui:
	@set -eu; \
	case "$(PLATFORM):$(ARCH)" in \
	  linux:amd64|windows:amd64|android:arm64) ;; \
	  *) printf 'usage: make gui PLATFORM=<linux|windows|android> ARCH=<amd64|arm64>\n' >&2; exit 1 ;; \
	esac; \
	if [ "$(PLATFORM)" = "android" ]; then ./scripts/build_android_daemon.sh "$(ARCH)" "$(BUILD_NAME)"; fi; \
	( cd app && flutter pub get && \
	  case "$(PLATFORM):$(ARCH)" in \
	    linux:amd64) flutter build linux --release --no-pub --target-platform linux-x64 --build-name "$(BUILD_NAME)" --build-number "$(BUILD_NUMBER)" ;; \
	    windows:amd64) flutter build windows --release --no-pub --build-name "$(BUILD_NAME)" --build-number "$(BUILD_NUMBER)" ;; \
	    android:arm64) flutter build apk --release --no-pub --target-platform android-arm64 --build-name "$(BUILD_NAME)" --build-number "$(BUILD_NUMBER)" ;; \
	  esac \
	); \
	out="$(OUT_DIR)/gui/$(PLATFORM)/$(ARCH)"; \
	rm -rf "$$out"; \
	mkdir -p "$$out"; \
	case "$(PLATFORM):$(ARCH)" in \
	  linux:amd64) \
	    $(MAKE) --no-print-directory tui GOOS=linux GOARCH=amd64 VERSION="$(BUILD_NAME)" OUT_DIR="$(OUT_DIR)"; \
	    mkdir -p "$$out/bin"; \
	    cp "$(OUT_DIR)/tui/linux/amd64/dlbits" "$$out/bin/dlbits"; \
	    ln -sf dlbits "$$out/bin/dlb"; \
	    ./scripts/package_linux_appimage.sh amd64 "$(BUILD_NAME)" "$$out/dlbits-gui_$(BUILD_NAME)_linux_amd64.AppImage" "$$out/bin" ;; \
	  windows:amd64) \
	    $(MAKE) --no-print-directory tui GOOS=windows GOARCH=amd64 VERSION="$(BUILD_NAME)" OUT_DIR="$(OUT_DIR)"; \
	    cp -a "app/build/windows/x64/runner/Release/." "$$out/"; \
	    mkdir -p "$$out/bin"; \
	    cp "$(OUT_DIR)/tui/windows/amd64/dlbits.exe" "$$out/bin/dlbits.exe"; \
	    cp "$(OUT_DIR)/tui/windows/amd64/dlb.exe" "$$out/bin/dlb.exe" ;; \
	  android:arm64) \
	    cp app/build/app/outputs/flutter-apk/app-release.apk "$$out/dlbits-gui_$(BUILD_NAME)_android_arm64.apk" ;; \
	esac; \
	printf 'Built GUI: %s\n' "$$out"

setup:
	./scripts/app_setup.sh "$(if $(PLATFORM),$(PLATFORM),all)"

install:
	CGO_ENABLED=0 go install -trimpath -ldflags "-s -w -X main.version=$(VERSION)" ./cmd/dlbits
	ln -sf dlbits "$$(go env GOPATH)/bin/dlb"

gen:
	go run ./cmd/genapi

lint:
	golangci-lint run ./...

check:
	cd app && flutter pub get && flutter analyze --no-pub && flutter test --no-pub

verify:
	gofmt -w . && ./scripts/verify.sh

clean:
	rm -rf "$(OUT_DIR)"
