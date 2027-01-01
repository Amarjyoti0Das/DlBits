#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "${script_dir}/lib.sh"

root="${dlbits_root}"
app_name="$(dlbits_read_dep '.app.name')"
app_binary="$(dlbits_read_dep '.app.binary')"
app_alias="$(dlbits_read_dep '.app.alias')"
app_org="$(dlbits_read_dep '.app.org')"
app_package_id="$(dlbits_read_dep '.app.package_id')"
app_repo="$(dlbits_read_dep '.app.repo')"
app_developer="$(dlbits_read_dep '.app.developer')"
app_license="$(dlbits_read_dep '.app.license')"
arch="${1:-amd64}"
version="${2:-$(dlbits_read_dep '.app.version')}"
out_path="${3:-${root}/flutter/build/linux/x64/release/${app_binary}-gui_${version}_linux_${arch}.AppImage}"
tui_dir="${4:-}"

case "${arch}" in
  amd64)
    bundle_dir="${root}/flutter/build/linux/x64/release/bundle"
    appimage_arch="x86_64"
    tool_arch="x86_64"
    ;;
  *)
    printf 'usage: package_linux_appimage.sh <amd64> [version] [output]\n' >&2
    exit 1
    ;;
esac

if [ ! -x "${bundle_dir}/${app_binary}" ]; then
  printf 'error: Flutter Linux bundle not found at %s (run make gui PLATFORM=linux ARCH=%s)\n' "${bundle_dir}" "${arch}" >&2
  exit 1
fi

tmp="$(mktemp -d)"
trap 'rm -rf "${tmp}"' EXIT

appdir="${tmp}/${app_name}.AppDir"
mkdir -p "${appdir}"
cp -a "${bundle_dir}/." "${appdir}/"
if [ -n "${tui_dir}" ] && [ -x "${tui_dir}/${app_binary}" ]; then
  mkdir -p "${appdir}/bin"
  cp "${tui_dir}/${app_binary}" "${appdir}/bin/${app_binary}"
  ln -sf "${app_binary}" "${appdir}/bin/${app_alias}"
fi
cp "${root}/flutter/assets/logo.png" "${appdir}/${app_binary}.png"
ln -s "${app_binary}.png" "${appdir}/.DirIcon"
mkdir -p "${appdir}/usr/share/applications" "${appdir}/usr/share/icons/hicolor/256x256/apps" "${appdir}/usr/share/icons/hicolor/scalable/apps" "${appdir}/usr/share/metainfo"
cp "${root}/flutter/assets/logo.png" "${appdir}/usr/share/icons/hicolor/256x256/apps/${app_binary}.png"
cp "${root}/flutter/assets/logo.svg" "${appdir}/usr/share/icons/hicolor/scalable/apps/${app_binary}.svg"

printf '%s\n' \
  '#!/bin/sh' \
  'HERE="$(dirname "$(readlink -f "$0")")"' \
  'export PATH="${HERE}/bin:${PATH}"' \
  "exec \"\${HERE}/${app_binary}\" \"\$@\"" > "${appdir}/AppRun"
chmod 0755 "${appdir}/AppRun"

cat > "${appdir}/${app_package_id}.desktop" <<EOF
[Desktop Entry]
Name=${app_name}
Exec=${app_binary}
Icon=${app_binary}
Type=Application
Categories=Network;FileTransfer;
Comment=${app_name} Download Manager
EOF
cp "${appdir}/${app_package_id}.desktop" "${appdir}/usr/share/applications/${app_package_id}.desktop"

release_date="$(date -u +%Y-%m-%d)"
cat > "${appdir}/usr/share/metainfo/${app_package_id}.appdata.xml" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<component type="desktop-application">
  <id>${app_package_id}</id>
  <metadata_license>CC0-1.0</metadata_license>
  <project_license>${app_license}</project_license>
  <name>${app_name}</name>
  <summary>${app_name} Download Manager</summary>
  <developer id="${app_org}">
    <name>${app_developer}</name>
  </developer>
  <url type="homepage">https://github.com/${app_repo}</url>
  <description>
    <p>${app_name} is a cross-platform download manager with terminal, HTTP API, desktop, and Android clients powered by aria2c and yt-dlp.</p>
  </description>
  <launchable type="desktop-id">${app_package_id}.desktop</launchable>
  <content_rating type="oars-1.1"/>
  <releases>
    <release version="${version}" date="${release_date}"/>
  </releases>
</component>
EOF

tool="${tmp}/appimagetool"
if command -v appimagetool >/dev/null 2>&1; then
  tool="$(command -v appimagetool)"
else
  tool_version="$(dlbits_read_dep '.toolchains.appimagetool_version')"
  tool_base_url="$(dlbits_read_dep '.toolchains.appimagetool_release_base_url')"
  tool_sha256="$(dlbits_read_dep ".toolchains.appimagetool_${arch}_sha256")"
  tool_url="${tool_base_url}/${tool_version}/appimagetool-${tool_arch}.AppImage"
  dlbits_curl "${tool_url}" "${tool}"
  printf '%s  %s\n' "${tool_sha256}" "${tool}" | sha256sum -c -
  chmod 0755 "${tool}"
fi

mkdir -p "$(dirname "${out_path}")"
APPIMAGE_EXTRACT_AND_RUN=1 ARCH="${appimage_arch}" "${tool}" "${appdir}" "${out_path}"
chmod 0755 "${out_path}"
printf 'Packaged %s\n' "${out_path}"
