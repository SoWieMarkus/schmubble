package sowiemark.us.schmubble.android

import android.app.Application
import okio.FileSystem
import okio.Path.Companion.toOkioPath
import sowiemark.us.schmubble.AppGraph
import sowiemark.us.schmubble.account.KeystoreSecretStore
import sowiemark.us.schmubble.androidDatabaseDriver
import sowiemark.us.schmubble.androidHttpClient
import sowiemark.us.schmubble.content.BundledContent

class SchmubbleApplication : Application() {
    val push by lazy { FirebasePush(this) }

    val graph: AppGraph by lazy {
        AppGraph(
            native = GoNativeCore,
            driver = androidDatabaseDriver(this),
            fileSystem = FileSystem.SYSTEM,
            contentDirectory = filesDir.resolve("content").toOkioPath(),
            // The content snapshot the build bundles as assets/content.
            bundled = BundledContent { path -> assets.open("content/$path").use { it.readBytes() } },
            httpClient = androidHttpClient(),
            secrets = KeystoreSecretStore(this),
            defaultServerUrl = getString(R.string.default_server_url),
            pushPlatform = push,
        )
    }

    override fun onCreate() {
        super.onCreate()
        graph.start()
    }
}
