#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "${script_dir}/lib.sh"

root="${dlbits_root}"
app_name="$(dlbits_read_dep '.app.name')"
app_binary="$(dlbits_read_dep '.app.binary')"
app_org="$(dlbits_read_dep '.app.org')"
app_pkg_path="$(dlbits_read_dep '.app.package_id' | tr '.' '/')"
app="${root}/flutter"
target="${1:-all}"
case "${target}" in
  all) platforms=(android linux windows) ;;
  android|linux|windows) platforms=("${target}") ;;
  *) printf 'usage: %s [all|android|linux|windows]\n' "$0" >&2; exit 1 ;;
esac
platforms_csv="$(IFS=,; printf '%s' "${platforms[*]}")"
tmp="$(mktemp -d)"
trap 'rm -rf "${tmp}"' EXIT

tmp_native="${tmp}"
if command -v cygpath >/dev/null 2>&1; then
  tmp_native="$(cygpath -m "${tmp}")"
fi

FLUTTER_LINUX=true FLUTTER_WINDOWS=true \
  flutter create \
  --platforms="${platforms_csv}" \
  --org="${app_org}" \
  --project-name="${app_binary}" \
  "${tmp_native}/${app_binary}"

for name in "${platforms[@]}"; do
  src="${tmp}/${app_binary}/${name}"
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

bootstrap_dir="${root}/scripts/bootstrap"

if [ "${target}" = "all" ] || [ "${target}" = "android" ]; then
  replace_in_file "${app}/android/app/src/main/AndroidManifest.xml" "android:label=\"${app_binary}\"" "android:label=\"${app_name}\""
  source "${bootstrap_dir}/android_config.sh"
  configure_android_manifest "${app}" "${app_name}"
  main_activity="${app}/android/app/src/main/kotlin/${app_pkg_path}/MainActivity.kt"
  if [ -d "$(dirname "${main_activity}")" ]; then
    rm -f "$(dirname "${main_activity}")/LauncherIconManager.kt"
    for kt in "${bootstrap_dir}/android/"*.kt; do
      cp "${kt}" "$(dirname "${main_activity}")/$(basename "${kt}")"
    done
  fi
  configure_android_resources "${app}"
  configure_android_gradle "${app}"
fi

if [ "${target}" = "all" ] || [ "${target}" = "linux" ]; then
  replace_in_file "${app}/linux/runner/my_application.cc" "gtk_header_bar_set_title(header_bar, \"${app_binary}\");" "gtk_header_bar_set_title(header_bar, \"${app_name}\");"
  replace_in_file "${app}/linux/runner/my_application.cc" "gtk_window_set_title(window, \"${app_binary}\");" "gtk_window_set_title(window, \"${app_name}\");"
  linux_app_cc="${app}/linux/runner/my_application.cc"
  if [ -f "${linux_app_cc}" ] && ! grep -q 'gtk_window_set_default_icon_name' "${linux_app_cc}"; then
    awk -v app_name="${app_name}" -v app_binary="${app_binary}" '
      { print }
      index($0, "gtk_window_set_title(window, \"" app_name "\");") {
        print "  gtk_window_set_default_icon_name(\"" app_binary "\");"
        print "  g_autofree gchar* exe_path = g_file_read_link(\"/proc/self/exe\", nullptr);"
        print "  if (exe_path != nullptr) {"
        print "    g_autofree gchar* exe_dir = g_path_get_dirname(exe_path);"
        print "    g_autofree gchar* icon_path = g_build_filename("
        print "        exe_dir, \"data\", \"flutter_assets\", \"assets\", \"logo.png\", nullptr);"
        print "    gtk_window_set_icon_from_file(window, icon_path, nullptr);"
        print "  }"
      }
    ' "${linux_app_cc}" > "${linux_app_cc}.tmp"
    mv "${linux_app_cc}.tmp" "${linux_app_cc}"
  fi
fi

if [ "${target}" = "all" ] || [ "${target}" = "windows" ]; then
  replace_in_file "${app}/windows/runner/main.cpp" "window.Create(L\"${app_binary}\"," "window.Create(L\"${app_name}\","
  replace_in_file "${app}/windows/runner/Runner.rc" "VALUE \"FileDescription\", \"${app_binary}\"" "VALUE \"FileDescription\", \"${app_name}\""
  replace_in_file "${app}/windows/runner/Runner.rc" "VALUE \"ProductName\", \"${app_binary}\"" "VALUE \"ProductName\", \"${app_name}\""
  if [ -d "${app}/windows/runner/resources" ] && [ -f "${bootstrap_dir}/windows/app_icon.ico" ]; then
    cp "${bootstrap_dir}/windows/app_icon.ico" "${app}/windows/runner/resources/app_icon.ico"
  fi
fi
