package sowiemark.us.schmubble.sync

import io.ktor.client.HttpClient
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import sowiemark.us.schmubble.account.Account
import sowiemark.us.schmubble.api.ApiException
import sowiemark.us.schmubble.content.ContentHttpException
import sowiemark.us.schmubble.content.ContentRegistry
import sowiemark.us.schmubble.content.KtorContentApi
import sowiemark.us.schmubble.content.SyncOutcome
import sowiemark.us.schmubble.game.LevelSync
import kotlin.time.Clock
import kotlin.time.Instant

enum class SyncProblem {
    /** The server could not be reached. Everything keeps working offline. */
    Offline,

    /** The server needs a newer app for its content. */
    UpdateRequired,

    /** The server ended the session, the player has to log in again. */
    SessionExpired,

    /** The server answered with an error. */
    Failed,
}

data class SyncStatus(
    val running: Boolean = false,
    /** When the last sync finished without a problem. */
    val lastSynced: Instant? = null,
    val problem: SyncProblem? = null,
    /** Details of [problem] for [SyncProblem.Failed]. */
    val message: String? = null,
    /** Level attempts that still wait for the server. */
    val pending: Long = 0,
    /** Attempts the server rejected in the last sync, by code. */
    val rejected: Map<String, Int> = emptyMap(),
    /** XP the last sync earned with medals of levels played offline. */
    val xpEarned: Int = 0,
)

/**
 * Brings the device up to date with the server: the content (dictionaries,
 * levels, bots) for everyone, the level progress for a logged in player.
 * One sync runs at a time; a failed one leaves everything as it was, the
 * next one picks up from there.
 */
class Syncer(
    private val account: Account,
    private val content: ContentRegistry,
    private val levelSync: LevelSync,
    private val httpClient: HttpClient,
    private val scope: CoroutineScope,
    private val clock: Clock = Clock.System,
) {
    private val mutex = Mutex()
    private val _status = MutableStateFlow(SyncStatus(pending = levelSync.pendingAttempts()))
    val status: StateFlow<SyncStatus> = _status

    /** Starts a sync in the background unless one is running. */
    fun request() {
        if (mutex.isLocked) return
        scope.launch { syncNow() }
    }

    /** Recounts the attempts waiting for the server, after a level was played. */
    fun refreshPending() = _status.update { it.copy(pending = levelSync.pendingAttempts()) }

    suspend fun syncNow(): SyncStatus = mutex.withLock {
        _status.update { it.copy(running = true) }
        // A sync cancelled with the screen that started it must not leave
        // the status running.
        try {
            runSync()
        } finally {
            if (_status.value.running) _status.update { it.copy(running = false) }
        }
    }

    private suspend fun runSync(): SyncStatus {
        val result = try {
            val outcome = content.sync(KtorContentApi(httpClient, account.serverUrl))
            if (outcome is SyncOutcome.UpdateRequired) {
                SyncStatus(problem = SyncProblem.UpdateRequired)
            } else {
                val report = if (account.user != null) levelSync.sync(account.api()) else null
                // The balance of the account changed with the medals.
                if (report != null && report.xp > 0) account.updated(account.api().me())
                SyncStatus(lastSynced = clock.now(), rejected = report?.rejected.orEmpty(), xpEarned = report?.xp ?: 0)
            }
        } catch (e: CancellationException) {
            throw e
        } catch (e: ApiException) {
            if (e.unauthorized) {
                account.expire()
                SyncStatus(problem = SyncProblem.SessionExpired)
            } else {
                SyncStatus(problem = SyncProblem.Failed, message = e.message)
            }
        } catch (e: ContentHttpException) {
            SyncStatus(problem = SyncProblem.Failed, message = e.message)
        } catch (e: Exception) {
            // Connection errors of the engine: no network, no server.
            SyncStatus(problem = SyncProblem.Offline, message = e.message)
        }
        val previous = _status.value
        val next = result.copy(
            running = false,
            lastSynced = result.lastSynced ?: previous.lastSynced,
            pending = levelSync.pendingAttempts(),
        )
        _status.value = next
        return next
    }
}
