package sowiemark.us.schmubble.api

import io.ktor.client.request.parameter
import io.ktor.http.HttpMethod
import io.ktor.http.encodeURLParameter
import kotlinx.serialization.Serializable
import sowiemark.us.schmubble.core.Assists
import sowiemark.us.schmubble.core.GameModes
import sowiemark.us.schmubble.core.PreviewResult
import sowiemark.us.schmubble.core.Word

// The game routes of the server (/games, /bots, /boards, /friends), see the
// swagger docs of internal/game, internal/meta and internal/friend.

@Serializable
data class UserSummary(
    val id: Long,
    val username: String,
    val displayName: String,
    val avatar: String = "default",
    val skin: String = "default",
)

@Serializable
data class TileDto(val letter: String, val score: Int = 0, val isJoker: Boolean = false)

@Serializable
data class BoardTileDto(
    val row: Int,
    val column: Int,
    val letter: String,
    val score: Int = 0,
    val isJoker: Boolean = false,
    val turnNumber: Int = 0,
)

@Serializable
data class BoardDto(val width: Int, val height: Int, val layout: List<String>, val tiles: List<BoardTileDto>)

object InviteStatus {
    const val PENDING = "pending"
    const val ACCEPTED = "accepted"
    const val DECLINED = "declined"
}

@Serializable
data class PlayerDto(
    val id: Long,
    val seat: Int,
    /** A human player; null for bots and deleted accounts. */
    val user: UserSummary? = null,
    /** The level of a bot. */
    val bot: String? = null,
    val botId: String? = null,
    val botName: String? = null,
    val skin: String = "default",
    val inviteStatus: String = InviteStatus.ACCEPTED,
    val active: Boolean = true,
    val score: Int = 0,
    val finalAdjustment: Int = 0,
    val rackCount: Int = 0,
    val won: Boolean = false,
    /** Whether the human player is connected right now; null for bots and deleted accounts. */
    val online: Boolean? = null,
) {
    val name: String get() = user?.displayName ?: botName ?: bot?.let { "Bot ($it)" } ?: "Deleted player"
}

object MoveTypes {
    const val PLACE = "place"
    const val EXCHANGE = "exchange"
    const val PASS = "pass"
    const val FORFEIT = "forfeit"
}

@Serializable
data class MoveDto(
    val turnNumber: Int,
    val playerId: Long,
    val type: String,
    val score: Int = 0,
    val words: List<Word> = emptyList(),
    val createdAt: String = "",
    val placements: List<BoardTileDto> = emptyList(),
    val exchangedCount: Int = 0,
    /** The server gave up for the player because the turn timed out. */
    val timedOut: Boolean = false,
    /** Whether [moveAnalysis] works for the move; false from servers before there was an analysis. */
    val analyzable: Boolean = false,
)

/** What was possible at a move of a finished game, see GET /games/{id}/moves/{turn}/analysis. */
@Serializable
data class MoveAnalysisDto(
    /** The rack of the player before the move. */
    val rack: List<TileDto> = emptyList(),
    /** The placement with the most points, null when no word could be placed. */
    val best: BestMoveDto? = null,
)

@Serializable
data class BestMoveDto(val score: Int, val words: List<Word> = emptyList(), val placements: List<BoardTileDto> = emptyList())

object GameStates {
    const val WAITING = "waiting_for_players"
    const val IN_PROGRESS = "in_progress"
    const val ABANDONED = "abandoned"
    const val COMPLETED = "completed"
}

/** A game as its player sees it. */
@Serializable
data class GameDto(
    val id: Long,
    val language: String,
    /** The dictionary the game is played with; empty from servers before it was added. */
    val dictionaryId: String = "",
    val state: String,
    val version: Long,
    val players: List<PlayerDto>,
    val currentPlayerId: Long? = null,
    val myPlayerId: Long = 0,
    /** One of [GameModes]; classic from servers before there were modes. */
    val mode: String = GameModes.CLASSIC,
    val creatorPlayerId: Long? = null,
    val assists: Assists = Assists(),
    val board: BoardDto,
    val rack: List<TileDto> = emptyList(),
    val bagCount: Int = 0,
    val lastMove: MoveDto? = null,
    /** When the game is given up for the human on turn unless they move (ISO 8601); null when a bot or nobody is on turn. */
    val forfeitAt: String? = null,
) {
    val me: PlayerDto? get() = players.firstOrNull { it.id == myPlayerId }
    val myTurn: Boolean get() = state == GameStates.IN_PROGRESS && currentPlayerId == myPlayerId

    /** Whether the game screen marks [player] as online, offline or bot: every other player still in an open game. */
    fun showsPresence(player: PlayerDto): Boolean =
        player.id != myPlayerId && player.active && player.inviteStatus != InviteStatus.DECLINED &&
            (state == GameStates.IN_PROGRESS || state == GameStates.WAITING)

    /** This game with the online flag of [userId]'s player set; the same game when they do not play in it. */
    fun withPresence(userId: Long, online: Boolean): GameDto =
        if (players.none { it.user?.id == userId && it.online != online }) this
        else copy(players = players.map { if (it.user?.id == userId) it.copy(online = online) else it })
}

