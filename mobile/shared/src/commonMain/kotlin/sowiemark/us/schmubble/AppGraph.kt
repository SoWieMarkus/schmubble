package sowiemark.us.schmubble

import app.cash.sqldelight.db.SqlDriver
import io.ktor.client.HttpClient
import okio.FileSystem
import okio.Path
import sowiemark.us.schmubble.content.BundledContent
import sowiemark.us.schmubble.content.ContentRegistry
import sowiemark.us.schmubble.content.ContentStore
import sowiemark.us.schmubble.content.Languages
import sowiemark.us.schmubble.content.Levels
import sowiemark.us.schmubble.core.GameCore
import sowiemark.us.schmubble.core.NativeCore
import sowiemark.us.schmubble.db.SchmubbleDatabase

/** The objects of the app, created once by the platform. */
class AppGraph(
    native: NativeCore,
    driver: SqlDriver,
    fileSystem: FileSystem,
    contentDirectory: Path,
    bundled: BundledContent,
    val httpClient: HttpClient,
) {
    val core = GameCore(native)
    val database = SchmubbleDatabase(driver)
    val content = ContentRegistry(database, ContentStore(fileSystem, contentDirectory), bundled, core.version)
    val languages = Languages(content, core)
    val levels = Levels(content)
}
