#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
root="$(cd "${script_dir}/.." && pwd)"

status=0

print_row() {
  local tool="$1"
  local state="$2"
  local detail="$3"
  printf '%-14s %-8s %s\n' "${tool}" "${state}" "${detail}"
}

if ! command -v jq >/dev/null 2>&1; then
  print_row "jq" "missing" "required (install with make setup)"
  exit 1
fi

source "${script_dir}/lib.sh"

jq_ver="$(jq --version 2>/dev/null || printf 'installed')"
print_row "jq" "ok" "${jq_ver}"

want_go="$(dlbits_read_dep '.toolchains.go')"
if command -v go >/dev/null 2>&1; then
  have_go="$(go version | awk '{print $3}')"
  if [ "${have_go}" = "go${want_go}" ]; then
    print_row "go" "ok" "${have_go}"
  else
    print_row "go" "warn" "${have_go} (pinned go${want_go})"
    status=1
  fi
else
  print_row "go" "missing" "required (pinned go${want_go})"
  status=1
fi

check_runtime() {
  local bin="$1"
  local label="$2"
  if command -v "${bin}" >/dev/null 2>&1; then
    print_row "${label}" "ok" "$(command -v "${bin}")"
  else
    print_row "${label}" "warn" "missing (runtime tool)"
  fi
}

check_runtime "aria2c" "aria2c"
check_runtime "yt-dlp" "yt-dlp"
check_runtime "ffmpeg" "ffmpeg"
check_runtime "qjs" "qjs"

want_flutter="$(dlbits_read_dep '.toolchains.flutter')"
if command -v flutter >/dev/null 2>&1; then
  have_flutter=""
  flutter_bin="$(command -v flutter)"
  flutter_root="$(cd "$(dirname "${flutter_bin}")/.." && pwd)"
  if [ -f "${flutter_root}/bin/cache/flutter.version.json" ]; then
    have_flutter="$(jq -r '.frameworkVersion // empty' "${flutter_root}/bin/cache/flutter.version.json" 2>/dev/null || true)"
  fi
  if [ -z "${have_flutter}" ] && [ -f "${flutter_root}/version" ]; then
    have_flutter="$(tr -d '[:space:]' < "${flutter_root}/version")"
  fi
  if [ "${have_flutter}" = "${want_flutter}" ]; then
    print_row "flutter" "ok" "${have_flutter}"
  elif [ -n "${have_flutter}" ]; then
    print_row "flutter" "warn" "${have_flutter} (pinned ${want_flutter})"
  else
    print_row "flutter" "ok" "${flutter_bin}"
  fi
else
  print_row "flutter" "missing" "optional (GUI; pinned ${want_flutter})"
fi

check_optional() {
  local bin="$1"
  local label="$2"
  local note="$3"
  if command -v "${bin}" >/dev/null 2>&1; then
    print_row "${label}" "ok" "$(command -v "${bin}")"
  else
    print_row "${label}" "missing" "optional (${note})"
  fi
}

check_optional "java" "java" "Android; pinned JDK $(dlbits_read_dep '.toolchains.java')"
check_optional "cmake" "cmake" "Linux/Android native builds"

sdk_root="${ANDROID_HOME:-/opt/android-sdk}"
want_ndk="$(dlbits_read_dep_opt '.toolchains.android_ndk')"
if [ -d "${sdk_root}" ]; then
  print_row "android-sdk" "ok" "${sdk_root}"
  if [ -n "${want_ndk}" ] && [ -d "${sdk_root}/ndk/${want_ndk}" ]; then
    print_row "android-ndk" "ok" "${want_ndk}"
  elif [ -d "${sdk_root}/ndk" ] && [ -n "$(ls -A "${sdk_root}/ndk" 2>/dev/null)" ]; then
    print_row "android-ndk" "warn" "present (pinned ${want_ndk})"
  else
    print_row "android-ndk" "missing" "optional (Android; pinned ${want_ndk})"
  fi
else
  print_row "android-sdk" "missing" "optional (Android)"
  print_row "android-ndk" "missing" "optional (Android; pinned ${want_ndk})"
fi

exit "${status}"
