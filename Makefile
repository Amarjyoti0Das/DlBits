SHELL := bash

HAS_JQ := $(shell command -v jq >/dev/null 2>&1 && echo 1)
READ_DEP = $(if $(HAS_JQ),$(shell jq -r '$(1)' deps.json),$(2))

APP_NAME ?= $(call READ_DEP,.app.name,DlBits)
APP_BINARY ?= $(call READ_DEP,.app.binary,dlbits)
APP_ALIAS ?= $(call READ_DEP,.app.alias,dlb)
VERSION ?= $(call READ_DEP,.app.version,0.1.0)
BUILD_NAME ?= $(VERSION)
BUILD_NUMBER ?= $(call READ_DEP,.app.build_number,1)
OUT_DIR ?= bin
GOOS := $(if $(GOOS),$(GOOS),$(shell command -v go >/dev/null 2>&1 && go env GOOS))
GOARCH := $(if $(GOARCH),$(GOARCH),$(shell command -v go >/dev/null 2>&1 && go env GOARCH))
EXE := $(if $(filter windows,$(GOOS)),.exe,)
GO_BUILD_FLAGS := -trimpath -ldflags "-s -w -X main.version=$(VERSION)"
PLATFORM ?=
ARCH ?=
INSTALL_DIR ?=

.PHONY: default help tui tui-all run test install uninstall gui gui-linux gui-windows gui-android gui-android-arm64 gui-android-amd64 setup bootstrap doctor gen-api check verify check-all clean clean-flutter clean-all

default: tui

PUB_GET_IF_STALE := bash -c 'source scripts/lib.sh && dlbits_flutter_pub_get flutter'
define WRITE_ALIAS
	if [ "$(GOOS)" = "windows" ]; then \
	  printf '@"%%~dp0$(APP_BINARY).exe" %%*\r\n' > "$(1)/$(APP_ALIAS).cmd"; \
	else \
	  ln -sf $(APP_BINARY) "$(1)/$(APP_ALIAS)"; \
	fi
endef

define RESOLVE_INSTALL_DIR
	dest="$(INSTALL_DIR)"; \
	if [ -z "$$dest" ]; then dest="$$(go env GOBIN)"; fi; \
	if [ -z "$$dest" ]; then \
	  if [ "$(GOOS)" = "windows" ]; then \
	    dest="$$(go env GOPATH)/bin"; \
	  else \
	    dest="$$HOME/.local/bin"; \
	  fi; \
	fi
endef

help:
	@printf 'Targets:\n'
	@printf '  tui                Build TUI into %s/tui/<GOOS>/<GOARCH>/ (default)\n' "$(OUT_DIR)"
	@printf '  tui-all            Build TUI for linux/amd64, darwin/arm64, windows/amd64\n'
	@printf '  run                Run %s directly from source\n' "$(APP_BINARY)"
	@printf '  test               Run go test -race ./...\n'
	@printf '  install            Build and install %s and %s (INSTALL_DIR, GOBIN, or ~/.local/bin)\n' "$(APP_BINARY)" "$(APP_ALIAS)"
	@printf '  uninstall          Remove %s and %s from install directory\n' "$(APP_BINARY)" "$(APP_ALIAS)"
	@printf '  gui                Build release GUI (auto-detects host PLATFORM and ARCH)\n'
	@printf '  gui-linux          Build Linux amd64 AppImage\n'
	@printf '  gui-windows        Build Windows amd64 release bundle\n'
	@printf '  gui-android        Build Android APK (default ARCH=arm64)\n'
	@printf '  gui-android-arm64  Build Android arm64 APK\n'
	@printf '  gui-android-amd64  Build Android amd64 APK\n'
	@printf '  setup              Install missing dependencies (PLATFORM=<base|android|linux|all>)\n'
	@printf '  bootstrap          Generate missing flutter/<platform> projects\n'
	@printf '  doctor             Check installed toolchains and versions against deps.json\n'
	@printf '  gen-api            Regenerate Go and Dart protocol files from openapi.json\n'
	@printf '  check              Run flutter pub get, analyze, and test\n'
	@printf '  verify             Run gofmt and ./scripts/verify.sh\n'
	@printf '  check-all          Run verify and check\n'
	@printf '  clean              Remove %s/\n' "$(OUT_DIR)"
	@printf '  clean-flutter      Remove generated Flutter files under flutter/\n'
	@printf '  clean-all          Run clean and clean-flutter\n'

