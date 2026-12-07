package sowiemark.us.schmubble.game

import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.IO
import kotlinx.coroutines.withContext
import kotlinx.serialization.builtins.ListSerializer
import kotlinx.serialization.json.Json
import sowiemark.us.schmubble.api.PlacementBody
import sowiemark.us.schmubble.api.RemoteBest
import sowiemark.us.schmubble.api.SchmubbleApi
import sowiemark.us.schmubble.api.SyncAttempt
import sowiemark.us.schmubble.api.SyncStatusCodes
import sowiemark.us.schmubble.core.Placement
import sowiemark.us.schmubble.db.SchmubbleDatabase
import kotlin.time.Instant

/** What a level sync did. */
data class LevelSyncReport(
    /** Attempts the server counted (or had counted before). */
    val sent: Int,
    /** Attempts the server did not count, by code, like "dictionary_expired". */
    val rejected: Map<String, Int>,
    /** Best moves that came from the server. */
    val received: Int,
    /** XP the server paid out for better medals. */
    val xp: Int = 0,
)

/**
 * Syncs the campaign with the account: first the attempts played on this
 * device go out (POST /levels/sync), then the best moves that changed on
 * the server come in (GET /levels/scores) and merge with the local ones by
 * maximum. Both directions are safe to repeat: attempts carry their own id,
 * and merging a best twice changes nothing.
 *
 * The level progress on the device belongs to one account at a time, see
 * [adopt].
 */
class LevelSync(private val database: SchmubbleDatabase) {
    private val play = database.playQueries
    private val settings = database.settingsQueries
    private val placementsJson = ListSerializer(Placement.serializer())
    private val json = Json { ignoreUnknownKeys = true }

    fun pendingAttempts(): Long = play.pendingAttemptCount().executeAsOne()

    /**
     * Makes the level progress on the device the one of [userId]. Progress
     * played without an account becomes the user's; progress of another
     * account is dropped, it is on the server already or never will be.
     */
    suspend fun adopt(userId: Long) = withContext(Dispatchers.IO) {
        database.transaction {
            val owner = settings.get(OWNER).executeAsOneOrNull()?.toLongOrNull()
            if (owner != null && owner != userId) clearProgress()
            settings.put(OWNER, userId.toString())
        }
    }

    /** Forgets the level progress, for example after the player logged out. */
    suspend fun reset() = withContext(Dispatchers.IO) {
        database.transaction {
            clearProgress()
            settings.remove(OWNER)
        }
    }

    suspend fun sync(api: SchmubbleApi): LevelSyncReport {
        var sent = 0
        var xp = 0
        val rejected = mutableMapOf<String, Int>()
        while (true) {
            val batch = withContext(Dispatchers.IO) { play.unsyncedAttempts().executeAsList() }.take(MAX_BATCH)
            if (batch.isEmpty()) break
            val results = api.syncLevels(batch.map { it.toSyncAttempt() })
            val byId = batch.associateBy { it.attempt_id }
            withContext(Dispatchers.IO) {
                database.transaction {
                    for (result in results) {
                        val attempt = byId[result.id] ?: continue
                        if (result.status == SyncStatusCodes.REJECTED) {
                            play.markSynced(2, result.id)
                            val code = result.code ?: "unknown"
                            rejected[code] = (rejected[code] ?: 0) + 1
                        } else {
                            play.markSynced(1, result.id)
                            sent++
                            xp += result.xpEarned
                        }
                        result.best?.let { merge(attempt.language, attempt.level, it) }
                    }
                    // An attempt the server did not answer would be sent forever.
                    for (attempt in batch) if (results.none { it.id == attempt.attempt_id }) play.markSynced(2, attempt.attempt_id)
                }
            }
        }

        var received = 0
        var cursor = withContext(Dispatchers.IO) { settings.get(SCORES_CURSOR).executeAsOneOrNull() }
        do {
            val page = api.scores(cursor)
            withContext(Dispatchers.IO) {
                database.transaction {
                    for (change in page.items) merge(change.language, change.level.toLong(), change.best)
                    settings.put(SCORES_CURSOR, page.cursor)
                }
            }
            received += page.items.size
            cursor = page.cursor
        } while (page.more)
        return LevelSyncReport(sent, rejected, received, xp)
    }

    private fun merge(language: String, level: Long, best: RemoteBest) {
        val placements = json.encodeToString(
            placementsJson,
            best.placements.map { Placement(it.row, it.column, it.letter, it.score, it.isJoker) },
        )
        val playedAt = Instant.parse(best.achievedAt).toEpochMilliseconds()
        // The server only keeps bests of the current position of a level, a
        // local best of another position is replaced, not merged.
        if (best.positionId.isNotEmpty()) play.dropBestOfOtherPosition(language, level, best.positionId)
        play.ensureBest(language, level, best.score.toLong(), placements, playedAt, best.positionId)
        play.mergeBest(
            attempts = best.attempts.toLong(),
            score = best.score.toLong(),
            played_at = playedAt,
            placements = placements,
            language = language,
            level = level,
        )
    }

    private fun clearProgress() {
        play.clearAttempts()
        play.clearBests()
        settings.remove(SCORES_CURSOR)
    }

    private fun sowiemark.us.schmubble.db.Level_attempt.toSyncAttempt() = SyncAttempt(
        id = attempt_id,
        language = language,
        level = level.toInt(),
        positionId = position_id,
        dictionaryId = dictionary_id,
        placements = json.decodeFromString(placementsJson, placements).map { PlacementBody(it.row, it.column, it.letter, it.isJoker) },
        playedAt = Instant.fromEpochMilliseconds(played_at).toString(),
    )

    private companion object {
        /** The most attempts the server takes per request. */
        const val MAX_BATCH = 100
        const val OWNER = "level_owner"
        const val SCORES_CURSOR = "scores_cursor"
    }
}
