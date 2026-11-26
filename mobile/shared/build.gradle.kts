plugins {
    alias(libs.plugins.kotlin.multiplatform)
    alias(libs.plugins.android.kotlin.multiplatform.library)
    alias(libs.plugins.kotlin.compose)
    alias(libs.plugins.compose.multiplatform)
    alias(libs.plugins.kotlin.serialization)
    alias(libs.plugins.sqldelight)
}

// The Go side of the app lives in the repository around this Gradle build.
val repoRoot: File = rootDir.parentFile

// The Go core for iOS, bound with gomobile (GomobileBind is in buildSrc). It
// only builds on macOS with Xcode, the iOS targets need it.
val goCoreIos = tasks.register<GomobileBind>("goCoreIos") {
    sources.from(
        fileTree(repoRoot) {
            include(goCoreSources)
            exclude("**/*_test.go")
        },
    )
    targets.set("ios,iossimulator")
    options.set(listOf("-prefix", "Schmubble"))
    repository.set(repoRoot)
    toolsDirectory.set(layout.buildDirectory.dir("gomobile/bin"))
    outputDirectory.set(layout.buildDirectory.dir("gomobile/ios"))
    outputName.set("SchmubbleCore.xcframework")
}
val goCoreXcframework: File = layout.buildDirectory.dir("gomobile/ios/SchmubbleCore.xcframework").get().asFile

// The content snapshot for the iOS app, the Xcode build copies it into the
// app bundle as content/ (Android bundles its own as assets).
tasks.register<ContentSnapshot>("contentSnapshot") {
    sources.from(
        fileTree(repoRoot) {
            include(contentSnapshotSources)
            exclude("**/*_test.go")
        },
    )
    repository.set(repoRoot)
    outputDirectory.set(layout.buildDirectory.dir("generated/contentSnapshot"))
}

kotlin {
    android {
        namespace = "sowiemark.us.schmubble.shared"
        compileSdk = libs.versions.androidCompileSdk.get().toInt()
        minSdk = libs.versions.androidMinSdk.get().toInt()
        withHostTest {}
        // Compose resources (the fonts) are packed as Android assets.
        androidResources { enable = true }
        compilerOptions {
            jvmTarget.set(org.jetbrains.kotlin.gradle.dsl.JvmTarget.JVM_17)
        }
    }

    // The iOS app (mobile/iosApp) links Shared.framework. It is dynamic and
    // carries the Go core, so Xcode only needs this one framework.
    listOf(
        iosArm64() to "ios-arm64",
        iosSimulatorArm64() to "ios-arm64_x86_64-simulator",
    ).forEach { (target, slice) ->
        val frameworks = goCoreXcframework.resolve(slice).path
        target.compilations.getByName("main").cinterops.create("schmubbleCore") {
            definitionFile.set(project.file("src/nativeInterop/cinterop/schmubbleCore.def"))
            // The gomobile framework is a clang module (modules = in the .def).
            compilerOpts("-fmodules", "-F$frameworks")
        }
        target.binaries.all {
            linkerOpts("-F$frameworks", "-framework", "SchmubbleCore", "-lresolv")
        }
        target.binaries.framework {
            baseName = "Shared"
            isStatic = false
        }
    }

    sourceSets {
        commonMain.dependencies {
            api(libs.compose.runtime)
            api(libs.compose.foundation)
            api(libs.compose.ui)
            implementation(libs.compose.components.resources)
            implementation(libs.compose.ui.backhandler)
            api(libs.androidx.lifecycle.viewmodel.compose)
            api(libs.androidx.lifecycle.runtime.compose)
            api(libs.kotlinx.coroutines.core)
            implementation(libs.kotlinx.serialization.json)
            implementation(libs.kotlinx.datetime)
            implementation(libs.androidx.navigation.compose)
            api(libs.ktor.client.core)
            api(libs.sqldelight.runtime)
            implementation(libs.sqldelight.coroutines)
            api(libs.okio)
            implementation(libs.coil.compose)
            implementation(libs.coil.network.ktor)
            implementation(libs.coil.svg)
        }
        commonTest.dependencies {
            implementation(kotlin("test"))
            implementation(libs.kotlinx.coroutines.test)
            implementation(libs.ktor.client.mock)
            implementation(libs.okio.fakefilesystem)
        }
        androidMain.dependencies {
            implementation(libs.sqldelight.android.driver)
            implementation(libs.ktor.client.okhttp)
            implementation(libs.kotlinx.coroutines.android)
        }
        iosMain.dependencies {
            implementation(libs.sqldelight.native.driver)
            implementation(libs.ktor.client.darwin)
        }
        getByName("androidHostTest").dependencies {
            implementation(libs.sqldelight.sqlite.driver)
        }
    }
}

tasks.matching { it.name.startsWith("cinteropSchmubbleCore") }.configureEach { dependsOn(goCoreIos) }

compose.resources {
    packageOfResClass = "sowiemark.us.schmubble.resources"
}

sqldelight {
    databases {
        create("SchmubbleDatabase") {
            packageName.set("sowiemark.us.schmubble.db")
        }
    }
}
