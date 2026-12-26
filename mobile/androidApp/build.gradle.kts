import java.io.File
import java.util.Properties

plugins {
    alias(libs.plugins.android.application)
    alias(libs.plugins.kotlin.compose)
}

// The Firebase project of the notifications. Without the file the app builds
// and runs, but does not offer notifications.
if (file("google-services.json").exists()) apply(plugin = "com.google.gms.google-services")

// The Go side of the app lives in the repository around this Gradle build.
val repoRoot: File = rootDir.parentFile

// GomobileBind and ContentSnapshot are in buildSrc, the iOS build uses them too.
val goCore = tasks.register<GomobileBind>("goCore") {
    sources.from(
        fileTree(repoRoot) {
            include(goCoreSources)
            exclude("**/*_test.go")
        },
    )
    targets.set("android/arm,android/arm64,android/amd64")
    options.set(listOf("-androidapi", "26", "-javapkg", "sowiemark.us.schmubble"))
    androidHome.set(androidComponents.sdkComponents.sdkDirectory.map { it.asFile.path })
    repository.set(repoRoot)
    toolsDirectory.set(layout.buildDirectory.dir("gomobile/bin"))
    outputDirectory.set(layout.buildDirectory.dir("gomobile/android"))
    outputName.set("schmubble-core.aar")
}

val contentSnapshot = tasks.register<ContentSnapshot>("contentSnapshot") {
    sources.from(
        fileTree(repoRoot) {
            include(contentSnapshotSources)
            exclude("**/*_test.go")
        },
    )
    repository.set(repoRoot)
    outputDirectory.set(layout.buildDirectory.dir("generated/contentSnapshot"))
}

/** A value of local.properties, which is not committed. */
fun localProperty(name: String): String? {
    val file = rootProject.file("local.properties")
    if (!file.exists()) return null
    return Properties().apply { file.inputStream().use { load(it) } }.getProperty(name)
}

android {
    namespace = "sowiemark.us.schmubble.android"
    compileSdk {
        version = release(libs.versions.androidCompileSdk.get().toInt())
    }

    defaultConfig {
        applicationId = "sowiemark.us.schmubble"
        minSdk = libs.versions.androidMinSdk.get().toInt()
        targetSdk = libs.versions.androidTargetSdk.get().toInt()
        // Release builds get both from the release workflow.
        versionCode = providers.gradleProperty("schmubble.versionCode").orNull?.toInt() ?: 1
        versionName = providers.gradleProperty("schmubble.versionName").orNull ?: "0.1.0"
    }

    // The upload key of the release workflow, from the environment. Without
    // it release builds stay unsigned, for example on a developer machine.
    val keystore = providers.environmentVariable("SCHMUBBLE_KEYSTORE_FILE").orNull
    if (keystore != null) {
        signingConfigs {
            create("release") {
                storeFile = file(keystore)
                storePassword = providers.environmentVariable("SCHMUBBLE_KEYSTORE_PASSWORD").get()
                keyAlias = providers.environmentVariable("SCHMUBBLE_KEY_ALIAS").get()
                keyPassword = providers.environmentVariable("SCHMUBBLE_KEY_PASSWORD").get()
            }
        }
    }

    buildTypes {
        // The public server. For the backend of `make backend` on the
        // emulator set schmubble.serverUrl=http://10.0.2.2:8080 in
        // local.properties.
        val serverUrl = localProperty("schmubble.serverUrl") ?: "https://schmubble.sowiemark.us"
        debug {
            resValue("string", "default_server_url", serverUrl)
        }
        release {
            // The Go core and kotlinx.serialization would need keep rules first.
            isMinifyEnabled = false
            if (keystore != null) signingConfig = signingConfigs.getByName("release")
            resValue("string", "default_server_url", serverUrl)
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    buildFeatures {
        compose = true
        resValues = true
    }
}

androidComponents {
    onVariants { variant ->
        variant.sources.assets?.addGeneratedSourceDirectory(contentSnapshot, ContentSnapshot::outputDirectory)
    }
}

dependencies {
    implementation(project(":shared"))
    implementation(files(goCore.flatMap { it.output }))
    implementation(libs.androidx.activity.compose)
    implementation(libs.firebase.messaging)
    implementation(libs.kotlinx.coroutines.android)
}
