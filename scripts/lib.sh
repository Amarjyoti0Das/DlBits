#!/usr/bin/env bash

dlbits_lib_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
dlbits_root="$(cd "${dlbits_lib_dir}/.." && pwd)"
dlbits_deps_file="${dlbits_root}/deps.json"

dlbits_read_dep_opt() {
  local expr="$1"
  jq -r "(${expr}) // empty" "${dlbits_deps_file}"
}

dlbits_read_dep() {
  local expr="$1"
  local val
  val="$(jq -r "${expr}" "${dlbits_deps_file}")"
  if [ -z "${val}" ] || [ "${val}" = "null" ]; then
    printf 'error: could not read %s from deps.json\n' "${expr}" >&2
    exit 1
  fi
  printf '%s' "${val}"
}

dlbits_curl() {
  local url="$1"
  local out="$2"
  curl --proto '=https' --tlsv1.2 -fsSL --retry 3 "${url}" -o "${out}"
}

dlbits_flutter_pub_get() {
  local app_dir="${1:-${dlbits_root}/flutter}"
  (
    cd "${app_dir}"
    if [ ! -f .dart_tool/package_config.json ] || [ pubspec.yaml -nt .dart_tool/package_config.json ]; then
      flutter pub get
    fi
  )
}

dlbits_resolve_android_ndk() {
  local sdk_root="${ANDROID_HOME:-/opt/android-sdk}"
  local ndk_dir="${ANDROID_NDK_HOME:-}"

  if [ -z "${ndk_dir}" ] && [ -d "${sdk_root}/ndk" ]; then
    local pinned_ndk
    pinned_ndk="$(dlbits_read_dep_opt '.toolchains.android_ndk')"
    if [ -n "${pinned_ndk}" ] && [ -d "${sdk_root}/ndk/${pinned_ndk}" ]; then
      ndk_dir="${sdk_root}/ndk/${pinned_ndk}"
    else
      local ndk_ver
      ndk_ver="$(ls -1 "${sdk_root}/ndk" | sort -V | tail -n 1)"
      if [ -n "${ndk_ver}" ]; then
        ndk_dir="${sdk_root}/ndk/${ndk_ver}"
      fi
    fi
  fi

  if [ -z "${ndk_dir}" ] || [ ! -d "${ndk_dir}" ]; then
    printf 'error: Android NDK not found under %s/ndk (set ANDROID_NDK_HOME)\n' "${sdk_root}" >&2
    exit 1
  fi

  printf '%s' "${ndk_dir}"
}

dlbits_normalize_arch() {
  case "$1" in
    x86_64|amd64|AMD64) printf 'amd64' ;;
    aarch64|arm64|ARM64) printf 'arm64' ;;
    *)
      printf 'error: unsupported architecture: %s\n' "$1" >&2
      return 1
      ;;
  esac
}

dlbits_android_abi() {
  case "$1" in
    arm64) printf 'arm64-v8a' ;;
    amd64) printf 'x86_64' ;;
    *)
      printf 'error: unsupported Android arch: %s (expected arm64 or amd64)\n' "$1" >&2
      return 1
      ;;
  esac
}

dlbits_android_ndk_host_tag() {
  local ndk_dir="$1"
  case "$(uname -s):$(uname -m)" in
    Linux:x86_64) printf 'linux-x86_64' ;;
    Darwin:arm64) printf 'darwin-arm64' ;;
    Darwin:x86_64) printf 'darwin-x86_64' ;;
    *) basename "$(ls -d "${ndk_dir}/toolchains/llvm/prebuilt/"* | head -n 1)" ;;
  esac
}
