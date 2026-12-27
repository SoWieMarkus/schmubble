package sowiemark.us.schmubble.game

import sowiemark.us.schmubble.core.GameView
import sowiemark.us.schmubble.core.MoveRequest
import sowiemark.us.schmubble.core.Position
import kotlin.math.roundToInt

/** A move of a finished game, online or offline. */
data class PlayedMove(
    val turn: Int,
    val playerId: Long,
    /** One of the types of [MoveRequest]. */
    val type: String,
    val score: Int = 0,
    val words: List<String> = emptyList(),
    val placed: Map<Cell, Tile> = emptyMap(),
    val exchanged: Int = 0,
    val timedOut: Boolean = false,
    /** The rack of the move was recorded, so the best move can be worked out. */
    val analyzable: Boolean = false,
)

/** What was possible at a move. */
data class MoveAnalysis(
    /** The rack of the player before the move. */
    val rack: List<Tile>,
    /** The placement with the most points, null when no word could be placed. */
    val best: BestMove?,
)

data class BestMove(val score: Int, val words: List<String>, val placed: Map<Cell, Tile>)

/** How close a player came to the best moves. */
data class PlayerSummary(
    val playerId: Long,
    /** Points of the analyzed moves. */
    val played: Int,
    /** Points the best moves would have scored. */
    val possible: Int,
    /** The move that left the most points, null when every move was the best one. */
    val missed: Missed?,
) {
    data class Missed(val turn: Int, val points: Int)

    /** [played] of [possible], also at most 100 when a word has left the dictionary since; null when no word was ever possible. */
    val percent: Int? get() = if (possible > 0) (played * 100f / possible).roundToInt().coerceAtMost(100) else null
}

/** The tiles on the board before the move at [turn]. */
fun List<PlayedMove>.tilesBefore(turn: Int): Map<Cell, Tile> =
    filter { it.turn < turn }.fold(emptyMap()) { tiles, move -> tiles + move.placed }

/**
 * The summary of every player, in the order they moved first. A swap or a
 * pass counts as a move without points. Moves missing in [analyses] are left out.
 */
fun List<PlayedMove>.summarize(analyses: Map<Int, MoveAnalysis>): List<PlayerSummary> {
    val summaries = LinkedHashMap<Long, PlayerSummary>()
    for (move in this) {
        val best = (analyses[move.turn] ?: continue).best?.score ?: 0
        val before = summaries[move.playerId] ?: PlayerSummary(move.playerId, 0, 0, null)
        val left = best - move.score
        summaries[move.playerId] = before.copy(
            played = before.played + move.score,
            possible = before.possible + best,
            missed = if (left > (before.missed?.points ?: 0)) PlayerSummary.Missed(move.turn, left) else before.missed,
        )
    }
    return summaries.values.toList()
}

/** The moves of an offline game. They can only be analyzed once it is over. */
fun GameView.playedMoves(): List<PlayedMove> = moves.map { move ->
    PlayedMove(
        turn = move.turn,
        playerId = move.playerId,
        type = move.type,
        score = move.score,
        words = move.words.map { it.word },
        placed = if (move.type == MoveRequest.PLACE) Encoding.placements(move.payload) else emptyMap(),
        exchanged = if (move.type == MoveRequest.EXCHANGE) Encoding.tiles(move.payload).size else 0,
        analyzable = !inProgress && move.rack.isNotEmpty() && move.type != MoveRequest.FORFEIT,
    )
}

/** The position the player had at [turn], before the move. */
fun GameView.positionAt(turn: Int): Position = Position(
    board = layout,
    tiles = moves.filter { it.turn < turn && it.type == MoveRequest.PLACE }.joinToString("|") { it.payload },
    rack = moves.first { it.turn == turn }.rack,
)
