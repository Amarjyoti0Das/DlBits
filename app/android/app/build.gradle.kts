plugins {
    id("com.android.application")
    // The Flutter Gradle Plugin must be applied after the Android and Kotlin Gradle plugins.
    id("dev.flutter.flutter-gradle-plugin")
}

val depsText = file("../../../deps.json").readText()
fun readDep(key: String): String =
    Regex("\"$key\"\\s*:\\s*\"([^\"]+)\"").find(depsText)?.groupValues?.get(1)
        ?: error("missing $key in deps.json")

android {
    namespace = "dev.amarjyoti.dlbits"
    compileSdk = flutter.compileSdkVersion
    ndkVersion = flutter.ndkVersion

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    defaultConfig {
        applicationId = "dev.amarjyoti.dlbits"
        minSdk = readDep("android_min_sdk").toInt()
        targetSdk = flutter.targetSdkVersion
        versionCode = flutter.versionCode
        versionName = flutter.versionName
        val targetPlatform = (project.findProperty("target-platform") as String?) ?: ""
        val abis = targetPlatform.split(",").mapNotNull {
            when (it.trim()) {
                "android-arm64" -> "arm64-v8a"
                "android-arm" -> "armeabi-v7a"
                "android-x64" -> "x86_64"
                "android-x86" -> "x86"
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

    androidResources {
        noCompress += listOf("zip.so")
    }

    packaging {
        jniLibs {
            useLegacyPackaging = true
        }
    }
}

kotlin {
    compilerOptions {
        jvmTarget = org.jetbrains.kotlin.gradle.dsl.JvmTarget.JVM_17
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
