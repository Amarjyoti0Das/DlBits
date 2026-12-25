#!/usr/bin/env bash

configure_android_manifest() {
  local app="$1"
if [ -f "${app}/android/app/src/main/AndroidManifest.xml" ]; then
  manifest="${app}/android/app/src/main/AndroidManifest.xml"
  for perm in \
    android.permission.INTERNET \
    android.permission.FOREGROUND_SERVICE \
    android.permission.FOREGROUND_SERVICE_DATA_SYNC \
    android.permission.POST_NOTIFICATIONS \
    android.permission.WAKE_LOCK \
    android.permission.REQUEST_IGNORE_BATTERY_OPTIMIZATIONS; do
    if ! grep -q "${perm}" "${manifest}"; then
      sed -i.bak "s|<application|    <uses-permission android:name=\"${perm}\"/>\n    <application|" "${manifest}"
      rm -f "${manifest}.bak"
    fi
  done
  if ! grep -q 'DownloadService' "${manifest}"; then
    sed -i.bak 's|</application>|        <service\n            android:name=".DownloadService"\n            android:exported="false"\n            android:stopWithTask="false"\n            android:foregroundServiceType="dataSync"/>\n    </application>|' "${manifest}"
    rm -f "${manifest}.bak"
  fi
  if ! grep -q 'android:allowBackup=' "${manifest}"; then
    sed -i.bak 's|android:label="DlBits"|android:label="DlBits"\n        android:allowBackup="false"|' "${manifest}"
    rm -f "${manifest}.bak"
  fi
  if ! grep -q 'android:extractNativeLibs=' "${manifest}"; then
    sed -i.bak 's|android:label="DlBits"|android:label="DlBits"\n        android:extractNativeLibs="true"|' "${manifest}"
    rm -f "${manifest}.bak"
  fi
  if ! grep -q 'android:networkSecurityConfig=' "${manifest}"; then
    sed -i.bak 's|android:extractNativeLibs="true"|android:extractNativeLibs="true"\n        android:networkSecurityConfig="@xml/network_security_config"|' "${manifest}"
    rm -f "${manifest}.bak"
  fi
  mkdir -p "${app}/android/app/src/main/res/xml"
  cat > "${app}/android/app/src/main/res/xml/network_security_config.xml" <<'EOF'
<?xml version="1.0" encoding="utf-8"?>
<network-security-config>
    <domain-config cleartextTrafficPermitted="true">
        <domain includeSubdomains="false">127.0.0.1</domain>
        <domain includeSubdomains="false">localhost</domain>
    </domain-config>
</network-security-config>
EOF
  if ! grep -q 'android.intent.action.SEND' "${manifest}"; then
    sed -i.bak 's|</activity>|            <intent-filter>\n                <action android:name="android.intent.action.SEND"/>\n                <category android:name="android.intent.category.DEFAULT"/>\n                <data android:mimeType="text/plain"/>\n            </intent-filter>\n            <intent-filter>\n                <action android:name="android.intent.action.SEND"/>\n                <category android:name="android.intent.category.DEFAULT"/>\n                <data android:mimeType="application/x-bittorrent"/>\n            </intent-filter>\n            <intent-filter>\n                <action android:name="android.intent.action.SEND"/>\n                <category android:name="android.intent.category.DEFAULT"/>\n                <data android:mimeType="application/metalink4+xml"/>\n            </intent-filter>\n            <intent-filter>\n                <action android:name="android.intent.action.VIEW"/>\n                <category android:name="android.intent.category.DEFAULT"/>\n                <category android:name="android.intent.category.BROWSABLE"/>\n                <data android:scheme="magnet"/>\n            </intent-filter>\n        </activity>|' "${manifest}"
    rm -f "${manifest}.bak"
  fi
fi
}

