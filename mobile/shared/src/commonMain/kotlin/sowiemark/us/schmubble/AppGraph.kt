package sowiemark.us.schmubble

import app.cash.sqldelight.db.SqlDriver
import io.ktor.client.HttpClient
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import okio.FileSystem
import okio.Path
import sowiemark.us.schmubble.account.Account
import sowiemark.us.schmubble.account.EventAwards
import sowiemark.us.schmubble.account.SSOResult
import sowiemark.us.schmubble.account.ProgressTracker
import sowiemark.us.schmubble.account.SecretStore
import sowiemark.us.schmubble.api.ApiException
import sowiemark.us.schmubble.api.User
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
import sowiemark.us.schmubble.game.LevelSync
import sowiemark.us.schmubble.game.OfflineGames
import sowiemark.us.schmubble.online.OnlineGames
import sowiemark.us.schmubble.online.PushNotifications
import sowiemark.us.schmubble.online.PushPlatform
import sowiemark.us.schmubble.online.Realtime
import sowiemark.us.schmubble.sync.Syncer

/** The objects of the app, created once by the platform. */
class AppGraph(
    native: NativeCore,
    driver: SqlDriver,
    fileSystem: FileSystem,
    contentDirectory: Path,
    bundled: BundledContent,
    val httpClient: HttpClient,
    secrets: SecretStore,
    /** The server the app talks to unless the player picks another one. */
    defaultServerUrl: String,
    /** Null on platforms without notifications. */
    pushPlatform: PushPlatform? = null,
) {
    /** Lives as long as the app: background syncs. */
    val scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)

    val core = GameCore(native)
    val database = SchmubbleDatabase(driver)
    val content = ContentRegistry(database, ContentStore(fileSystem, contentDirectory), bundled, core.version)
    val languages = Languages(content, core)
    val levels = Levels(content)
    val bots = Bots(content)
    val campaign = Campaign(database, languages, levels, core)
    val games = OfflineGames(database, languages, core)
    val account = Account(database, secrets, httpClient, defaultServerUrl)
    val levelSync = LevelSync(database)
    val sync = Syncer(account, content, levelSync, httpClient, scope)
    val online = OnlineGames(account, languages, core)
    val realtime = Realtime(account, httpClient, scope)
    val progress = ProgressTracker(database, account, scope)
    val eventAwards = EventAwards(account, scope)
    val push = PushNotifications(account, pushPlatform, database, scope)

    /** Why the last way through the login provider failed, until the UI has shown it. */
    val linkProblem = MutableStateFlow<Exception?>(null)

    /** Whether the account was just linked with the login provider, until the UI has shown it. */
    val linked = MutableStateFlow(false)

    /** Counts how often the account was linked, the settings load again then. */
    val links = MutableStateFlow(0)

    /** The page of a tapped notification, like /games/12, until the UI has opened it. */
    val openedPath = MutableStateFlow<String?>(null)

    private val prepareLock = Mutex()
    private var prepared = false

    /** Called once when the app starts: prepares the content, then syncs with the server. */
    fun start() {
        scope.launch {
            prepareContent()
            sync.syncNow()
        }
        push.start()
    }

    /**
     * Installs the bundled content and removes files nothing refers to
     * anymore: running games and unsynced attempts keep their dictionary.
     * Runs once per start, screens may call it before they read content.
     */
    suspend fun prepareContent() = prepareLock.withLock {
        if (prepared) return@withLock
        content.installBundled()
        content.collectGarbage(games.runningDictionaries() + campaign.pendingDictionaries())
        prepared = true
    }

    /**
     * After a login or registration: the level progress on the device
     * becomes the user's and syncs. The sync runs in the app's scope, the
     * login screen closes right away and would cancel it.
     */
    suspend fun signedIn(user: User) {
        levelSync.adopt(user.id)
        scope.launch { sync.syncNow() }
    }

    /** The platform opened the app with [link]: the way back from the login provider. */
    fun openLink(link: String) {
        scope.launch {
            try {
                when (val result = account.finishSSO(link)) {
                    is SSOResult.LoggedIn -> signedIn(result.user)
                    SSOResult.Linked -> {
                        links.update { it + 1 }
                        linked.value = true
                    }
                    null -> {}
                }
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                if (e is ApiException && e.unauthorized) account.expire()
                linkProblem.value = e
            }
        }
    }

    /** Tells the account the language chosen in the app, now or with the next connection. */
    fun sendLanguage() {
        scope.launch {
            try {
                account.sendLanguage()
            } catch (e: CancellationException) {
                throw e
            } catch (_: Exception) {
                // The next connection tries again.
            }
        }
    }

    /** After the account was deleted: forgets it and its level progress. */
    suspend fun accountDeleted() {
        account.deleted()
        levelSync.reset()
        sync.refreshPending()
    }

    /** Logs out and forgets the level progress of the account. */
    suspend fun signOut() {
        account.logout()
        levelSync.reset()
        sync.refreshPending()
    }
}