@Serializable
data class GameSummaryDto(
    val id: Long,
    val language: String,
    val state: String,
    val version: Long,
    val updatedAt: String = "",
    val players: List<PlayerDto>,
    val currentPlayerId: Long? = null,
    val creatorPlayerId: Long? = null,
    val myPlayerId: Long = 0,
    /** One of [GameModes]; classic from servers before there were modes. */
    val mode: String = GameModes.CLASSIC,
    /** When the game is given up for the human on turn unless they move (ISO 8601); null when a bot or nobody is on turn. */
    val forfeitAt: String? = null,
) {
    val me: PlayerDto? get() = players.firstOrNull { it.id == myPlayerId }
    val myTurn: Boolean get() = state == GameStates.IN_PROGRESS && currentPlayerId == myPlayerId

    /** The player was invited and has not answered yet. */
    val invited: Boolean get() = state == GameStates.WAITING && me?.inviteStatus == InviteStatus.PENDING
}

@Serializable
data class OpponentBody(val userId: Long? = null, val bot: String? = null)

@Serializable
data class CreateGameBody(
    val language: String,
    val board: String? = null,
    val opponents: List<OpponentBody>,
    val assists: Assists = Assists(),
)

/** The help for my turn, see GET /games/{id}/assist. Only the fields of the game's assists are set. */
@Serializable
data class AssistDto(val hasMove: Boolean? = null, val bestScore: Int? = null)

@Serializable
data class CreatedGame(val id: Long)

@Serializable
data class TileBody(val letter: String, val isJoker: Boolean)

@Serializable
data class MoveBody(val type: String, val placements: List<PlacementBody>? = null, val tiles: List<TileBody>? = null)

@Serializable
data class PreviewBody(val placements: List<PlacementBody>)

@Serializable
data class BotDto(val id: String, val name: String, val skin: String = "default", val level: String, val seasonal: Boolean = false)

@Serializable
data class BoardPresetDto(val id: String, val width: Int, val height: Int, val layout: List<String>)

@Serializable
data class FriendDto(val user: UserSummary, val online: Boolean = false)

@Serializable
data class FriendsOverview(val friends: List<FriendDto> = emptyList())

/** Active games (waiting or running) or finished ones. */
enum class GameFilter(val query: String) { Active("active"), Finished("finished") }

suspend fun SchmubbleApi.games(filter: GameFilter): List<GameSummaryDto> =
    get("/games", ItemList.serializer(GameSummaryDto.serializer())) { parameter("filter", filter.query) }.items

suspend fun SchmubbleApi.game(id: Long): GameDto = get("/games/$id", GameDto.serializer())

suspend fun SchmubbleApi.moves(id: Long): List<MoveDto> = get("/games/$id/moves", ItemList.serializer(MoveDto.serializer())).items

suspend fun SchmubbleApi.moveAnalysis(id: Long, turn: Int): MoveAnalysisDto =
    get("/games/$id/moves/$turn/analysis", MoveAnalysisDto.serializer())

suspend fun SchmubbleApi.createGame(body: CreateGameBody): Long =
    post("/games", body, CreateGameBody.serializer(), CreatedGame.serializer()).id

/** Plays a move; the server answers with the game after it. Invalid placements fail with 422 and a placement code. */
suspend fun SchmubbleApi.play(id: Long, move: MoveBody): GameDto =
    post("/games/$id/moves", move, MoveBody.serializer(), GameDto.serializer())

suspend fun SchmubbleApi.preview(id: Long, placements: List<PlacementBody>): PreviewResult =
    post("/games/$id/preview", PreviewBody(placements), PreviewBody.serializer(), PreviewResult.serializer())

suspend fun SchmubbleApi.assist(id: Long): AssistDto = get("/games/$id/assist", AssistDto.serializer())

suspend fun SchmubbleApi.accept(id: Long): GameDto = post("/games/$id/accept", GameDto.serializer())

suspend fun SchmubbleApi.decline(id: Long): GameDto = post("/games/$id/decline", GameDto.serializer())

suspend fun SchmubbleApi.cancel(id: Long): GameDto = post("/games/$id/cancel", GameDto.serializer())

@Serializable
data class EmoteBody(val emote: String)

/** Sends a reaction to the other players of a running game. Too fast fails with 429. */
suspend fun SchmubbleApi.emote(id: Long, emote: String) =
    send(HttpMethod.Post, "/games/$id/emote", EmoteBody(emote), EmoteBody.serializer())

/** Bots that can be invited now, named as their personas for the game [language]. */
suspend fun SchmubbleApi.bots(language: String? = null): List<BotDto> {
    val query = language?.takeIf { it.isNotEmpty() }?.let { "?language=${it.encodeURLParameter()}" }.orEmpty()
    return get("/bots$query", ItemList.serializer(BotDto.serializer())).items
}

suspend fun SchmubbleApi.boards(): List<BoardPresetDto> = get("/boards", ItemList.serializer(BoardPresetDto.serializer())).items

suspend fun SchmubbleApi.friends(): FriendsOverview = get("/friends", FriendsOverview.serializer())
