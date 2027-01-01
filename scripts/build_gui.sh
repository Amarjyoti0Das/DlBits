#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "${script_dir}/lib.sh"

app_binary="$(dlbits_read_dep '.app.binary')"
app_alias="$(dlbits_read_dep '.app.alias')"
default_version="$(dlbits_read_dep '.app.version')"
default_build_number="$(dlbits_read_dep '.app.build_number')"

PLATFORM="${PLATFORM:-}"
ARCH="${ARCH:-}"
BUILD_NAME="${BUILD_NAME:-${default_version}}"
BUILD_NUMBER="${BUILD_NUMBER:-${default_build_number}}"
OUT_DIR="${OUT_DIR:-bin}"

cd "${dlbits_root}"

host_os="$(uname -s)"
host_arch="$(uname -m)"
case "${host_os}" in
  MINGW*|MSYS*|CYGWIN*)
    win_arch="${PROCESSOR_ARCHITEW6432:-}"
    if [ -z "${win_arch}" ] && command -v reg >/dev/null 2>&1; then
      win_arch="$(MSYS_NO_PATHCONV=1 reg query 'HKLM\SYSTEM\CurrentControlSet\Control\Session Manager\Environment' /v PROCESSOR_ARCHITECTURE 2>/dev/null | awk '/PROCESSOR_ARCHITECTURE/ {print $NF}' | tr -d '\r')"
    fi
    if [ -z "${win_arch}" ]; then
      win_arch="${PROCESSOR_ARCHITECTURE:-}"
    fi
    if [ -n "${win_arch}" ]; then
      host_arch="${win_arch}"
    fi
    ;;
esac

host_arch="$(dlbits_normalize_arch "${host_arch}")"

platform="${PLATFORM}"
if [ -z "${platform}" ]; then
  case "${host_os}" in
    Linux*) platform=linux ;;
    MINGW*|MSYS*|CYGWIN*) platform=windows ;;
    *)
      printf 'usage: make gui [PLATFORM=<linux|windows|android>] [ARCH=<amd64|arm64>]\n' >&2
      exit 1
      ;;
  esac
fi

arch="${ARCH}"
if [ -z "${arch}" ]; then
  if [ "${platform}" = "android" ]; then
    arch=arm64
  else
    arch=amd64
  fi
fi

case "${platform}:${arch}" in
  linux:amd64|windows:amd64|android:arm64|android:amd64) ;;
  *)
    printf 'usage: make gui [PLATFORM=<linux|windows> ARCH=amd64 | PLATFORM=android ARCH=<arm64|amd64>]\n' >&2
    exit 1
    ;;
esac

case "${platform}" in
  linux)
    case "${host_os}" in
      Linux*) ;;
      *)
        printf 'make gui PLATFORM=linux requires a Linux host\n' >&2
        exit 1
        ;;
    esac
    if [ "${host_arch}" != "${arch}" ]; then
      printf 'make gui PLATFORM=linux ARCH=%s requires a matching Linux host (found %s)\n' "${arch}" "${host_arch}" >&2
      exit 1
    fi
    ;;
  windows)
    case "${host_os}" in
      MINGW*|MSYS*|CYGWIN*) ;;
      *)
        printf 'make gui PLATFORM=windows requires a Windows host\n' >&2
        exit 1
        ;;
    esac
    if [ "${host_arch}" != "${arch}" ]; then
      printf 'make gui PLATFORM=windows ARCH=%s requires a matching Windows host (found %s)\n' "${arch}" "${host_arch}" >&2
      exit 1
    fi
    ;;
esac

if [ ! -d "flutter/${platform}" ]; then
  ./scripts/app_bootstrap.sh "${platform}"
fi

if [ "${platform}" = "android" ]; then
  ./scripts/build_android_daemon.sh "${arch}" "${BUILD_NAME}"
  ./scripts/build_android_qjs.sh "${arch}"
  ./scripts/bundle_android_ytdlp.sh
fi

dlbits_flutter_pub_get flutter
(
  cd flutter
  case "${platform}:${arch}" in
    linux:amd64)
      flutter build linux --release --no-pub --target-platform linux-x64 --build-name "${BUILD_NAME}" --build-number "${BUILD_NUMBER}"
      ;;
    windows:amd64)
      flutter build windows --release --no-pub --build-name "${BUILD_NAME}" --build-number "${BUILD_NUMBER}"
      ;;
    android:arm64)
      flutter build apk --release --no-pub --target-platform android-arm64 --build-name "${BUILD_NAME}" --build-number "${BUILD_NUMBER}"
      ;;
    android:amd64)
      flutter build apk --release --no-pub --target-platform android-x64 --build-name "${BUILD_NAME}" --build-number "${BUILD_NUMBER}"
      ;;
  esac
)

case "${platform}:${arch}" in
  linux:*)
    make --no-print-directory tui GOOS=linux GOARCH="${arch}" VERSION="${BUILD_NAME}" OUT_DIR="${OUT_DIR}"
    appimage="flutter/build/linux/x64/release/${app_binary}-gui_${BUILD_NAME}_linux_${arch}.AppImage"
    ./scripts/package_linux_appimage.sh "${arch}" "${BUILD_NAME}" "${appimage}" "${OUT_DIR}/tui/linux/${arch}"
    printf 'Built GUI: %s\n' "${appimage}"
    ;;
  windows:*)
    win_dir="${arch}"
    if [ "${arch}" = "amd64" ]; then
      win_dir="x64"
    fi
    make --no-print-directory tui GOOS=windows GOARCH="${arch}" VERSION="${BUILD_NAME}" OUT_DIR="${OUT_DIR}"
    mkdir -p "flutter/build/windows/${win_dir}/runner/Release/bin"
    cp "${OUT_DIR}/tui/windows/${arch}/${app_binary}.exe" "${OUT_DIR}/tui/windows/${arch}/${app_alias}.cmd" "flutter/build/windows/${win_dir}/runner/Release/bin/"
    printf 'Built GUI: %s\n' "flutter/build/windows/${win_dir}/runner/Release"
    ;;
  android:*)
    printf 'Built GUI: %s\n' "flutter/build/app/outputs/flutter-apk/app-release.apk"
    ;;
esac