tui:
	@out="$(OUT_DIR)/tui/$(GOOS)/$(GOARCH)"; \
	mkdir -p "$$out"; \
	CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) go build $(GO_BUILD_FLAGS) -o "$$out/$(APP_BINARY)$(EXE)" ./entry/$(APP_BINARY); \
	$(call WRITE_ALIAS,$$out); \
	printf 'Built TUI: %s\n' "$$out"

tui-all:
	@set -eu; \
	for target in linux/amd64 darwin/arm64 windows/amd64; do \
	  $(MAKE) --no-print-directory tui GOOS="$${target%/*}" GOARCH="$${target#*/}" VERSION="$(VERSION)" OUT_DIR="$(OUT_DIR)"; \
	done

run:
	go run ./entry/$(APP_BINARY)

test:
	go test -race ./...

install:
	@set -eu; \
	$(RESOLVE_INSTALL_DIR); \
	mkdir -p "$$dest"; \
	CGO_ENABLED=0 go build $(GO_BUILD_FLAGS) -o "$$dest/$(APP_BINARY)$(EXE)" ./entry/$(APP_BINARY); \
	$(call WRITE_ALIAS,$$dest); \
	printf 'Installed TUI: %s/%s%s (alias: %s)\n' "$$dest" "$(APP_BINARY)" "$(EXE)" "$(APP_ALIAS)"; \
	case ":$$PATH:" in \
	  *":$$dest:"*) ;; \
	  *) printf 'Warning: %s is not in PATH (add: export PATH="%s:$$PATH")\n' "$$dest" "$$dest" ;; \
	esac

uninstall:
	@set -eu; \
	$(RESOLVE_INSTALL_DIR); \
	rm -f "$$dest/$(APP_BINARY)$(EXE)" "$$dest/$(APP_ALIAS)" "$$dest/$(APP_ALIAS).cmd"; \
	printf 'Uninstalled TUI from: %s\n' "$$dest"

gui:
	@PLATFORM="$(PLATFORM)" ARCH="$(ARCH)" BUILD_NAME="$(BUILD_NAME)" BUILD_NUMBER="$(BUILD_NUMBER)" OUT_DIR="$(OUT_DIR)" ./scripts/build_gui.sh

gui-linux:
	@$(MAKE) --no-print-directory gui PLATFORM=linux ARCH=amd64

gui-windows:
	@$(MAKE) --no-print-directory gui PLATFORM=windows ARCH=amd64

gui-android:
	@$(MAKE) --no-print-directory gui PLATFORM=android ARCH=$(or $(ARCH),arm64)

gui-android-arm64:
	@$(MAKE) --no-print-directory gui PLATFORM=android ARCH=arm64

gui-android-amd64:
	@$(MAKE) --no-print-directory gui PLATFORM=android ARCH=amd64

setup:
	./scripts/app_setup.sh "$(if $(PLATFORM),$(PLATFORM),all)"

bootstrap:
	./scripts/app_bootstrap.sh "$(if $(PLATFORM),$(PLATFORM),all)"

doctor:
	./scripts/doctor.sh

gen-api:
	go run ./entry/apigen

check:
	$(PUB_GET_IF_STALE) && cd flutter && flutter analyze --no-pub && flutter test --no-pub

verify:
	gofmt -w . && ./scripts/verify.sh

check-all: verify check

clean:
	rm -rf "$(OUT_DIR)"

clean-flutter:
	rm -rf flutter/.dart_tool flutter/build flutter/pubspec.lock flutter/android flutter/linux flutter/windows

clean-all: clean clean-flutter