configure_android_resources() {
  local app="$1"
if [ -d "${app}/android" ]; then
  cat > "${app}/android/gradle.properties" <<'EOF'
org.gradle.jvmargs=-Xmx4G -XX:MaxMetaspaceSize=2G -XX:ReservedCodeCacheSize=512m -XX:+HeapDumpOnOutOfMemoryError
org.gradle.parallel=true
org.gradle.caching=true
org.gradle.daemon=true
android.useAndroidX=true
android.enableJetifier=false
EOF
fi
if [ -d "${app}/android/app" ]; then
  cat > "${app}/android/app/proguard-rules.pro" <<'EOF'
-keep class com.yausername.** { *; }
-keep class com.fasterxml.jackson.** { *; }
-keep class org.apache.commons.** { *; }
-keep class kotlin.Metadata { *; }
-keepattributes *Annotation*,Signature,InnerClasses,EnclosingMethod,Exceptions
-dontwarn com.fasterxml.jackson.**
-dontwarn org.apache.commons.**
EOF
  mkdir -p "${app}/android/app/src/main/res/raw"
  cat > "${app}/android/app/src/main/res/raw/keep.xml" <<'EOF'
<?xml version="1.0" encoding="utf-8"?>
<resources xmlns:tools="http://schemas.android.com/tools"
    tools:keep="@raw/ytdlp" />
EOF
  mkdir -p "${app}/android/app/src/main/res/drawable" "${app}/android/app/src/main/res/drawable-night" "${app}/android/app/src/main/res/mipmap-anydpi-v26"
  cat > "${app}/android/app/src/main/res/drawable/launch_background.xml" <<'EOF'
<?xml version="1.0" encoding="utf-8"?>
<layer-list xmlns:android="http://schemas.android.com/apk/res/android">
    <item>
        <shape android:shape="rectangle">
            <solid android:color="#FFF7F6F2" />
        </shape>
    </item>
</layer-list>
EOF
  cat > "${app}/android/app/src/main/res/drawable-night/launch_background.xml" <<'EOF'
<?xml version="1.0" encoding="utf-8"?>
<layer-list xmlns:android="http://schemas.android.com/apk/res/android">
    <item>
        <shape android:shape="rectangle">
            <solid android:color="#FF0C0D10" />
        </shape>
    </item>
</layer-list>
EOF
  cat > "${app}/android/app/src/main/res/mipmap-anydpi-v26/ic_launcher.xml" <<'EOF'
<?xml version="1.0" encoding="utf-8"?>
<adaptive-icon xmlns:android="http://schemas.android.com/apk/res/android">
    <background android:drawable="@drawable/ic_launcher_background" />
    <foreground android:drawable="@drawable/ic_launcher_foreground" />
</adaptive-icon>
EOF
  cat > "${app}/android/app/src/main/res/drawable/ic_launcher_background.xml" <<'EOF'
<?xml version="1.0" encoding="utf-8"?>
<vector xmlns:android="http://schemas.android.com/apk/res/android"
    android:width="108dp"
    android:height="108dp"
    android:viewportWidth="512"
    android:viewportHeight="512">
    <path
        android:fillColor="#FF0C0D10"
        android:pathData="M0,0h512v512h-512z" />
</vector>
EOF
  cat > "${app}/android/app/src/main/res/drawable/ic_launcher_foreground.xml" <<'EOF'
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
            android:fillColor="#FFEDECE8"
            android:pathData="M236,108h40a16,16 0,0 1,16 16v40a16,16 0,0 1,-16 16h-40a16,16 0,0 1,-16 -16v-40a16,16 0,0 1,16 -16z" />
        <path
            android:fillColor="#00000000"
            android:pathData="M162,218L256,308L350,218"
            android:strokeWidth="46"
            android:strokeColor="#FFEDECE8"
            android:strokeLineCap="round"
            android:strokeLineJoin="round" />
        <path
            android:fillColor="#FFE05A3F"
            android:pathData="M174,360h164a22,22 0,0 1,0 44h-164a22,22 0,0 1,0 -44z" />
    </group>
</vector>
EOF
  cat > "${app}/android/app/src/main/res/drawable/ic_stat_dlbits.xml" <<'EOF'
<?xml version="1.0" encoding="utf-8"?>
<vector xmlns:android="http://schemas.android.com/apk/res/android"
    android:width="24dp"
    android:height="24dp"
    android:viewportWidth="24"
    android:viewportHeight="24">
    <path
        android:fillColor="#FFFFFFFF"
        android:fillType="evenOdd"
        android:pathData="M12,2 A10,10 0 1,0 12,22 A10,10 0 1,0 12,2 Z M11.16,5.78 L12.84,5.78 A0.67,0.67 0,0 1,13.51 6.45 L13.51,8.14 A0.67,0.67 0,0 1,12.84 8.81 L11.16,8.81 A0.67,0.67 0,0 1,10.49 8.14 L10.49,6.45 A0.67,0.67 0,0 1,11.16 5.78 Z M7.30,11.00 L8.65,9.65 L12.00,12.95 L15.35,9.65 L16.70,11.00 L12.00,15.65 Z M8.55,16.37 L15.45,16.37 A0.92,0.92 0,0 1,15.45 18.22 L8.55,18.22 A0.92,0.92 0,0 1,8.55 16.37 Z" />
</vector>
EOF
fi
}
