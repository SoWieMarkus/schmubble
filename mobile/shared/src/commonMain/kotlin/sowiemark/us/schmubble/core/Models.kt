package sowiemark.us.schmubble.core

import kotlinx.serialization.Serializable

// JSON shapes of the Go core, see mobile/core/schema and pkg/match/memstate.

@Serializable
data class Placement(
    val row: Int,
    val column: Int,
    val letter: String,
    /** Points of the tile, only set in results. */
    val score: Int = 0,
    val isJoker: Boolean = false,
)

/** A board a game can be played on. */
@Serializable
data class BoardPreset(
    val name: String,
    val layout: String,
    /** The mode of games on this board, see [GameModes]. */
    val mode: String = GameModes.CLASSIC,
)

/**
 * How long a game takes: the size of its board and bag, and its XP. The board
 * decides it. Classic games choose from several boards, every other mode has one.
 */
object GameModes {
    const val CLASSIC = "classic"
    const val BLITZ = "blitz"
    const val MARATHON = "marathon"
    val all = listOf(CLASSIC, BLITZ, MARATHON)

    /** The mode of games on the board [preset]. */
    fun of(preset: String): String = if (preset == BLITZ || preset == MARATHON) preset else CLASSIC
}

/** The board of games in [mode]: [classic] for classic games, else the only board of the mode; null when there is none. */
fun List<BoardPreset>.boardOf(mode: String, classic: String): BoardPreset? =
    firstOrNull { it.mode == mode && (mode != GameModes.CLASSIC || it.name == classic) }

@Serializable
data class Word(val word: String, val score: Int)

@Serializable
data class MoveError(val code: String, val word: String? = null)

/** A position in the encodings of a level file. */
@Serializable
data class Position(val board: String, val tiles: String, val rack: String)

@Serializable
data class PreviewRequest(
    val board: String,
    val tiles: String,
    val rack: String,
    val placements: List<Placement>,
) {
    constructor(position: Position, placements: List<Placement>) :
        this(position.board, position.tiles, position.rack, placements)
}

@Serializable
data class PreviewResult(
    val valid: Boolean,
    val score: Int = 0,
    val words: List<Word> = emptyList(),
    val error: MoveError? = null,
)

@Serializable
data class SolveRequest(
    val board: String,
    val tiles: String,
    val rack: String,
    /** At most this many moves, 0 for all. */
    val limit: Int = 0,
) {
    constructor(position: Position, limit: Int = 0) : this(position.board, position.tiles, position.rack, limit)
}

@Serializable
data class SolvedMove(val placements: List<Placement>, val score: Int, val words: List<Word> = emptyList())

/** The assists a game was created with, for every player, see pkg/assist. */
@Serializable
data class Assists(
    /** Rate the move being built against the best possible move. */
    val moveRating: Boolean = false,
    /** Tell a player when no word can be placed. */
    val noMove: Boolean = false,
) {
    val any: Boolean get() = moveRating || noMove
}

/** The help for the player on turn, see pkg/assist. */
@Serializable
data class AssistResult(
    /** Whether any word can be placed. Exchanging or passing works either way. */
    val hasMove: Boolean,
    /** Score of the best placement, 0 without one. */
    val bestScore: Int = 0,
)

@Serializable
data class Seat(
    /** Null for the human, else easy, medium, hard or expert. */
    val bot: String? = null,
)

@Serializable
data class NewGameRequest(
    /** Board preset, empty for the default board. */
    val preset: String = "",
    /** Players in turn order, their ids are 1 to n in this order. */
    val seats: List<Seat>,
    val seed: Long,
)

@Serializable
data class TileInput(val letter: String = "", val isJoker: Boolean = false)

@Serializable
data class MoveRequest(
    val playerId: Long,
    val type: String,
    val placements: List<Placement>? = null,
    val exchange: List<TileInput>? = null,
) {
    companion object {
        const val PLACE = "place"
        const val EXCHANGE = "exchange"
        const val PASS = "pass"
        const val FORFEIT = "forfeit"
    }
}

/** A player of an offline game, see memstate.Player. */
@Serializable
data class GamePlayer(
    val id: Long,
    val bot: String? = null,
    /** Encoded tiles, see tiles.Rack.Encode. */
    val rack: String,
    val score: Int,
    val turnOrder: Int,
    val active: Boolean,
    val won: Boolean = false,
    val finalAdjustment: Int = 0,
)

/** A move of an offline game, see memstate.Move. */
@Serializable
data class GameMove(
    val turn: Int,
    val playerId: Long,
    val type: String,
    val payload: String = "",
    val score: Int = 0,
    val words: List<Word> = emptyList(),
    /** Encoded rack of the player before the move; empty for moves made before it was recorded. */
    val rack: String = "",
)

/** The readable part of the state of an offline game, see memstate.Game. */
@Serializable
data class GameView(
    val language: String,
    /** The empty board, see board.Board.Encode. */
    val layout: String,
    val bag: String,
    val state: String,
    val current: Int,
    val players: List<GamePlayer>,
    val moves: List<GameMove>,
) {
    val inProgress: Boolean get() = state == "in_progress"

    val currentPlayer: GamePlayer?
        get() = if (inProgress) players.firstOrNull { it.turnOrder == current } else null
}

/**
 * The state of an offline game exactly as the core wrote it. The app stores
 * and returns [json] untouched, so no field the app does not know about gets
 * lost; [view] decodes the parts the app shows.
 */
class GameState(val json: String) {
    val view: GameView by lazy { CoreJson.decodeFromString(GameView.serializer(), json) }

    override fun equals(other: Any?) = other is GameState && other.json == json

    override fun hashCode() = json.hashCode()
}

/** Result of a move. On a rejected move [error] is set and [state] is unchanged. */
data class PlayResult(val state: GameState, val move: GameMove?, val error: MoveError?)

@Serializable
internal data class RawPlayResult(
    val state: kotlinx.serialization.json.JsonElement,
    val move: GameMove? = null,
    val error: MoveError? = null,
)

/** Error codes of moves, in addition to the placement codes of pkg/rules. */
object MoveErrorCodes {
    const val GAME_NOT_IN_PROGRESS = "game_not_in_progress"
    const val NOT_YOUR_TURN = "not_your_turn"
    const val PLAYER_INACTIVE = "player_inactive"
    const val INVALID_WORD = "invalid_word"
}

/** Strengths of bots, the same as on the server. */
object BotLevels {
    const val EASY = "easy"
    const val MEDIUM = "medium"
    const val HARD = "hard"
    const val EXPERT = "expert"
}
