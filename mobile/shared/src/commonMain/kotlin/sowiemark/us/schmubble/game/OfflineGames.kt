package sowiemark.us.schmubble.game

import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.IO
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.withContext
import app.cash.sqldelight.coroutines.asFlow
import app.cash.sqldelight.coroutines.mapToList
import sowiemark.us.schmubble.content.Languages
import sowiemark.us.schmubble.core.AssistResult
import sowiemark.us.schmubble.core.Assists
import sowiemark.us.schmubble.core.GameCore
import sowiemark.us.schmubble.core.GameState
import sowiemark.us.schmubble.core.MoveRequest
import sowiemark.us.schmubble.core.NewGameRequest
import sowiemark.us.schmubble.core.Placement
import sowiemark.us.schmubble.core.PlayResult
import sowiemark.us.schmubble.core.PreviewResult
import sowiemark.us.schmubble.core.Seat
import sowiemark.us.schmubble.core.SolveRequest
import sowiemark.us.schmubble.db.SchmubbleDatabase
import kotlin.random.Random
import kotlin.time.Clock

/** An offline game as stored. The human is always player 1. */
data class OfflineGame(
    val id: Long,
    val language: String,
    val dictionaryId: String,
    val preset: String,
    /** Persona ids of the bots, in seat order after the human. */
    val botIds: List<String>,
    val state: GameState,
    val updatedAt: Long,
    val assists: Assists = Assists(),
) {
    val finished: Boolean get() = !state.view.inProgress
}

class DictionaryGoneException(dictionaryId: String) :
    Exception("the dictionary $dictionaryId of this game is no longer installed")

/**
 * Games against bots, played completely on the device. A game keeps the
 * dictionary it started with until it ends, even when the content sync
 * installs a newer one. The bots use the strategy of the server's bots.
 */
class OfflineGames(
    private val database: SchmubbleDatabase,
    private val languages: Languages,
    private val core: GameCore,
    private val clock: Clock = Clock.System,
    private val random: Random = Random.Default,
) {
    private val queries = database.playQueries

    /** All games, running ones first, then the most recently played. */
    fun games(): Flow<List<OfflineGame>> =
        queries.games().asFlow().mapToList(Dispatchers.IO).map { rows -> rows.map { it.toGame() } }

    suspend fun game(id: Long): OfflineGame? = withContext(Dispatchers.IO) { queries.game(id).executeAsOneOrNull()?.toGame() }

    /** Starts a game of the human against [bots] (1 to 3). Returns its id. */
    suspend fun create(language: String, preset: String, bots: List<Bot>, assists: Assists = Assists()): Long {
        require(bots.size in 1..3) { "a game has one to three bots" }
        val dictionary = languages.current(language)
        val seats = listOf(Seat()) + bots.map { Seat(it.level) }
        val state = core.newGame(dictionary, NewGameRequest(preset = preset, seats = seats, seed = random.nextLong()))
        val now = clock.now().toEpochMilliseconds()
        return withContext(Dispatchers.IO) {
            database.transactionWithResult {
                queries.createGame(
                    language,
                    dictionary,
                    preset,
                    bots.joinToString(",") { it.id },
                    state.json,
                    0,
                    now,
                    now,
                    if (assists.moveRating) 1 else 0,
                    if (assists.noMove) 1 else 0,
                )
                queries.lastGameId().executeAsOne()
            }
        }
    }

    /** Makes a move of the human. On a rule violation the result carries the error and nothing is saved. */
    suspend fun play(game: OfflineGame, move: MoveRequest): PlayResult {
        val result = core.play(dictionary(game), game.state, move)
        if (result.error == null) save(game.id, result.state)
        return result
    }

    suspend fun preview(game: OfflineGame, placements: List<Placement>): PreviewResult =
        core.previewMove(dictionary(game), game.state, placements)

    /** The help for the human on turn in a game with assists, null when it has none. */
    suspend fun assist(game: OfflineGame): AssistResult? =
        if (game.assists.any && !game.finished) core.assist(dictionary(game), game.state) else null

    /**
     * Works out the best move at [turn] of a finished game. The dictionary of
     * a finished game may be gone, then the current one judges the words, see
     * [hasDictionary].
     */
    suspend fun analyze(game: OfflineGame, turn: Int): MoveAnalysis {
        val dictionary = languages.withDictionary(game.language, game.dictionaryId) ?: languages.current(game.language)
        val position = game.state.view.positionAt(turn)
        val best = core.solve(dictionary, SolveRequest(position, limit = 1)).firstOrNull()
        return MoveAnalysis(
            rack = Encoding.tiles(position.rack),
            best = best?.let { move ->
                BestMove(
                    score = move.score,
                    words = move.words.map { it.word },
                    placed = move.placements.associate { Cell(it.row, it.column) to Tile(it.letter, it.score, it.isJoker) },
                )
            },
        )
    }

    /** Whether the dictionary [game] was played with is still installed. */
    suspend fun hasDictionary(game: OfflineGame): Boolean = languages.withDictionary(game.language, game.dictionaryId) != null

    /** Lets the bot on turn move. Returns null when a human is on turn or the game is over. */
    suspend fun botTurn(game: OfflineGame): PlayResult? {
        val dictionary = dictionary(game)
        val move = core.botMove(dictionary, game.state, random.nextLong()) ?: return null
        val result = core.play(dictionary, game.state, move)
        check(result.error == null) { "the bot's move was rejected: ${result.error}" }
        save(game.id, result.state)
        return result
    }

    suspend fun delete(id: Long) = withContext(Dispatchers.IO) { queries.deleteGame(id) }

    /** Dictionaries of running games, they must stay installed. */
    fun runningDictionaries(): Set<String> = queries.runningGameDictionaries().executeAsList().toSet()

    private suspend fun dictionary(game: OfflineGame): String =
        languages.withDictionary(game.language, game.dictionaryId) ?: throw DictionaryGoneException(game.dictionaryId)

    private suspend fun save(id: Long, state: GameState) = withContext(Dispatchers.IO) {
        queries.saveGame(state.json, if (state.view.inProgress) 0 else 1, clock.now().toEpochMilliseconds(), id)
    }

    private fun sowiemark.us.schmubble.db.Offline_game.toGame() = OfflineGame(
        id = id,
        language = language,
        dictionaryId = dictionary_id,
        preset = preset,
        botIds = bots.split(",").filter { it.isNotEmpty() },
        state = GameState(state),
        updatedAt = updated_at,
        assists = Assists(moveRating = assist_move_rating == 1L, noMove = assist_no_move == 1L),
    )
}
