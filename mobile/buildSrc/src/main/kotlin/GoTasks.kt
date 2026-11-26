import org.gradle.api.DefaultTask
import org.gradle.api.file.ConfigurableFileCollection
import org.gradle.api.file.DirectoryProperty
import org.gradle.api.file.RegularFile
import org.gradle.api.provider.ListProperty
import org.gradle.api.provider.Property
import org.gradle.api.provider.Provider
import org.gradle.api.tasks.Input
import org.gradle.api.tasks.InputFiles
import org.gradle.api.tasks.Internal
import org.gradle.api.tasks.Optional
import org.gradle.api.tasks.OutputDirectory
import org.gradle.api.tasks.PathSensitive
import org.gradle.api.tasks.PathSensitivity
import org.gradle.api.tasks.TaskAction
import org.gradle.process.ExecOperations
import java.io.File
import javax.inject.Inject

/**
 * Binds the Go core (mobile/core) with gomobile: an .aar for Android, an
 * .xcframework for iOS. gomobile and gobind are Go tools of the repository;
 * gomobile needs gobind on the PATH, for Android also the NDK in the SDK.
 */
abstract class GomobileBind : DefaultTask() {
    @get:InputFiles
    @get:PathSensitive(PathSensitivity.RELATIVE)
    abstract val sources: ConfigurableFileCollection

    /** The -target of gomobile bind, for example "ios,iossimulator". */
    @get:Input
    abstract val targets: Property<String>

    /** More flags of gomobile bind, before the package. */
    @get:Input
    abstract val options: ListProperty<String>

    /** The Android SDK, only for Android targets. */
    @get:Input
    @get:Optional
    abstract val androidHome: Property<String>

    @get:Internal
    abstract val repository: DirectoryProperty

    @get:Internal
    abstract val toolsDirectory: DirectoryProperty

    @get:OutputDirectory
    abstract val outputDirectory: DirectoryProperty

    /** The file name of the binding in [outputDirectory], like "schmubble-core.aar". */
    @get:Input
    abstract val outputName: Property<String>

    /** The binding: a file (.aar) or a directory (.xcframework), by its path. */
    @get:Internal
    val output: Provider<RegularFile>
        get() = outputDirectory.zip(outputName) { directory, name -> directory.file(name) }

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
        val out = outputDirectory.get().file(outputName.get()).asFile
        out.deleteRecursively()
        execOperations.exec {
            workingDir = root
            androidHome.orNull?.let { environment("ANDROID_HOME", it) }
            // gomobile calls javac for Android, take the JDK Gradle runs on.
            val javaHome = System.getProperty("java.home")
            environment("JAVA_HOME", javaHome)
            environment("PATH", listOf(tools.path, File(javaHome, "bin").path, System.getenv("PATH")).joinToString(File.pathSeparator))
            commandLine(
                listOf(File(tools, "gomobile$suffix").path, "bind", "-target=${targets.get()}") +
                    options.get() +
                    listOf("-trimpath", "-o", out.path, "./mobile/core"),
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

/** The Go sources the binding of mobile/core depends on. */
val goCoreSources = listOf("go.mod", "go.sum", "pkg/**/*.go", "mobile/core/**/*.go")

/** The sources the content snapshot depends on. */
val contentSnapshotSources =
    listOf("go.mod", "assets/**", "internal/content/**", "pkg/content/**", "pkg/language/**", "tools/content_snapshot/**")
