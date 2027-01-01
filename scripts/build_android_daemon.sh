#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "${script_dir}/lib.sh"

root="${dlbits_root}"
deps_file="${dlbits_deps_file}"
app_binary="$(dlbits_read_dep '.app.binary')"
arch="${1:-arm64}"
version="${2:-$(dlbits_read_dep '.app.version')}"
ndk_api="$(dlbits_read_dep '.toolchains.android_ndk_api')"

abi="$(dlbits_android_abi "${arch}")"
case "${arch}" in
  arm64)
    goarch="arm64"
    clang_prefix="aarch64-linux-android${ndk_api}-clang"
    ;;
  amd64)
    goarch="amd64"
    clang_prefix="x86_64-linux-android${ndk_api}-clang"
    ;;
esac

ndk_dir="$(dlbits_resolve_android_ndk)"
host_tag="$(dlbits_android_ndk_host_tag "${ndk_dir}")"

cc="${ndk_dir}/toolchains/llvm/prebuilt/${host_tag}/bin/${clang_prefix}"
if [ ! -x "${cc}" ]; then
  printf 'error: NDK compiler not found: %s\n' "${cc}" >&2
  exit 1
fi

out_dir="${root}/flutter/android/app/src/main/jniLibs/${abi}"
out_bin="${out_dir}/lib${app_binary}.so"
out_ver="${out_dir}/.lib${app_binary}.version"
mkdir -p "${out_dir}"

if [ -x "${out_bin}" ] && [ -f "${out_ver}" ] && [ "$(cat "${out_ver}")" = "${version}" ] && [ "${FORCE_GO_REBUILD:-0}" != "1" ]; then
  if [ -z "$(find "${root}/entry" "${root}/internal" "${root}/go.mod" "${root}/go.sum" "${deps_file}" -type f -newer "${out_bin}" -print -quit 2>/dev/null)" ]; then
    printf 'lib%s.so (%s) is up to date; skipping Go rebuild.\n' "${app_binary}" "${abi}"
    exit 0
  fi
fi

cd "${root}"
CC="${cc}" CGO_ENABLED=1 GOOS=android GOARCH="${goarch}" \
  go build -trimpath -ldflags "-s -w -X main.version=${version}" \
  -o "${out_bin}" "./entry/${app_binary}"
chmod 0755 "${out_bin}"
printf '%s\n' "${version}" > "${out_ver}"
