#!/usr/bin/env bash

configure_android_manifest() {
  local app="$1"
  if [ -f "${app}/android/app/src/main/AndroidManifest.xml" ]; then
    manifest="${app}/android/app/src/main/AndroidManifest.xml"
    python3 - "${manifest}" <<'PYEOF'
import sys
import xml.etree.ElementTree as ET

ANDROID_NS = "http://schemas.android.com/apk/res/android"
ET.register_namespace("android", ANDROID_NS)
ET.register_namespace("tools", "http://schemas.android.com/tools")

manifest_path = sys.argv[1]
tree = ET.parse(manifest_path)
root = tree.getroot()

def attr(name):
    return f"{{{ANDROID_NS}}}{name}"

perms = [
    "android.permission.INTERNET",
    "android.permission.FOREGROUND_SERVICE",
    "android.permission.FOREGROUND_SERVICE_DATA_SYNC",
    "android.permission.POST_NOTIFICATIONS",
    "android.permission.WAKE_LOCK",
    "android.permission.REQUEST_IGNORE_BATTERY_OPTIMIZATIONS",
]
existing_perms = {
    el.get(attr("name"))
    for el in root.findall("uses-permission")
}
app_el = root.find("application")
insert_idx = list(root).index(app_el) if app_el is not None else len(root)
for perm in perms:
    if perm not in existing_perms:
        el = ET.Element("uses-permission", {attr("name"): perm})
        root.insert(insert_idx, el)
        insert_idx += 1

if app_el is not None:
    app_el.set(attr("allowBackup"), "false")
    app_el.set(attr("extractNativeLibs"), "true")
    app_el.set(attr("networkSecurityConfig"), "@xml/network_security_config")

    has_service = any(
        svc.get(attr("name")) == ".DownloadService"
        for svc in app_el.findall("service")
    )
    if not has_service:
        ET.SubElement(app_el, "service", {
            attr("name"): ".DownloadService",
            attr("exported"): "false",
            attr("stopWithTask"): "false",
            attr("foregroundServiceType"): "dataSync",
        })

    for alias in list(app_el.findall("activity-alias")):
        app_el.remove(alias)

    activity = app_el.find("activity")
    if activity is not None:
        has_send = any(
            act.get(attr("name")) == "android.intent.action.SEND"
            for flt in activity.findall("intent-filter")
            for act in flt.findall("action")
        )
        if not has_send:
            for mime in ("text/plain", "application/x-bittorrent", "application/metalink4+xml"):
                flt = ET.SubElement(activity, "intent-filter")
                ET.SubElement(flt, "action", {attr("name"): "android.intent.action.SEND"})
                ET.SubElement(flt, "category", {attr("name"): "android.intent.category.DEFAULT"})
                ET.SubElement(flt, "data", {attr("mimeType"): mime})
            flt = ET.SubElement(activity, "intent-filter")
            ET.SubElement(flt, "action", {attr("name"): "android.intent.action.VIEW"})
            ET.SubElement(flt, "category", {attr("name"): "android.intent.category.DEFAULT"})
            ET.SubElement(flt, "category", {attr("name"): "android.intent.category.BROWSABLE"})
            ET.SubElement(flt, "data", {attr("scheme"): "magnet"})

        has_launcher = any(
            cat.get(attr("name")) == "android.intent.category.LAUNCHER"
            for flt in activity.findall("intent-filter")
            for cat in flt.findall("category")
        )
        if not has_launcher:
            flt = ET.SubElement(activity, "intent-filter")
            ET.SubElement(flt, "action", {attr("name"): "android.intent.action.MAIN"})
            ET.SubElement(flt, "category", {attr("name"): "android.intent.category.LAUNCHER"})

ET.indent(tree, space="    ")
tree.write(manifest_path, encoding="utf-8", xml_declaration=True)
PYEOF
    local tpl_dir="${dlbits_root:-${app}/..}/scripts/bootstrap/android/templates"
    mkdir -p "${app}/android/app/src/main/res/xml"
    cp "${tpl_dir}/network_security_config.xml" "${app}/android/app/src/main/res/xml/network_security_config.xml"
  fi
}

