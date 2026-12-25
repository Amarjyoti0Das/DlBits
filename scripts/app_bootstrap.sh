#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
app="${root}/app"
tmp="$(mktemp -d)"
trap 'rm -rf "${tmp}"' EXIT

tmp_native="${tmp}"
if command -v cygpath >/dev/null 2>&1; then
  tmp_native="$(cygpath -m "${tmp}")"
fi

FLUTTER_LINUX=true FLUTTER_WINDOWS=true \
  flutter create \
  --platforms=windows,linux,android \
  --org=dev.amarjyoti \
  --project-name=dlbits \
  "${tmp_native}/dlbits"

for name in android linux windows; do
  src="${tmp}/dlbits/${name}"
  if [ -e "${src}" ] && [ ! -e "${app}/${name}" ]; then
    cp -R "${src}" "${app}/${name}"
  fi
done

replace_in_file() {
  local file="$1"
  local pattern="$2"
  local replacement="$3"
  if [ -f "${file}" ]; then
    sed -i.bak "s|${pattern}|${replacement}|g" "${file}"
    rm -f "${file}.bak"
  fi
}

replace_in_file "${app}/android/app/src/main/AndroidManifest.xml" 'android:label="dlbits"' 'android:label="DlBits"'

bootstrap_dir="${root}/scripts/bootstrap"
source "${bootstrap_dir}/android_config.sh"

configure_android_manifest "${app}"
main_activity="${app}/android/app/src/main/kotlin/dev/amarjyoti/dlbits/MainActivity.kt"
if [ -d "$(dirname "${main_activity}")" ]; then
  cp "${bootstrap_dir}/android/DownloadService.kt" "$(dirname "${main_activity}")/DownloadService.kt"
  cp "${bootstrap_dir}/android/MainActivity.kt" "${main_activity}"
fi
replace_in_file "${app}/linux/runner/my_application.cc" 'gtk_header_bar_set_title(header_bar, "dlbits");' 'gtk_header_bar_set_title(header_bar, "DlBits");'
replace_in_file "${app}/linux/runner/my_application.cc" 'gtk_window_set_title(window, "dlbits");' 'gtk_window_set_title(window, "DlBits");'
replace_in_file "${app}/windows/runner/main.cpp" 'window.Create(L"dlbits",' 'window.Create(L"DlBits",'
replace_in_file "${app}/windows/runner/Runner.rc" 'VALUE "FileDescription", "dlbits"' 'VALUE "FileDescription", "DlBits"'
replace_in_file "${app}/windows/runner/Runner.rc" 'VALUE "ProductName", "dlbits"' 'VALUE "ProductName", "DlBits"'

configure_android_resources "${app}"
configure_android_gradle "${app}"
