package sowiemark.us.schmubble.online

import sowiemark.us.schmubble.account.Account
import sowiemark.us.schmubble.api.ApiException
import sowiemark.us.schmubble.api.BoardTileDto
import sowiemark.us.schmubble.api.CreateGameBody
import sowiemark.us.schmubble.api.GameDto
import sowiemark.us.schmubble.api.GameFilter
import sowiemark.us.schmubble.api.MoveBody
import sowiemark.us.schmubble.api.MoveDto
import sowiemark.us.schmubble.api.MoveTypes
import sowiemark.us.schmubble.api.OpponentBody
import sowiemark.us.schmubble.api.PlacementBody
import sowiemark.us.schmubble.api.TileBody
import sowiemark.us.schmubble.api.TileDto
import sowiemark.us.schmubble.api.AssistDto
import sowiemark.us.schmubble.api.accept
import sowiemark.us.schmubble.api.assist
import sowiemark.us.schmubble.api.bots
import sowiemark.us.schmubble.api.cancel
import sowiemark.us.schmubble.api.createGame
import sowiemark.us.schmubble.api.decline
import sowiemark.us.schmubble.api.emote
import sowiemark.us.schmubble.api.friends
import sowiemark.us.schmubble.api.game
import sowiemark.us.schmubble.api.games
import sowiemark.us.schmubble.api.moveAnalysis
import sowiemark.us.schmubble.api.moves
import sowiemark.us.schmubble.api.play
import sowiemark.us.schmubble.api.preview
import sowiemark.us.schmubble.content.Languages
import sowiemark.us.schmubble.core.Assists
import sowiemark.us.schmubble.core.GameCore
import sowiemark.us.schmubble.core.MoveError
import sowiemark.us.schmubble.core.Placement
import sowiemark.us.schmubble.core.Position
import sowiemark.us.schmubble.core.PreviewRequest
import sowiemark.us.schmubble.core.PreviewResult
import sowiemark.us.schmubble.game.BestMove
import sowiemark.us.schmubble.game.Cell
import sowiemark.us.schmubble.game.MoveAnalysis
import sowiemark.us.schmubble.game.PlayedMove
import sowiemark.us.schmubble.game.Tile

/** Outcome of a move in an online game. */
sealed interface OnlineMoveResult {
    data class Played(val game: GameDto) : OnlineMoveResult

    /** The server rejected the move, for example because the game changed meanwhile. */
    data class Rejected(val error: MoveError, val message: String) : OnlineMoveResult
}

/**
 * Games on the server against friends and bots. The server holds the game
 * and judges every move; the app scores the draft locally with the
 * dictionary of the game while it is installed, and asks the server
 * otherwise, so the preview never says yes where the server says no.
 */
class OnlineGames(
    private val account: Account,
    private val languages: Languages,
    private val core: GameCore,
) {
    private fun api() = account.api()

    suspend fun list(filter: GameFilter) = api().games(filter)

    suspend fun game(id: Long) = api().game(id)

    suspend fun moves(id: Long) = api().moves(id)

    /** What was possible at [turn] of a finished game. */
    suspend fun analyze(id: Long, turn: Int): MoveAnalysis {
        val analysis = api().moveAnalysis(id, turn)
        return MoveAnalysis(
            rack = rack(analysis.rack),
            best = analysis.best?.let { best -> BestMove(best.score, best.words.map { it.word }, tiles(best.placements)) },
        )
    }

    suspend fun bots(language: String?) = api().bots(language)

    suspend fun friends() = api().friends().friends

    /** Starts a game against friends ([userIds], they get invited) and bots ([botIds]). */
    suspend fun create(
        language: String,
        board: String,
        userIds: List<Long>,
        botIds: List<String>,
        assists: Assists = Assists(),
    ): Long =
        api().createGame(
            CreateGameBody(
                language = language,
                board = board,
                opponents = userIds.map { OpponentBody(userId = it) } + botIds.map { OpponentBody(bot = it) },
                assists = assists,
            ),
        )

    /** The help for my turn in a game with assists, null when the game has none or it is not my turn. */
    suspend fun assist(game: GameDto): AssistDto? =
        if (game.assists.any && game.myTurn) api().assist(game.id) else null

    suspend fun accept(id: Long) = api().accept(id)

    suspend fun decline(id: Long) = api().decline(id)

    suspend fun cancel(id: Long) = api().cancel(id)

    suspend fun emote(id: Long, emote: String) = api().emote(id, emote)

    suspend fun preview(game: GameDto, placements: List<Placement>): PreviewResult {
        val dictionary = game.dictionaryId.takeIf { it.isNotEmpty() }?.let { languages.withDictionary(game.language, it) }
        return if (dictionary != null) {
            core.preview(dictionary, PreviewRequest(position(game), placements))
        } else {
            api().preview(game.id, placements.map { it.toBody() })
        }
    }

    suspend fun place(game: GameDto, placements: List<Placement>) =
        move(game, MoveBody(MoveTypes.PLACE, placements = placements.map { it.toBody() }))

    suspend fun exchange(game: GameDto, tiles: List<Tile>) =
        move(game, MoveBody(MoveTypes.EXCHANGE, tiles = tiles.map { TileBody(if (it.isJoker) "" else it.letter, it.isJoker) }))

    suspend fun pass(game: GameDto) = move(game, MoveBody(MoveTypes.PASS))

    suspend fun forfeit(game: GameDto) = move(game, MoveBody(MoveTypes.FORFEIT))

    private suspend fun move(game: GameDto, body: MoveBody): OnlineMoveResult = try {
        OnlineMoveResult.Played(api().play(game.id, body))
    } catch (e: ApiException) {
        if (e.unauthorized || e.status >= 500) throw e
        OnlineMoveResult.Rejected(MoveError(e.code), e.message.orEmpty())
    }

    companion object {
        /** The position of a game in the encodings of the core: layout, tiles on the board and the rack. */
        fun position(game: GameDto) = Position(
            board = game.board.layout.joinToString("\n"),
            tiles = game.board.tiles.joinToString("|") { "${encode(it.letter, it.score, it.isJoker)}@${it.row}_${it.column}" },
            rack = game.rack.joinToString("|") { encode(it.letter, it.score, it.isJoker) },
        )

        fun tiles(board: List<BoardTileDto>): Map<Cell, Tile> =
            board.associate { Cell(it.row, it.column) to Tile(it.letter, it.score, it.isJoker) }

        fun playedMove(move: MoveDto) = PlayedMove(
            turn = move.turnNumber,
            playerId = move.playerId,
            type = move.type,
            score = move.score,
            words = move.words.map { it.word },
            placed = tiles(move.placements),
            exchanged = move.exchangedCount,
            timedOut = move.timedOut,
            analyzable = move.analyzable,
        )

        fun rack(rack: List<TileDto>): List<Tile> = rack.map { if (it.isJoker) Tile.Joker else Tile(it.letter, it.score) }

        private fun encode(letter: String, score: Int, joker: Boolean): String = when {
            !joker -> "${letter}_$score"
            letter.isEmpty() || letter == Tile.JOKER_LETTER -> "${Tile.JOKER_LETTER}_0_*"
            else -> "${letter}_0_*"
        }

        private fun Placement.toBody() = PlacementBody(row, column, letter, isJoker)
    }
}