configure_android_resources() {
  local app="$1"
  local tpl_dir="${dlbits_root:-${app}/..}/scripts/bootstrap/android/templates"
  if [ -d "${app}/android" ]; then
    cp "${tpl_dir}/gradle.properties" "${app}/android/gradle.properties"
  fi
  if [ -d "${app}/android/app" ]; then
    cp "${tpl_dir}/proguard-rules.pro" "${app}/android/app/proguard-rules.pro"
    local res_dir="${app}/android/app/src/main/res"
    rm -rf \
      "${res_dir}/mipmap-mdpi" \
      "${res_dir}/mipmap-hdpi" \
      "${res_dir}/mipmap-xhdpi" \
      "${res_dir}/mipmap-xxhdpi" \
      "${res_dir}/mipmap-xxxhdpi" \
      "${res_dir}/values-night-v31" \
      "${res_dir}/drawable/ic_launcher_background.xml"
    rm -f \
      "${res_dir}/mipmap-anydpi-v26/ic_launcher_"*.xml \
      "${res_dir}/mipmap-anydpi/ic_launcher_"*.xml \
      "${res_dir}/drawable/ic_fg_"*.xml
    mkdir -p \
      "${res_dir}/raw" \
      "${res_dir}/drawable" \
      "${res_dir}/drawable-night" \
      "${res_dir}/values" \
      "${res_dir}/values-night" \
      "${res_dir}/values-v31" \
      "${res_dir}/mipmap-anydpi" \
      "${res_dir}/mipmap-anydpi-v26"

    cat > "${res_dir}/raw/keep.xml" <<'EOF'
<?xml version="1.0" encoding="utf-8"?>
<resources xmlns:tools="http://schemas.android.com/tools"
    tools:keep="@raw/ytdlp" />
EOF
    cat > "${res_dir}/drawable/launch_background.xml" <<'EOF'
<?xml version="1.0" encoding="utf-8"?>
<layer-list xmlns:android="http://schemas.android.com/apk/res/android">
    <item>
        <shape android:shape="rectangle">
            <solid android:color="@color/launch_bg" />
        </shape>
    </item>
</layer-list>
EOF
    cat > "${res_dir}/drawable-night/launch_background.xml" <<'EOF'
<?xml version="1.0" encoding="utf-8"?>
<layer-list xmlns:android="http://schemas.android.com/apk/res/android">
    <item>
        <shape android:shape="rectangle">
            <solid android:color="@color/launch_bg" />
        </shape>
    </item>
</layer-list>
EOF

    cat > "${res_dir}/drawable/ic_launcher_foreground.xml" <<'EOF'
<?xml version="1.0" encoding="utf-8"?>
<vector xmlns:android="http://schemas.android.com/apk/res/android"
    android:width="108dp"
    android:height="108dp"
    android:viewportWidth="512"
    android:viewportHeight="512">
    <group
        android:scaleX="0.68"
        android:scaleY="0.68"
        android:translateX="81.92"
        android:translateY="81.92">
        <path
            android:fillColor="@color/ic_launcher_fg"
            android:pathData="M206,106h20a16,16 0,0 1,16 16v108a16,16 0,0 1,-16 16h-20a16,16 0,0 1,-16 -16v-108a16,16 0,0 1,16 -16zM286,106h20a16,16 0,0 1,16 16v24a16,16 0,0 1,-16 16h-20a16,16 0,0 1,-16 -16v-24a16,16 0,0 1,16 -16zM286,190h20a16,16 0,0 1,16 16v24a16,16 0,0 1,-16 16h-20a16,16 0,0 1,-16 -16v-24a16,16 0,0 1,16 -16z" />
        <path
            android:fillColor="#00000000"
            android:pathData="M144,268L256,380L368,268"
            android:strokeWidth="56"
            android:strokeColor="@color/ic_launcher_fg"
            android:strokeLineCap="round"
            android:strokeLineJoin="round" />
    </group>
</vector>
EOF

    cat > "${res_dir}/mipmap-anydpi-v26/ic_launcher.xml" <<'EOF'
<?xml version="1.0" encoding="utf-8"?>
<adaptive-icon xmlns:android="http://schemas.android.com/apk/res/android">
    <background android:drawable="@color/ic_launcher_bg" />
    <foreground android:drawable="@drawable/ic_launcher_foreground" />
    <monochrome android:drawable="@drawable/ic_launcher_monochrome" />
</adaptive-icon>
EOF

    cat > "${res_dir}/mipmap-anydpi/ic_launcher.xml" <<'EOF'
<?xml version="1.0" encoding="utf-8"?>
<vector xmlns:android="http://schemas.android.com/apk/res/android"
    android:width="108dp"
    android:height="108dp"
    android:viewportWidth="512"
    android:viewportHeight="512">
    <path
        android:fillColor="@color/ic_launcher_bg"
        android:pathData="M112,0h288a112,112 0,0 1,112 112v288a112,112 0,0 1,-112 112h-288a112,112 0,0 1,-112 -112v-288a112,112 0,0 1,112 -112z" />
    <path
        android:fillColor="@color/ic_launcher_fg"
        android:pathData="M206,106h20a16,16 0,0 1,16 16v108a16,16 0,0 1,-16 16h-20a16,16 0,0 1,-16 -16v-108a16,16 0,0 1,16 -16zM286,106h20a16,16 0,0 1,16 16v24a16,16 0,0 1,-16 16h-20a16,16 0,0 1,-16 -16v-24a16,16 0,0 1,16 -16zM286,190h20a16,16 0,0 1,16 16v24a16,16 0,0 1,-16 16h-20a16,16 0,0 1,-16 -16v-24a16,16 0,0 1,16 -16z" />
    <path
        android:fillColor="#00000000"
        android:pathData="M144,268L256,380L368,268"
        android:strokeWidth="56"
        android:strokeColor="@color/ic_launcher_fg"
        android:strokeLineCap="round"
        android:strokeLineJoin="round" />
</vector>
EOF

    cat > "${res_dir}/drawable/ic_launcher_monochrome.xml" <<'EOF'
<?xml version="1.0" encoding="utf-8"?>
<vector xmlns:android="http://schemas.android.com/apk/res/android"
    android:width="108dp"
    android:height="108dp"
    android:viewportWidth="512"
    android:viewportHeight="512">
    <group
        android:scaleX="0.68"
        android:scaleY="0.68"
        android:translateX="81.92"
        android:translateY="81.92">
        <path
            android:fillColor="#FFFFFFFF"
            android:pathData="M206,106h20a16,16 0,0 1,16 16v108a16,16 0,0 1,-16 16h-20a16,16 0,0 1,-16 -16v-108a16,16 0,0 1,16 -16zM286,106h20a16,16 0,0 1,16 16v24a16,16 0,0 1,-16 16h-20a16,16 0,0 1,-16 -16v-24a16,16 0,0 1,16 -16zM286,190h20a16,16 0,0 1,16 16v24a16,16 0,0 1,-16 16h-20a16,16 0,0 1,-16 -16v-24a16,16 0,0 1,16 -16z" />
        <path
            android:fillColor="#00000000"
            android:pathData="M144,268L256,380L368,268"
            android:strokeWidth="56"
            android:strokeColor="#FFFFFFFF"
            android:strokeLineCap="round"
            android:strokeLineJoin="round" />
    </group>
</vector>
EOF
    cat > "${res_dir}/drawable/ic_stat_dlbits.xml" <<'EOF'
<?xml version="1.0" encoding="utf-8"?>
<vector xmlns:android="http://schemas.android.com/apk/res/android"
    android:width="24dp"
    android:height="24dp"
    android:viewportWidth="24"
    android:viewportHeight="24">
    <path
        android:fillColor="#FFFFFFFF"
        android:pathData="M9.45,4h0.9a0.85,0.85 0,0 1,0.85 0.85v5.7a0.85,0.85 0,0 1,-0.85 0.85h-0.9a0.85,0.85 0,0 1,-0.85 -0.85v-5.7a0.85,0.85 0,0 1,0.85 -0.85zM13.65,4h0.9a0.85,0.85 0,0 1,0.85 0.85v1.3a0.85,0.85 0,0 1,-0.85 0.85h-0.9a0.85,0.85 0,0 1,-0.85 -0.85v-1.3a0.85,0.85 0,0 1,0.85 -0.85zM13.65,8.4h0.9a0.85,0.85 0,0 1,0.85 0.85v1.3a0.85,0.85 0,0 1,-0.85 0.85h-0.9a0.85,0.85 0,0 1,-0.85 -0.85v-1.3a0.85,0.85 0,0 1,0.85 -0.85z" />
    <path
        android:pathData="M6.2,12.8L12,18.6L17.8,12.8"
        android:strokeColor="#FFFFFFFF"
        android:strokeWidth="2.8"
        android:strokeLineCap="round"
        android:strokeLineJoin="round" />
</vector>
EOF

    local tokens_file="${app}/lib/theme/theme_tokens.dart"
    read_brand_hex() {
      local field="$1"
      sed -nE "s/.*static const Color ${field} = Color\(0xFF([0-9A-Fa-f]{6})\);.*/\1/p" "${tokens_file}" | head -n 1
    }
    local light_bg dark_bg dark_fg
    light_bg="$(read_brand_hex lightBackground)"
    dark_bg="$(read_brand_hex darkBackground)"
    dark_fg="$(read_brand_hex darkForeground)"

    local values_colors="${res_dir}/values/colors.xml"
    local night_colors="${res_dir}/values-night/colors.xml"
    printf '%s\n<resources>\n' '<?xml version="1.0" encoding="utf-8"?>' > "${values_colors}"
    printf '    <color name="ic_launcher_bg">#FF%s</color>\n' "${dark_bg}" >> "${values_colors}"
    printf '    <color name="ic_launcher_fg">#FF%s</color>\n' "${dark_fg}" >> "${values_colors}"
    printf '    <color name="launch_bg">#FF%s</color>\n' "${light_bg}" >> "${values_colors}"
    printf '</resources>\n' >> "${values_colors}"

    printf '%s\n<resources>\n' '<?xml version="1.0" encoding="utf-8"?>' > "${night_colors}"
    printf '    <color name="launch_bg">#FF%s</color>\n' "${dark_bg}" >> "${night_colors}"
    printf '</resources>\n' >> "${night_colors}"

    cat > "${res_dir}/values-v31/colors.xml" <<'EOF'
<?xml version="1.0" encoding="utf-8"?>
<resources>
    <color name="ic_launcher_bg">@android:color/system_accent1_700</color>
    <color name="ic_launcher_fg">@android:color/system_accent1_50</color>
</resources>
EOF
  fi
}

