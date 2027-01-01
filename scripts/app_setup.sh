#!/usr/bin/env bash
set -euo pipefail

usage() {
  printf 'usage: app_setup.sh [base|android|linux|all] (default: all)\n' >&2
  exit 1
}

target=all
case "$#" in
  0) ;;
  1)
    case "$1" in
      base|android|linux|all) target="$1" ;;
      *) usage ;;
    esac
    ;;
  *) usage ;;
esac

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "${script_dir}/lib.sh"

host_os="$(uname -s)"
host_arch="$(uname -m)"
if [ "${host_os}" != "Linux" ]; then
  printf 'error: Linux host is required\n' >&2
  exit 1
fi

go_arch="$(dlbits_normalize_arch "${host_arch}")"

want_android=false
want_linux=false
case "${target}" in
  android|all) want_android=true ;;
esac
case "${target}" in
  linux|all) want_linux=true ;;
esac

want_flutter=false
if [ "${want_android}" = true ] || [ "${want_linux}" = true ]; then
  want_flutter=true
fi
if [ "${want_android}" = true ] && [ "${go_arch}" != "amd64" ]; then
  printf 'error: Linux x86_64 host is required for %s setup\n' "${target}" >&2
  exit 1
fi

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
deps_file="${root}/deps.json"
apt_updated=false
apt_install() {
  if [ "${apt_updated}" = false ]; then
    sudo apt-get update
    apt_updated=true
  fi
  sudo DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends "$@"
}

tmp_dirs=()
cleanup_tmp() {
  local d
  for d in "${tmp_dirs[@]}"; do
    [ -n "${d}" ] && rm -rf "${d}"
  done
}
trap cleanup_tmp EXIT

make_tmp_dir() {
  local d
  d="$(mktemp -d)"
  tmp_dirs+=("${d}")
  printf '%s' "${d}"
}

if ! command -v jq >/dev/null 2>&1; then
  apt_install jq
fi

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
  apt_install "${missing[@]}"
fi

ytdlp_release_base_url="$(dlbits_read_dep '.toolchains.ytdlp_release_base_url')"
case "${go_arch}" in
  amd64) ytdlp_asset="yt-dlp_linux" ;;
  arm64) ytdlp_asset="yt-dlp_linux_aarch64" ;;
esac
tmp="$(make_tmp_dir)"
dlbits_curl "${ytdlp_release_base_url}/${ytdlp_asset}" "${tmp}/yt-dlp"
chmod 0755 "${tmp}/yt-dlp"
"${tmp}/yt-dlp" --version >/dev/null
sudo install -m 0755 "${tmp}/yt-dlp" /usr/local/bin/yt-dlp

go_version="$(dlbits_read_dep '.toolchains.go')"
go_dl_base_url="$(dlbits_read_dep '.toolchains.go_dl_base_url')"
installed_go=""
if [ -x /usr/local/go/bin/go ]; then
  installed_go="$(/usr/local/go/bin/go version | awk '{print $3}')"
elif command -v go >/dev/null 2>&1; then
  installed_go="$(go version | awk '{print $3}')"
fi
if [ "${installed_go}" != "go${go_version}" ]; then
  tmp="$(make_tmp_dir)"
  go_tarball="go${go_version}.linux-${go_arch}.tar.gz"
  dlbits_curl "${go_dl_base_url}/${go_tarball}" "${tmp}/${go_tarball}"
  go_sha256="$(curl --proto '=https' --tlsv1.2 -fsSL "${go_dl_base_url}/${go_tarball}.sha256" | tr -d '[:space:]')"
  printf '%s  %s\n' "${go_sha256}" "${tmp}/${go_tarball}" | sha256sum -c -
  sudo rm -rf /usr/local/go
  sudo tar -C /usr/local -xzf "${tmp}/${go_tarball}"
fi

if [ -x /usr/local/go/bin/go ]; then
  sudo ln -sf /usr/local/go/bin/go /usr/local/go/bin/gofmt /usr/local/bin/
fi

go_bin="$(go env GOPATH)/bin"
export PATH="${PATH}:${go_bin}"

