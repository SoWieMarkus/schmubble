package sowiemark.us.schmubble.api

import io.ktor.client.request.parameter
import io.ktor.http.encodeURLPathPart
import kotlinx.serialization.Serializable
import sowiemark.us.schmubble.core.PreviewResult
import sowiemark.us.schmubble.core.Word

// The daily challenges, see the swagger docs of internal/daily. They are
// played online only: the position of a day is not known before it starts.

@Serializable
data class DailyBestDto(
    val score: Int,
    val attempts: Int = 1,
    val placements: List<BoardTileDto> = emptyList(),
    val achievedAt: String = "",
)

@Serializable
data class EventNameDto(val en: String, val de: String = en) {
    fun of(code: String): String = if (code == "de") de else en
}

@Serializable
data class EventDayDto(val id: String, val name: EventNameDto, val day: Int, val days: Int = 0)

@Serializable
data class StreakDto(
    val current: Int = 0,
    val longest: Int = 0,
    val playedToday: Boolean = false,
    val freezeAvailable: Boolean = false,
    /** The last 7 days, oldest first, ending today. */
    val days: List<StreakDayDto> = emptyList(),
)

@Serializable
data class StreakDayDto(
    val date: String,
    val state: String = StreakDayStates.NONE,
    /** Name of the icon of the event of the day. Draw iconPaths instead. */
    val icon: String? = null,
    /** SVG paths of the icon of the event of the day, shown instead of the flame when played. */
    val iconPaths: List<String> = emptyList(),
)

/** Day states, see StreakDayResponse.state. */
object StreakDayStates {
    const val PLAYED = "played"
    const val FROZEN = "frozen"
    const val MISSED = "missed"
    const val NONE = "none"
    const val OPEN = "open"
}

@Serializable
data class DailyCardDto(
    val language: String,
    val date: String,
    val available: Boolean = false,
    val event: EventDayDto? = null,
    val best: DailyBestDto? = null,
    val solutionScore: Int = 0,
    /** XP the day paid with this challenge once it was over. */
    val xpEarned: Int = 0,
) {
    /** Whether I found the best possible move. Never known for today. */
    val foundBest: Boolean get() = best != null && solutionScore > 0 && best.score >= solutionScore
}

/** Event states, see EventResponse.status. */
object EventStates {
    const val UPCOMING = "upcoming"
    const val ACTIVE = "active"
    const val COMPLETED = "completed"
    const val FAILED = "failed"
}

@Serializable
data class DailyEventDto(
    val id: String,
    val name: EventNameDto,
    val from: String,
    val to: String,
    val skin: String = "",
    /** Name of the icon of the event, null for the default one. Draw iconPaths instead. */
    val icon: String? = null,
    /** SVG paths of the icon of the event, empty for the default gift. */
    val iconPaths: List<String> = emptyList(),
    val status: String = EventStates.ACTIVE,
    val played: Int = 0,
    val total: Int = 0,
    val missed: Int = 0,
    val awarded: Boolean = false,
    val justAwarded: Boolean = false,
)

@Serializable
data class DailyOverviewDto(
    val today: String,
    val nextAt: String = "",
    val challenges: List<DailyCardDto> = emptyList(),
    val yesterday: List<DailyCardDto> = emptyList(),
    val streak: StreakDto = StreakDto(),
    val events: List<DailyEventDto> = emptyList(),
)

/** The challenges of a month in every language, days without one are missing. */
@Serializable
data class DailyCalendarDto(
    /** YYYY-MM. */
    val month: String,
    /** Day of the earliest challenge, there is nothing before it. */
    val first: String,
    val days: List<DailyCardDto> = emptyList(),
)

@Serializable
data class DailyBoardDto(val width: Int, val height: Int, val layout: List<String>, val tiles: List<BoardTileDto> = emptyList())

@Serializable
data class DailySolutionDto(val score: Int, val placements: List<BoardTileDto> = emptyList(), val words: List<String> = emptyList())

@Serializable
data class DailyResultDto(
    val rank: Int,
    val betterThan: Int,
    /** Percent of all players who found the best move; null when I did not, am the only player or the server is older. */
    val foundBest: Int? = null,
)

@Serializable
data class DailyChallengeDto(
    val language: String,
    val date: String,
    val event: EventDayDto? = null,
    val board: DailyBoardDto,
    val rack: List<TileDto>,
    val best: DailyBestDto? = null,
    val revealed: Boolean = false,
    val solution: DailySolutionDto? = null,
    val players: Int = 0,
    val result: DailyResultDto? = null,
)

@Serializable
data class DailyAttemptDto(
    val score: Int,
    val words: List<Word> = emptyList(),
    val newBest: Boolean = false,
    val best: DailyBestDto,
    val awarded: List<String> = emptyList(),
)

@Serializable
data class DailyRankingDto(
    val rank: Int,
    val user: UserSummary,
    val score: Int,
    /** The move that reached the score, empty from older servers. */
    val placements: List<BoardTileDto> = emptyList(),
    /** The words of the move, main word first; empty from older servers. */
    val words: List<String> = emptyList(),
    val achievedAt: String = "",
    val me: Boolean = false,
)

private fun dailyPath(language: String, date: String) = "/daily/${language.encodeURLPathPart()}/${date.encodeURLPathPart()}"

suspend fun SchmubbleApi.daily(): DailyOverviewDto = get("/daily", DailyOverviewDto.serializer())

/** The challenges of a month (YYYY-MM) up to today. Older servers do not know it. */
suspend fun SchmubbleApi.dailyCalendar(month: String): DailyCalendarDto =
    get("/daily/calendar", DailyCalendarDto.serializer()) { parameter("month", month) }

suspend fun SchmubbleApi.dailyChallenge(language: String, date: String): DailyChallengeDto =
    get(dailyPath(language, date), DailyChallengeDto.serializer())

suspend fun SchmubbleApi.dailyPreview(language: String, date: String, placements: List<PlacementBody>): PreviewResult =
    post("${dailyPath(language, date)}/preview", PreviewBody(placements), PreviewBody.serializer(), PreviewResult.serializer())

suspend fun SchmubbleApi.dailyAttempt(language: String, date: String, placements: List<PlacementBody>): DailyAttemptDto =
    post("${dailyPath(language, date)}/attempts", PreviewBody(placements), PreviewBody.serializer(), DailyAttemptDto.serializer())

suspend fun SchmubbleApi.dailyFriends(language: String, date: String): List<DailyRankingDto> =
    get("${dailyPath(language, date)}/friends", ItemList.serializer(DailyRankingDto.serializer())).items