configure_android_gradle() {
  local app="$1"
  local deps_file="${app}/../deps.json"
  local gradle_ver gradle_dist_base agp_ver kotlin_ver plugin_loader_ver java_compat app_package_id
  gradle_ver="$(jq -r '.toolchains.gradle' "${deps_file}" | tr -d '\r')"
  gradle_dist_base="$(jq -r '.toolchains.gradle_dist_base_url' "${deps_file}" | tr -d '\r')"
  agp_ver="$(jq -r '.toolchains.agp' "${deps_file}" | tr -d '\r')"
  kotlin_ver="$(jq -r '.toolchains.kotlin' "${deps_file}" | tr -d '\r')"
  plugin_loader_ver="$(jq -r '.toolchains.flutter_plugin_loader' "${deps_file}" | tr -d '\r')"
  java_compat="$(jq -r '.toolchains.java_source_compat' "${deps_file}" | tr -d '\r')"
  app_package_id="$(jq -r '.app.package_id' "${deps_file}" | tr -d '\r')"

  if [ -d "${app}/android" ]; then
    mkdir -p "${app}/android/gradle/wrapper"
    local gradle_dist_esc="${gradle_dist_base//:/\\:}"
    cat > "${app}/android/gradle/wrapper/gradle-wrapper.properties" <<EOF
distributionBase=GRADLE_USER_HOME
distributionPath=wrapper/dists
zipStoreBase=GRADLE_USER_HOME
zipStorePath=wrapper/dists
distributionUrl=${gradle_dist_esc}/gradle-${gradle_ver}-all.zip
EOF
    cat > "${app}/android/settings.gradle.kts" <<EOF
pluginManagement {
    val flutterSdkPath =
        run {
            val properties = java.util.Properties()
            file("local.properties").inputStream().use { properties.load(it) }
            val flutterSdkPath = properties.getProperty("flutter.sdk")
            require(flutterSdkPath != null) { "flutter.sdk not set in local.properties" }
            flutterSdkPath
        }

    includeBuild("\$flutterSdkPath/packages/flutter_tools/gradle")

    repositories {
        google()
        mavenCentral()
        gradlePluginPortal()
    }
}

plugins {
    id("dev.flutter.flutter-plugin-loader") version "${plugin_loader_ver}"
    id("com.android.application") version "${agp_ver}" apply false
    id("org.jetbrains.kotlin.android") version "${kotlin_ver}" apply false
}

include(":app")
EOF
  fi

  if [ -d "${app}/android/app" ]; then
    cat > "${app}/android/app/build.gradle.kts" <<'EOF'
plugins {
    id("com.android.application")
    id("dev.flutter.flutter-gradle-plugin")
}

val depsText = file("../../../deps.json").readText()
fun readDep(key: String): String =
    Regex("\"$key\"\\s*:\\s*\"([^\"]+)\"").find(depsText)?.groupValues?.get(1)
        ?: error("missing $key in deps.json")

val platformApi = readDep("android_platform").removePrefix("android-").split(".")
val compileApiMajor = platformApi[0].toInt()
val compileApiMinor = platformApi.getOrNull(1)?.toInt()
val javaCompat = readDep("java_source_compat")
val appPackageId = readDep("package_id")

android {
    namespace = appPackageId
    compileSdk {
        version = release(compileApiMajor) {
            if (compileApiMinor != null) {
                minorApiLevel = compileApiMinor
            }
        }
    }
    buildToolsVersion = readDep("android_build_tools")
    ndkVersion = readDep("android_ndk")

    compileOptions {
        sourceCompatibility = JavaVersion.toVersion(javaCompat)
        targetCompatibility = JavaVersion.toVersion(javaCompat)
    }

    defaultConfig {
        applicationId = appPackageId
        minSdk = readDep("android_min_sdk").toInt()
        targetSdk = compileApiMajor
        versionCode = flutter.versionCode
        versionName = flutter.versionName
        val targetPlatform = (project.findProperty("target-platform") as String?) ?: ""
        val abis = targetPlatform.split(",").mapNotNull {
            when (it.trim()) {
                "android-arm64" -> "arm64-v8a"
                "android-x64" -> "x86_64"
                else -> null
            }
        }
        if (abis.isNotEmpty()) {
            ndk {
                abiFilters.clear()
                abiFilters.addAll(abis)
            }
        }
    }

    buildTypes {
        release {
            signingConfig = signingConfigs.getByName("debug")
            isMinifyEnabled = true
            isShrinkResources = true
            proguardFiles(
                getDefaultProguardFile("proguard-android-optimize.txt"),
                "proguard-rules.pro",
            )
        }
    }

    packaging {
        jniLibs {
            useLegacyPackaging = true
            keepDebugSymbols.add("**/*.zip.so")
        }
    }
}

kotlin {
    compilerOptions {
        jvmTarget = org.jetbrains.kotlin.gradle.dsl.JvmTarget.fromTarget(javaCompat)
    }
}

dependencies {
    val youtubedlVersion = readDep("android_youtubedl")
    implementation("io.github.junkfood02.youtubedl-android:library:$youtubedlVersion")
    implementation("io.github.junkfood02.youtubedl-android:ffmpeg:$youtubedlVersion")
    implementation("io.github.junkfood02.youtubedl-android:aria2c:$youtubedlVersion")
}

flutter {
    source = "../.."
}
EOF
  fi
}
