@file:OptIn(ExperimentalForeignApi::class)

package sowiemark.us.schmubble

import androidx.compose.ui.window.ComposeUIViewController
import kotlinx.cinterop.ExperimentalForeignApi
import okio.FileSystem
import okio.Path.Companion.toPath
import platform.Foundation.NSApplicationSupportDirectory
import platform.Foundation.NSBundle
import platform.Foundation.NSFileManager
import platform.Foundation.NSURL
import platform.Foundation.NSUserDomainMask
import platform.UIKit.UIViewController
import sowiemark.us.schmubble.account.KeychainSecretStore
import sowiemark.us.schmubble.content.BundledContent
import sowiemark.us.schmubble.core.GoNativeCore
import sowiemark.us.schmubble.ui.App

/** The public server, unless Info.plist names another one (SchmubbleServerURL). */
private const val DEFAULT_SERVER_URL = "https://schmubble.sowiemark.us"

/** The objects of the app, created on first use and kept for the life of the process. */
private val graph: AppGraph by lazy {
    val bundle = NSBundle.mainBundle
    val support = NSFileManager.defaultManager
        .URLsForDirectory(NSApplicationSupportDirectory, NSUserDomainMask)
        .first() as NSURL
    val contentDirectory = support.path!!.toPath() / "content"
    FileSystem.SYSTEM.createDirectories(contentDirectory)
    // The content snapshot the Xcode build copies into the bundle as content/.
    val bundled = bundle.resourcePath!!.toPath() / "content"
    AppGraph(
        native = GoNativeCore,
        driver = iosDatabaseDriver(),
        fileSystem = FileSystem.SYSTEM,
        contentDirectory = contentDirectory,
        bundled = BundledContent { path -> FileSystem.SYSTEM.read(bundled / path) { readByteArray() } },
        httpClient = iosHttpClient(),
        secrets = KeychainSecretStore(),
        defaultServerUrl = (bundle.objectForInfoDictionaryKey("SchmubbleServerURL") as? String)
            ?.takeIf { it.isNotBlank() } ?: DEFAULT_SERVER_URL,
    ).also { it.start() }
}

/**
 * The view controller of the shared UI, called by the iOS app. [onDarkTheme]
 * tells the app the theme, so it can color the status bar.
 */
@Suppress("FunctionName", "unused")
fun MainViewController(onDarkTheme: (Boolean) -> Unit): UIViewController =
    ComposeUIViewController { App(graph, onDarkTheme) }

/** The iOS app was opened with [url], see AppGraph.openLink. */
@Suppress("unused")
fun openLink(url: String) = graph.openLink(url)
