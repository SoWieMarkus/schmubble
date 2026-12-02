package sowiemark.us.schmubble.account

import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.IO
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.launch
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.withContext
import sowiemark.us.schmubble.api.ProgressDto
import sowiemark.us.schmubble.api.UnlockItemDto
import sowiemark.us.schmubble.api.progress
import sowiemark.us.schmubble.db.SchmubbleDatabase

/** The player reached [to] from [from]; [unlocks] are the items of the levels in between. */
data class LevelUp(val from: Int, val to: Int, val unlocks: List<UnlockItemDto>)

/**
 * The XP and level of the logged in player, shared by every screen. It is
 * reloaded whenever XP may have changed: after a sync paid medals, after an
 * online game finished, when the live connection (re)opens. A level higher
 * than the last one the player saw becomes a [LevelUp] to celebrate once.
 */
class ProgressTracker(
    database: SchmubbleDatabase,
    private val account: Account,
    private val scope: CoroutineScope,
) {
    private val settings = database.settingsQueries
    private val lock = Mutex()

    private val _progress = MutableStateFlow<ProgressDto?>(null)
    val progress: StateFlow<ProgressDto?> = _progress

    private val _levelUp = MutableStateFlow<LevelUp?>(null)
    val levelUp: StateFlow<LevelUp?> = _levelUp

    init {
        // A new login loads the progress of its user, a logout forgets it.
        scope.launch {
            account.state.map { (it as? AccountState.LoggedIn)?.user?.id }.distinctUntilChanged().collect { id ->
                _progress.value = null
                _levelUp.value = null
                if (id != null) refresh()
            }
        }
    }

    /** Starts [refresh] in the background. */
    fun request() {
        scope.launch { refresh() }
    }

    /** Reloads the account and the progress from the server; offline it keeps what it has. */
    suspend fun refresh() = lock.withLock {
        val user = account.user ?: return@withLock
        try {
            val api = account.api()
            val me = api.me()
            val progress = api.progress()
            if (account.user?.id != user.id) return@withLock
            account.updated(me)
            _progress.value = progress
            noticeLevel(user.id, progress)
        } catch (e: CancellationException) {
            throw e
        } catch (_: Exception) {
            // No network or the session ended: the syncer and the screens handle that.
        }
    }

    fun dismissLevelUp() {
        _levelUp.value = null
    }

    private suspend fun noticeLevel(userId: Long, progress: ProgressDto) = withContext(Dispatchers.IO) {
        val key = "$SEEN_LEVEL:$userId"
        val seen = settings.get(key).executeAsOneOrNull()?.toIntOrNull()
        if (seen == progress.level) return@withContext
        settings.put(key, progress.level.toString())
        // The first level seen on this device is no news.
        if (seen == null || progress.level < seen) return@withContext
        val from = _levelUp.value?.from ?: seen
        val unlocks = progress.items.filter { it.level in (from + 1)..progress.level }.sortedBy { it.level }
        _levelUp.value = LevelUp(from, progress.level, unlocks)
    }

    private companion object {
        const val SEEN_LEVEL = "seen_level"
    }
}
