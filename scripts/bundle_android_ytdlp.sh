#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "${script_dir}/lib.sh"

root="${dlbits_root}"
ytdlp_base_url="$(dlbits_read_dep '.toolchains.ytdlp_release_base_url')"
latest_url="https://github.com/yt-dlp/yt-dlp/releases/latest"

out_dir="${root}/flutter/android/app/src/main/assets/ytdlp"
out_bin="${out_dir}/yt-dlp"
out_ver="${out_dir}/version.txt"
mkdir -p "${out_dir}"

resolve_latest_tag() {
  local location
  location="$(curl --proto '=https' --tlsv1.2 -fsSI "${latest_url}" | awk 'tolower($1)=="location:"{print $2}' | tr -d '\r' | tail -n 1)"
  if [ -z "${location}" ]; then
    return 1
  fi
  case "${location}" in
    */tag/*) printf '%s' "${location##*/tag/}" ;;
    *) return 1 ;;
  esac
}

latest_tag="$(resolve_latest_tag || true)"
if [ -z "${latest_tag}" ]; then
  if [ -s "${out_bin}" ] && [ -s "${out_ver}" ]; then
    printf 'Warning: could not resolve latest yt-dlp tag; keeping bundled %s.\n' "$(tr -d '[:space:]' < "${out_ver}")" >&2
    exit 0
  fi
  printf 'error: failed to resolve latest stable yt-dlp release tag\n' >&2
  exit 1
fi

if [ -s "${out_bin}" ] && [ -f "${out_ver}" ] && [ "$(tr -d '[:space:]' < "${out_ver}")" = "${latest_tag}" ] && [ "${FORCE_YTDLP_BUNDLE:-0}" != "1" ]; then
  printf 'Bundled yt-dlp (%s) is up to date; skipping download.\n' "${latest_tag}"
  exit 0
fi

work_dir="$(mktemp -d)"
trap 'rm -rf "${work_dir}"' EXIT

tmp_bin="${work_dir}/yt-dlp"
dlbits_curl "${ytdlp_base_url}/yt-dlp" "${tmp_bin}"
if [ ! -s "${tmp_bin}" ]; then
  printf 'error: downloaded yt-dlp binary is empty\n' >&2
  exit 1
fi

expected_sha="${YTDLP_SHA256:-}"
if [ -z "${expected_sha}" ] && command -v jq >/dev/null 2>&1; then
  expected_sha="$(jq -r '.toolchains.ytdlp_sha256 // empty' "${root}/deps.json" 2>/dev/null || true)"
fi
if [ -n "${expected_sha}" ]; then
  dlbits_verify_sha256 "${tmp_bin}" "${expected_sha}"
fi

install -m 0755 "${tmp_bin}" "${out_bin}"
printf '%s\n' "${latest_tag}" > "${out_ver}"
printf 'Bundled yt-dlp (%s) into %s\n' "${latest_tag}" "${out_dir}"
