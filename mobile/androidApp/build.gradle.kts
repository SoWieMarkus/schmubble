import java.io.File
import java.util.Properties
import javax.inject.Inject

plugins {
    alias(libs.plugins.android.application)
    alias(libs.plugins.kotlin.compose)
}

// The Go side of the app lives in the repository around this Gradle build.
val repoRoot: File = rootDir.parentFile

/**
 * Binds the Go core (mobile/core) to an .aar with gomobile. gomobile and
 * gobind are Go tools of the repository; gomobile needs gobind on the PATH
 * and the Android NDK in the SDK.
 */
abstract class GomobileBind : DefaultTask() {
    @get:InputFiles
    @get:PathSensitive(PathSensitivity.RELATIVE)
    abstract val sources: ConfigurableFileCollection

    @get:Input
    abstract val androidHome: Property<String>

    @get:Internal
    abstract val repository: DirectoryProperty

    @get:Internal
    abstract val toolsDirectory: DirectoryProperty

    @get:OutputFile
    abstract val aar: RegularFileProperty

    @get:Inject
    abstract val execOperations: ExecOperations

    @TaskAction
    fun bind() {
        val root = repository.get().asFile
        val tools = toolsDirectory.get().asFile.apply { mkdirs() }
        val suffix = if (System.getProperty("os.name").startsWith("Windows")) ".exe" else ""
        for (tool in listOf("gomobile", "gobind")) {
            execOperations.exec {
                workingDir = root
                commandLine("go", "build", "-o", File(tools, tool + suffix).path, "golang.org/x/mobile/cmd/$tool")
            }
        }
        execOperations.exec {
            workingDir = root
            environment("ANDROID_HOME", androidHome.get())
            // gomobile calls javac, take the JDK Gradle runs on.
            val javaHome = System.getProperty("java.home")
            environment("JAVA_HOME", javaHome)
            environment("PATH", listOf(tools.path, File(javaHome, "bin").path, System.getenv("PATH")).joinToString(File.pathSeparator))
            commandLine(
                File(tools, "gomobile$suffix").path, "bind",
                "-target=android/arm,android/arm64,android/amd64",
                "-androidapi", "26",
                "-javapkg", "sowiemark.us.schmubble",
                "-trimpath",
                "-o", aar.get().asFile.path,
                "./mobile/core",
            )
        }
    }
}

/** Writes the content the server serves under /content, bundled as the app's first content. */
abstract class ContentSnapshot : DefaultTask() {
    @get:InputFiles
    @get:PathSensitive(PathSensitivity.RELATIVE)
    abstract val sources: ConfigurableFileCollection

    @get:Internal
    abstract val repository: DirectoryProperty

    @get:OutputDirectory
    abstract val outputDirectory: DirectoryProperty

    @get:Inject
    abstract val execOperations: ExecOperations

    @TaskAction
    fun write() {
        execOperations.exec {
            workingDir = repository.get().asFile
            commandLine("go", "run", "./tools/content_snapshot", "-out", outputDirectory.get().dir("content").asFile.path)
        }
    }
}

val goCore = tasks.register<GomobileBind>("goCore") {
    sources.from(
        fileTree(repoRoot) {
            include("go.mod", "go.sum", "pkg/**/*.go", "mobile/core/**/*.go")
            exclude("**/*_test.go")
        },
    )
    androidHome.set(androidComponents.sdkComponents.sdkDirectory.map { it.asFile.path })
    repository.set(repoRoot)
    toolsDirectory.set(layout.buildDirectory.dir("gomobile/bin"))
    aar.set(layout.buildDirectory.file("gomobile/schmubble-core.aar"))
}

val contentSnapshot = tasks.register<ContentSnapshot>("contentSnapshot") {
    sources.from(
        fileTree(repoRoot) {
            include("go.mod", "assets/**", "internal/content/**", "pkg/content/**", "pkg/language/**", "tools/content_snapshot/**")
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
    implementation(files(goCore.flatMap { it.aar }))
    implementation(libs.androidx.activity.compose)
}
