package sowiemark.us.schmubble.game

import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.IO
import kotlinx.coroutines.withContext
import kotlinx.serialization.builtins.ListSerializer
import kotlinx.serialization.json.Json
import sowiemark.us.schmubble.content.Languages
import sowiemark.us.schmubble.content.Level
import sowiemark.us.schmubble.content.Levels
import sowiemark.us.schmubble.content.Thresholds
import sowiemark.us.schmubble.core.GameCore
import sowiemark.us.schmubble.core.Placement
import sowiemark.us.schmubble.core.PreviewRequest
import sowiemark.us.schmubble.core.PreviewResult
import sowiemark.us.schmubble.db.SchmubbleDatabase
import kotlin.time.Clock
import kotlin.time.Instant
import kotlin.uuid.ExperimentalUuidApi
import kotlin.uuid.Uuid

/** The reward for the score of a move, see pkg/level. */
enum class Medal { None, Bronze, Silver, Gold, Champion }

fun Thresholds.medal(score: Int): Medal = when {
    score >= champion -> Medal.Champion
    score >= gold -> Medal.Gold
    score >= silver -> Medal.Silver
    score >= bronze -> Medal.Bronze
    else -> Medal.None
}

/** Points of the medal towards the campaign progress: 0 for none, 1 (bronze) to 4 (champion). */
val Medal.points: Int get() = ordinal

/**
 * Share of all medal points earned over the levels, 0 to 1, like medalProgress
 * in website/src/lib/medals.ts: the sum of the points / (4 × number of levels).
 */
fun medalProgress(medals: List<Medal>): Float {
    if (medals.isEmpty()) return 0f
    return medals.sumOf { it.points }.toFloat() / (Medal.Champion.points * medals.size)
}

/** The best move of the player in a level on this device. */
data class Best(val score: Int, val medal: Medal, val attempts: Int, val placements: List<Placement>, val playedAt: Instant)

data class LevelSummary(val level: Level, val best: Best?) {
    val medal: Medal get() = best?.medal ?: Medal.None
}

/** Orders of the level list, like LevelSort in website/src/lib/medals.ts. */
enum class LevelSort { Number, Best, Worst }

/**
 * The levels in the order of [sort]. Best: highest medal first. Worst: levels
 * not played yet first, then the played levels with the lowest medal first. Levels with the same medal keep their number order.
 */
fun List<LevelSummary>.sortedFor(sort: LevelSort): List<LevelSummary> = when (sort) {
    LevelSort.Number -> sortedBy { it.level.number }
    LevelSort.Best -> sortedWith(compareByDescending<LevelSummary> { it.medal.points }.thenBy { it.level.number })
    LevelSort.Worst -> sortedWith(
        compareBy<LevelSummary> { it.best != null }.thenBy { it.medal.points }.thenBy { it.level.number },
    )
}

/** Outcome of a played move. */
sealed interface AttemptResult {
    data class Played(val score: Int, val medal: Medal, val newBest: Boolean, val best: Best) : AttemptResult

    /** The move breaks the rules and is not counted. */
    data class Invalid(val preview: PreviewResult) : AttemptResult
}

/**
 * The single player campaign, playable offline. Moves are checked by the Go
 * core with the current dictionary and recorded twice: as an attempt for
 * the sync with the server, named by a random id, and in the local best of
 * the level (highest score, of equal scores the earlier move).
 */
class Campaign(
    private val database: SchmubbleDatabase,
    private val languages: Languages,
    private val levels: Levels,
    private val core: GameCore,
    private val clock: Clock = Clock.System,
) {
    private val queries = database.playQueries
    private val placementsJson = ListSerializer(Placement.serializer())
    private val json = Json { ignoreUnknownKeys = true }

    suspend fun levels(language: String): List<LevelSummary> {
        val bests = withContext(Dispatchers.IO) {
            queries.bests(language).executeAsList().associateBy { it.level.toInt() }
        }
        return levels.list(language).map { level ->
            // A best of another position belongs to a level that got a new
            // position under the same number, it says nothing about this one.
            val stored = bests[level.number]?.takeIf { it.position_id == level.positionId }
            LevelSummary(level, stored?.let { best(level, it.score.toInt(), it.attempts.toInt(), it.placements, it.played_at) })
        }
    }

    suspend fun level(language: String, number: Int): LevelSummary? = levels(language).firstOrNull { it.level.number == number }

    suspend fun preview(language: String, level: Level, placements: List<Placement>): PreviewResult =
        core.preview(languages.current(language), PreviewRequest(level.position, placements))

    @OptIn(ExperimentalUuidApi::class)
    suspend fun play(language: String, level: Level, placements: List<Placement>): AttemptResult {
        val dictionary = languages.current(language)
        val preview = core.preview(dictionary, PreviewRequest(level.position, placements))
        if (!preview.valid) return AttemptResult.Invalid(preview)

        val now = clock.now().toEpochMilliseconds()
        val encoded = json.encodeToString(placementsJson, placements)
        val before = withContext(Dispatchers.IO) {
            database.transactionWithResult {
                queries.dropBestOfOtherPosition(language, level.number.toLong(), level.positionId)
                val before = queries.best(language, level.number.toLong()).executeAsOneOrNull()
                queries.recordAttempt(
                    Uuid.random().toString(), language, level.number.toLong(), level.positionId, dictionary,
                    encoded, preview.score.toLong(), now,
                )
                queries.ensureBest(language, level.number.toLong(), preview.score.toLong(), encoded, now, level.positionId)
                queries.updateBest(preview.score.toLong(), now, encoded, language, level.number.toLong())
                before
            }
        }
        val after = withContext(Dispatchers.IO) { queries.best(language, level.number.toLong()).executeAsOne() }
        return AttemptResult.Played(
            score = preview.score,
            medal = level.thresholds.medal(preview.score),
            newBest = before == null || preview.score > before.score,
            best = best(level, after.score.toInt(), after.attempts.toInt(), after.placements, after.played_at),
        )
    }

    /** Dictionaries of attempts that still wait for the sync, they must stay installed. */
    fun pendingDictionaries(): Set<String> = queries.unsyncedAttemptDictionaries().executeAsList().toSet()

    private fun best(level: Level, score: Int, attempts: Int, placements: String, playedAt: Long) = Best(
        score = score,
        medal = level.thresholds.medal(score),
        attempts = attempts,
        placements = json.decodeFromString(placementsJson, placements),
        playedAt = Instant.fromEpochMilliseconds(playedAt),
    )
}
