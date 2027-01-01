#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "${script_dir}/lib.sh"

root="${dlbits_root}"
arch="${1:-arm64}"

abi="$(dlbits_android_abi "${arch}")"

qjs_version="$(dlbits_read_dep '.toolchains.quickjs_version')"
qjs_base_url="$(dlbits_read_dep '.toolchains.quickjs_source_base_url')"
qjs_sha256="$(dlbits_read_dep '.toolchains.quickjs_source_sha256')"
ndk_api="$(dlbits_read_dep '.toolchains.android_ndk_api')"

ndk_dir="$(dlbits_resolve_android_ndk)"

out_dir="${root}/flutter/android/app/src/main/jniLibs/${abi}"
out_bin="${out_dir}/libqjs.so"
out_ver="${out_dir}/.libqjs.version"
mkdir -p "${out_dir}"

if [ -x "${out_bin}" ] && [ -f "${out_ver}" ] && [ "$(cat "${out_ver}")" = "${qjs_version}" ] && [ "${FORCE_QJS_REBUILD:-0}" != "1" ]; then
  printf 'libqjs.so (%s) v%s is up to date; skipping QuickJS rebuild.\n' "${abi}" "${qjs_version}"
  exit 0
fi

work_dir="$(mktemp -d)"
trap 'rm -rf "${work_dir}"' EXIT

tarball="${work_dir}/quickjs-${qjs_version}.tar.gz"
src_dir="${work_dir}/src"
build_dir="${work_dir}/build"

dlbits_curl "${qjs_base_url}/v${qjs_version}.tar.gz" "${tarball}"
printf '%s  %s\n' "${qjs_sha256}" "${tarball}" | sha256sum -c -

mkdir -p "${src_dir}"
tar -xzf "${tarball}" -C "${src_dir}" --strip-components=1

cmake -S "${src_dir}" -B "${build_dir}" \
  -DCMAKE_TOOLCHAIN_FILE="${ndk_dir}/build/cmake/android.toolchain.cmake" \
  -DANDROID_ABI="${abi}" \
  -DANDROID_PLATFORM="android-${ndk_api}" \
  -DCMAKE_BUILD_TYPE=Release \
  -DBUILD_SHARED_LIBS=OFF

cmake --build "${build_dir}" --target qjs_exe --parallel

cp "${build_dir}/qjs" "${out_bin}"
chmod 0755 "${out_bin}"
printf '%s\n' "${qjs_version}" > "${out_ver}"
