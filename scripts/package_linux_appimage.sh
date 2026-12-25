#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
arch="${1:-amd64}"
version="${2:-$(jq -r '.app.version' "${root}/deps.json")}"
out_path="${3:-${root}/dist/dlbits-gui_${version}_linux_${arch}.AppImage}"
tui_dir="${4:-}"

case "${arch}" in
  amd64)
    bundle_dir="${root}/app/build/linux/x64/release/bundle"
    appimage_arch="x86_64"
    tool_arch="x86_64"
    ;;
  arm64)
    bundle_dir="${root}/app/build/linux/arm64/release/bundle"
    appimage_arch="aarch64"
    tool_arch="aarch64"
    ;;
  *)
    printf 'usage: package_linux_appimage.sh <amd64|arm64> [version] [output]\n' >&2
    exit 1
    ;;
esac

if [ ! -x "${bundle_dir}/dlbits" ]; then
  printf 'error: Flutter Linux bundle not found at %s (run make gui PLATFORM=linux ARCH=%s)\n' "${bundle_dir}" "${arch}" >&2
  exit 1
fi

tmp="$(mktemp -d)"
trap 'rm -rf "${tmp}"' EXIT

appdir="${tmp}/DlBits.AppDir"
mkdir -p "${appdir}"
cp -a "${bundle_dir}/." "${appdir}/"
if [ -n "${tui_dir}" ] && [ -x "${tui_dir}/dlbits" ]; then
  mkdir -p "${appdir}/bin"
  cp "${tui_dir}/dlbits" "${appdir}/bin/dlbits"
  if [ -x "${tui_dir}/dlb" ]; then
    cp "${tui_dir}/dlb" "${appdir}/bin/dlb"
  fi
fi
cp "${root}/app/assets/logo.png" "${appdir}/dlbits.png"
ln -s dlbits.png "${appdir}/.DirIcon"
mkdir -p "${appdir}/usr/share/applications" "${appdir}/usr/share/icons/hicolor/256x256/apps" "${appdir}/usr/share/icons/hicolor/scalable/apps" "${appdir}/usr/share/metainfo"
cp "${root}/app/assets/logo.png" "${appdir}/usr/share/icons/hicolor/256x256/apps/dlbits.png"
cp "${root}/app/assets/logo.svg" "${appdir}/usr/share/icons/hicolor/scalable/apps/dlbits.svg"

printf '%s\n' \
  '#!/bin/sh' \
  'HERE="$(dirname "$(readlink -f "$0")")"' \
  'export PATH="${HERE}/bin:${PATH}"' \
  'exec "${HERE}/dlbits" "$@"' > "${appdir}/AppRun"
chmod 0755 "${appdir}/AppRun"

cat > "${appdir}/dev.amarjyoti.dlbits.desktop" <<'EOF'
[Desktop Entry]
Name=DlBits
Exec=dlbits
Icon=dlbits
Type=Application
Categories=Network;FileTransfer;
Comment=DlBits Download Manager
EOF
cp "${appdir}/dev.amarjyoti.dlbits.desktop" "${appdir}/usr/share/applications/dev.amarjyoti.dlbits.desktop"

release_date="$(date -u +%Y-%m-%d)"
cat > "${appdir}/usr/share/metainfo/dev.amarjyoti.dlbits.appdata.xml" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<component type="desktop-application">
  <id>dev.amarjyoti.dlbits</id>
  <metadata_license>CC0-1.0</metadata_license>
  <name>DlBits</name>
  <summary>DlBits Download Manager</summary>
  <developer id="dev.amarjyoti">
    <name>Amarjyoti Das</name>
  </developer>
  <url type="homepage">https://github.com/Amarjyoti0Das/DlBits</url>
  <description>
    <p>DlBits is a cross-platform download manager with terminal, HTTP API, desktop, and Android clients powered by aria2c and yt-dlp.</p>
  </description>
  <launchable type="desktop-id">dev.amarjyoti.dlbits.desktop</launchable>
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
  tool_url="https://github.com/AppImage/appimagetool/releases/download/continuous/appimagetool-${tool_arch}.AppImage"
  curl -fsSL "${tool_url}" -o "${tool}"
  chmod 0755 "${tool}"
fi

mkdir -p "$(dirname "${out_path}")"
APPIMAGE_EXTRACT_AND_RUN=1 ARCH="${appimage_arch}" "${tool}" "${appdir}" "${out_path}"
chmod 0755 "${out_path}"
printf 'Packaged %s\n' "${out_path}"
