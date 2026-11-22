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
import sowiemark.us.schmubble.game.Bots
import sowiemark.us.schmubble.game.Campaign
import sowiemark.us.schmubble.game.OfflineGames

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
    val bots = Bots(content)
    val campaign = Campaign(database, languages, levels, core)
    val games = OfflineGames(database, languages, core)

    /**
     * Installs the bundled content and removes files nothing refers to
     * anymore: running games and unsynced attempts keep their dictionary.
     */
    suspend fun prepareContent() {
        content.installBundled()
        content.collectGarbage(games.runningDictionaries() + campaign.pendingDictionaries())
    }
}
