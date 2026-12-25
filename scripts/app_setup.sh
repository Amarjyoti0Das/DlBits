#!/usr/bin/env bash
set -euo pipefail

usage() {
  printf 'usage: app_setup.sh [android|linux|all] (default: all)\n' >&2
  exit 1
}

target=all
case "$#" in
  0) ;;
  1)
    case "$1" in
      android|linux|all) target="$1" ;;
      *) usage ;;
    esac
    ;;
  *) usage ;;
esac

case "$(uname -s):$(uname -m)" in
  Linux:x86_64) ;;
  *)
    printf 'error: Linux x86_64 host is required\n' >&2
    exit 1
    ;;
esac

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
deps_file="${root}/deps.json"
if ! command -v jq >/dev/null 2>&1; then
  sudo apt-get update
  sudo DEBIAN_FRONTEND=noninteractive apt-get install -y jq
fi

sudo install -d -o "$(id -u)" -g "$(id -g)" /opt/flutter /opt/android-sdk

want_android=false
want_linux=false
case "${target}" in
  android|all) want_android=true ;;
esac
case "${target}" in
  linux|all) want_linux=true ;;
esac

mapfile -t packages < <(jq -r '.packages.apt_base[]' "${deps_file}")
if [ "${want_android}" = true ]; then
  mapfile -t apt_android < <(jq -r '.packages.apt_android[]' "${deps_file}")
  packages+=("${apt_android[@]}")
fi
if [ "${want_linux}" = true ]; then
  mapfile -t apt_linux < <(jq -r '.packages.apt_linux[]' "${deps_file}")
  packages+=("${apt_linux[@]}")
fi

missing=()
for pkg in "${packages[@]}"; do
  if ! dpkg -s "${pkg}" 2>/dev/null | grep -q '^Status: install ok installed$'; then
    missing+=("${pkg}")
  fi
done

if [ "${#missing[@]}" -gt 0 ]; then
  sudo apt-get update
  sudo DEBIAN_FRONTEND=noninteractive apt-get install -y "${missing[@]}"
fi

export ANDROID_HOME=/opt/android-sdk
export PATH="${PATH}:/opt/flutter/bin:/opt/android-sdk/cmdline-tools/latest/bin"

flutter_version="$(jq -r '.toolchains.flutter' "${deps_file}")"
if [ -z "${flutter_version}" ] || [ "${flutter_version}" = "null" ]; then
  printf 'error: could not read toolchains.flutter from deps.json\n' >&2
  exit 1
fi
if [ ! -x /opt/flutter/bin/flutter ]; then
  git clone --depth 1 -b "${flutter_version}" https://github.com/flutter/flutter.git /opt/flutter
fi
git -C /opt/flutter checkout -q -B stable
git -C /opt/flutter config remote.origin.fetch '+refs/heads/*:refs/remotes/origin/*'
git -C /opt/flutter config branch.stable.remote origin
git -C /opt/flutter config branch.stable.merge refs/heads/stable
git -C /opt/flutter update-ref refs/remotes/origin/stable HEAD
if grep -q '"channel": "\[user-branch\]"' /opt/flutter/bin/cache/flutter.version.json 2>/dev/null; then
  rm -f /opt/flutter/bin/cache/flutter.version.json /opt/flutter/version
fi

flutter config --no-analytics
flutter --disable-analytics

if [ "${want_android}" = true ]; then
  cmdline_rev="$(jq -r '.toolchains.android_cmdline_tools_revision' "${deps_file}")"
  cmdline_url="$(jq -r '.toolchains.android_cmdline_tools_url' "${deps_file}")"
  android_platform="$(jq -r '.toolchains.android_platform' "${deps_file}")"
  android_build_tools="$(jq -r '.toolchains.android_build_tools' "${deps_file}")"
  sdkmanager_bin=/opt/android-sdk/cmdline-tools/latest/bin/sdkmanager
  if ! grep -q "^Pkg.Revision=${cmdline_rev}\$" /opt/android-sdk/cmdline-tools/latest/source.properties 2>/dev/null; then
    tmp="$(mktemp -d)"
    trap 'rm -rf "${tmp}"' EXIT
    curl -fsSL "${cmdline_url}" -o "${tmp}/cmdline-tools.zip"
    unzip -q "${tmp}/cmdline-tools.zip" -d "${tmp}"
    rm -rf /opt/android-sdk/cmdline-tools/latest /opt/android-sdk/.sdk
    mkdir -p /opt/android-sdk/cmdline-tools
    mv "${tmp}/cmdline-tools" /opt/android-sdk/cmdline-tools/latest
  fi
  (yes || true) | "${sdkmanager_bin}" --licenses >/dev/null
  sdk_packages=()
  mapfile -t base_sdk_packages < <(jq -r '.packages.android_sdk[]' "${deps_file}")
  for sdk_pkg in "${base_sdk_packages[@]}"; do
    if [ ! -e "/opt/android-sdk/${sdk_pkg}" ]; then
      sdk_packages+=("${sdk_pkg}")
    fi
  done
  if [ ! -f "/opt/android-sdk/platforms/${android_platform}/android.jar" ]; then
    sdk_packages+=("platforms;${android_platform}")
  fi
  if [ ! -x "/opt/android-sdk/build-tools/${android_build_tools}/aapt2" ]; then
    sdk_packages+=("build-tools;${android_build_tools}")
  fi
  if [ "${#sdk_packages[@]}" -gt 0 ]; then
    "${sdkmanager_bin}" --sdk_root=/opt/android-sdk "${sdk_packages[@]}" >/dev/null
  fi
  flutter config --android-sdk /opt/android-sdk
fi

precache_flags=()
if [ "${want_android}" = true ]; then
  precache_flags+=(--android)
fi
if [ "${want_linux}" = true ]; then
  precache_flags+=(--linux)
fi
flutter precache "${precache_flags[@]}"

bashrc="${HOME}/.bashrc"
for line in \
  'export ANDROID_HOME=/opt/android-sdk' \
  'export PATH="$PATH:/opt/flutter/bin"' \
  'export PATH="$PATH:/opt/android-sdk/cmdline-tools/latest/bin"'
do
  if ! grep -qxF "${line}" "${bashrc}" 2>/dev/null; then
    printf '%s\n' "${line}" >> "${bashrc}"
  fi
done

flutter doctor

case "${target}" in
  android)
    printf 'source ~/.bashrc && make bootstrap && make gui PLATFORM=android ARCH=arm64\n'
    ;;
  linux)
    printf 'source ~/.bashrc && make bootstrap && make gui PLATFORM=linux ARCH=amd64\n'
    ;;
  all)
    printf 'source ~/.bashrc && make bootstrap && make gui PLATFORM=android ARCH=arm64\n'
    printf 'source ~/.bashrc && make bootstrap && make gui PLATFORM=linux ARCH=amd64\n'
    ;;
esac
