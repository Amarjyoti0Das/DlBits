---
name: android-change
description: Use when changing native Android Kotlin runtime, Gradle config, FGS lifecycle, or MediaStore export
---

# Android Change

1. Keep native Kotlin runtime files under `app/android/app/src/main/kotlin/dev/amarjyoti/dlbits/` single-owner (Flutter must not duplicate notification formatting or auto-resume logic).
2. Keep `ToolInstaller.kt` as a synchronized singleton so `YoutubeDL`, `FFmpeg`, and `Aria2c` initialize only once per process.
3. Keep `DownloadService.kt` as the single owner of `libdlbits.so`, generating a per-launch random Bearer token, consuming `/api/v1/events` via SSE, and promoting to `FOREGROUND_SERVICE_TYPE_DATA_SYNC` only while active/queued jobs > 0 (demoting when idle to respect Android 15+/16's 6h/24h quota).
4. Export completed downloads from staging to public `Downloads/DlBits/` via `StorageExporter.kt` (`MediaStore.Downloads` on API 29+).
5. Keep `MainActivity.kt` thin, returning `(url, token)` asynchronously via `CompletableFuture` instead of polling/sleeping.
6. Never commit `app/android/.gradle/`, `app/android/.kotlin/`, `app/android/local.properties`, `app/android/*.iml`, or `app/android/app/src/main/jniLibs/`.
7. Wire release signing through CI environment variables and verify changes against `app/android/app/src/main/res/xml/network_security_config.xml`.
