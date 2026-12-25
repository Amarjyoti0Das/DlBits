#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
deps_file="${root}/deps.json"
arch="${1:-arm64}"
version="${2:-$(jq -r '.app.version' "${deps_file}")}"
ndk_api="$(jq -r '.toolchains.android_ndk_api' "${deps_file}")"

case "${arch}" in
  arm64)
    goarch="arm64"
    abi="arm64-v8a"
    clang_prefix="aarch64-linux-android${ndk_api}-clang"
    ;;
  amd64)
    goarch="amd64"
    abi="x86_64"
    clang_prefix="x86_64-linux-android${ndk_api}-clang"
    ;;
  *)
    printf 'usage: build_android_daemon.sh <arm64|amd64> [version]\n' >&2
    exit 1
    ;;
esac

sdk_root="${ANDROID_HOME:-/opt/android-sdk}"
ndk_dir="${ANDROID_NDK_HOME:-}"

if [ -z "${ndk_dir}" ] && [ -d "${sdk_root}/ndk" ]; then
  pinned_ndk="$(jq -r '.toolchains.android_ndk // empty' "${deps_file}")"
  if [ -n "${pinned_ndk}" ] && [ -d "${sdk_root}/ndk/${pinned_ndk}" ]; then
    ndk_dir="${sdk_root}/ndk/${pinned_ndk}"
  else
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

case "$(uname -s):$(uname -m)" in
  Linux:x86_64) host_tag="linux-x86_64" ;;
  Darwin:arm64) host_tag="darwin-arm64" ;;
  Darwin:x86_64) host_tag="darwin-x86_64" ;;
  *)
    host_tag="$(basename "$(ls -d "${ndk_dir}/toolchains/llvm/prebuilt/"* | head -n 1)")"
    ;;
esac

cc="${ndk_dir}/toolchains/llvm/prebuilt/${host_tag}/bin/${clang_prefix}"
if [ ! -x "${cc}" ]; then
  printf 'error: NDK compiler not found: %s\n' "${cc}" >&2
  exit 1
fi

out_dir="${root}/app/android/app/src/main/jniLibs/${abi}"
out_bin="${out_dir}/libdlbits.so"
out_ver="${out_dir}/.libdlbits.version"
mkdir -p "${out_dir}"

if [ -x "${out_bin}" ] && [ -f "${out_ver}" ] && [ "$(cat "${out_ver}")" = "${version}" ] && [ "${FORCE_GO_REBUILD:-0}" != "1" ]; then
  if [ -z "$(find "${root}/cmd" "${root}/internal" "${root}/go.mod" "${root}/go.sum" "${deps_file}" -type f -newer "${out_bin}" -print -quit 2>/dev/null)" ]; then
    printf 'libdlbits.so (%s) is up to date; skipping Go rebuild.\n' "${abi}"
    exit 0
  fi
fi

cd "${root}"
CC="${cc}" CGO_ENABLED=1 GOOS=android GOARCH="${goarch}" \
  go build -trimpath -ldflags "-s -w -X main.version=${version}" \
  -o "${out_bin}" ./cmd/dlbits
chmod 0755 "${out_bin}"
printf '%s\n' "${version}" > "${out_ver}"