bashrc="${HOME}/.bashrc"
bashrc_lines=("export PATH=\"\$PATH:${go_bin}\"")
profile_lines=("export PATH=\"\$PATH:${go_bin}\"")

if [ "${want_flutter}" = true ]; then
  sdk_dirs=(/opt/flutter)
  if [ "${want_android}" = true ]; then
    sdk_dirs+=(/opt/android-sdk)
  fi
  sudo install -d -o "$(id -u)" -g "$(id -g)" "${sdk_dirs[@]}"

  if [ "${want_android}" = true ]; then
    export ANDROID_HOME=/opt/android-sdk
    export PATH="${PATH}:/opt/flutter/bin:/opt/android-sdk/cmdline-tools/latest/bin"
  else
    export PATH="${PATH}:/opt/flutter/bin"
  fi

  flutter_version="$(dlbits_read_dep '.toolchains.flutter')"
  flutter_channel="$(dlbits_read_dep '.toolchains.flutter_channel')"
  if [ "${go_arch}" = "amd64" ]; then
    flutter_release_base_url="$(dlbits_read_dep '.toolchains.flutter_release_base_url')"
    flutter_linux_amd64_sha256="$(dlbits_read_dep '.toolchains.flutter_linux_amd64_sha256')"
    installed_flutter=""
    if [ -f /opt/flutter/bin/cache/flutter.version.json ]; then
      installed_flutter="$(jq -r '.frameworkVersion // empty' /opt/flutter/bin/cache/flutter.version.json 2>/dev/null || true)"
    fi
    if [ -z "${installed_flutter}" ] && [ -f /opt/flutter/version ]; then
      installed_flutter="$(tr -d '[:space:]' < /opt/flutter/version)"
    fi
    if [ -z "${installed_flutter}" ] && [ -d /opt/flutter/.git ]; then
      installed_flutter="$(git -C /opt/flutter describe --tags --exact-match HEAD 2>/dev/null || true)"
    fi
    if [ ! -x /opt/flutter/bin/flutter ] || [ "${installed_flutter}" != "${flutter_version}" ]; then
      tmp="$(make_tmp_dir)"
      flutter_tarball="flutter_linux_${flutter_version}-${flutter_channel}.tar.xz"
      dlbits_curl "${flutter_release_base_url}/${flutter_channel}/linux/${flutter_tarball}" "${tmp}/${flutter_tarball}"
      printf '%s  %s\n' "${flutter_linux_amd64_sha256}" "${tmp}/${flutter_tarball}" | sha256sum -c -
      find /opt/flutter -mindepth 1 -maxdepth 1 -exec rm -rf {} +
      tar -C /opt/flutter --strip-components=1 -xJf "${tmp}/${flutter_tarball}"
    fi
  else
    flutter_git_url="$(dlbits_read_dep '.toolchains.flutter_git_url')"
    if [ ! -x /opt/flutter/bin/flutter ]; then
      git clone --depth 1 -b "${flutter_version}" "${flutter_git_url}" /opt/flutter
    else
      installed_flutter="$(git -C /opt/flutter describe --tags --exact-match HEAD 2>/dev/null || true)"
      if [ "${installed_flutter}" != "${flutter_version}" ]; then
        git -C /opt/flutter fetch --depth 1 origin "refs/tags/${flutter_version}:refs/tags/${flutter_version}"
        git -C /opt/flutter checkout -q -f "${flutter_version}"
        rm -f /opt/flutter/bin/cache/flutter.version.json /opt/flutter/version
      fi
    fi
    git -C /opt/flutter checkout -q -B "${flutter_channel}"
    git -C /opt/flutter config remote.origin.fetch '+refs/heads/*:refs/remotes/origin/*'
    git -C /opt/flutter config "branch.${flutter_channel}.remote" origin
    git -C /opt/flutter config "branch.${flutter_channel}.merge" "refs/heads/${flutter_channel}"
    git -C /opt/flutter update-ref "refs/remotes/origin/${flutter_channel}" HEAD
    if grep -q '"channel": "\[user-branch\]"' /opt/flutter/bin/cache/flutter.version.json 2>/dev/null; then
      rm -f /opt/flutter/bin/cache/flutter.version.json /opt/flutter/version
    fi
  fi

  if [ -x /opt/flutter/bin/flutter ]; then
    sudo ln -sf /opt/flutter/bin/flutter /opt/flutter/bin/dart /usr/local/bin/
  fi

  flutter --no-version-check config --no-analytics

  if [ "${want_android}" = true ]; then
    flutter --no-version-check config --android-sdk /opt/android-sdk
  fi

  precache_flags=()
  if [ "${want_android}" = true ]; then
    precache_flags+=(--android)
  fi
  if [ "${want_linux}" = true ]; then
    precache_flags+=(--linux)
  fi
  flutter --no-version-check precache "${precache_flags[@]}" &
  precache_pid=$!

  if [ "${want_android}" = true ]; then
    cmdline_rev="$(dlbits_read_dep '.toolchains.android_cmdline_tools_revision')"
    cmdline_url="$(dlbits_read_dep '.toolchains.android_cmdline_tools_url')"
    cmdline_sha256="$(dlbits_read_dep '.toolchains.android_cmdline_tools_sha256')"
    android_platform="$(dlbits_read_dep '.toolchains.android_platform')"
    android_build_tools="$(dlbits_read_dep '.toolchains.android_build_tools')"
    android_ndk="$(dlbits_read_dep_opt '.toolchains.android_ndk')"
    sdkmanager_bin=/opt/android-sdk/cmdline-tools/latest/bin/sdkmanager
    if ! grep -q "^Pkg.Revision=${cmdline_rev}\$" /opt/android-sdk/cmdline-tools/latest/source.properties 2>/dev/null; then
      tmp="$(make_tmp_dir)"
      dlbits_curl "${cmdline_url}" "${tmp}/cmdline-tools.zip"
      printf '%s  %s\n' "${cmdline_sha256}" "${tmp}/cmdline-tools.zip" | sha256sum -c -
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
    if [ -n "${android_ndk}" ] && [ ! -d "/opt/android-sdk/ndk/${android_ndk}" ]; then
      sdk_packages+=("ndk;${android_ndk}")
    fi
    if [ "${#sdk_packages[@]}" -gt 0 ]; then
      "${sdkmanager_bin}" --sdk_root=/opt/android-sdk "${sdk_packages[@]}"
    fi
  fi

  wait "${precache_pid}"

  bashrc_lines+=('export PATH="$PATH:/opt/flutter/bin"')
  profile_lines+=('export PATH="$PATH:/opt/flutter/bin"')
  if [ "${want_android}" = true ]; then
    bashrc_lines+=(
      'export ANDROID_HOME=/opt/android-sdk'
      'export PATH="$PATH:/opt/android-sdk/cmdline-tools/latest/bin"'
    )
    profile_lines+=(
      'export ANDROID_HOME=/opt/android-sdk'
      'export PATH="$PATH:/opt/android-sdk/cmdline-tools/latest/bin"'
    )
  fi
fi

if [ -d /etc/profile.d ]; then
  printf '%s\n' "${profile_lines[@]}" | sudo tee /etc/profile.d/dlbits-dev.sh >/dev/null
  sudo chmod 0644 /etc/profile.d/dlbits-dev.sh
fi

for line in "${bashrc_lines[@]}"; do
  if ! grep -qxF "${line}" "${bashrc}" 2>/dev/null; then
    printf '%s\n' "${line}" >> "${bashrc}"
  fi
done

go version

if [ "${want_flutter}" = true ]; then
  flutter --no-version-check doctor || true
fi

if [ "${target}" = "base" ]; then
  printf 'Ready. Run: make tui\n'
fi
if [ "${want_android}" = true ]; then
  printf 'Ready. Run: make bootstrap && make gui PLATFORM=android ARCH=arm64\n'
fi
if [ "${want_linux}" = true ]; then
  printf 'Ready. Run: make bootstrap && make gui PLATFORM=linux ARCH=amd64\n'
fi
