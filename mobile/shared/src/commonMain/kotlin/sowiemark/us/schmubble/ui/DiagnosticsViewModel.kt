package sowiemark.us.schmubble.ui

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import sowiemark.us.schmubble.AppGraph
import sowiemark.us.schmubble.content.ContentKind
import sowiemark.us.schmubble.content.KtorContentApi
import sowiemark.us.schmubble.content.SyncOutcome
import sowiemark.us.schmubble.core.BotLevels
import sowiemark.us.schmubble.core.NewGameRequest
import sowiemark.us.schmubble.core.Seat
import sowiemark.us.schmubble.core.SolveRequest
import kotlin.time.measureTimedValue

data class LanguageInfo(val code: String, val dictionaryId: String, val levels: Int)

data class DiagnosticsState(
    val coreVersion: Int = 0,
    val languages: List<LanguageInfo> = emptyList(),
    val serverUrl: String = "",
    val busy: Boolean = false,
    /** Results of the checks, newest first. */
    val log: List<String> = emptyList(),
)

/**
 * Backs the diagnostics screen of the app skeleton: it shows the installed
 * content and runs the Go core on the device, to check the whole chain
 * offline and measure the solver.
 */
class DiagnosticsViewModel(private val graph: AppGraph) : ViewModel() {
    private val _state = MutableStateFlow(DiagnosticsState(coreVersion = graph.core.version, serverUrl = graph.account.serverUrl))
    val state: StateFlow<DiagnosticsState> = _state

    init {
        run("Installing the bundled content") {
            graph.prepareContent()
            refresh()
            "Content ready: ${_state.value.languages.joinToString { it.code }}"
        }
    }

    fun setServerUrl(url: String) = _state.update { it.copy(serverUrl = url) }

    fun sync() = run("Syncing with ${_state.value.serverUrl}") {
        val outcome = graph.content.sync(KtorContentApi(graph.httpClient, _state.value.serverUrl))
        refresh()
        when (outcome) {
            SyncOutcome.UpToDate -> "Content is up to date"
            is SyncOutcome.Updated -> "Updated ${outcome.files.joinToString { it.path }}"
            is SyncOutcome.UpdateRequired -> "The server needs core ${outcome.minCoreVersion}, update the app"
        }
    }

    fun solveFirstLevels() = run("Solving level 1 of every language") {
        graph.languages.available().map { code -> solveLevel(code, jokers = 0) }.joinToString("\n")
    }

    fun benchmarkJokers() = run("Solving level 1 with two jokers") {
        graph.languages.available().map { code -> solveLevel(code, jokers = 2) }.joinToString("\n")
    }

    fun playBotGame() = run("Three bots play a game") {
        val code = graph.languages.available().first()
        val dictionary = graph.languages.current(code)
        val (result, took) = measureTimedValue {
            var state = graph.core.newGame(
                dictionary,
                NewGameRequest(seats = listOf(Seat(BotLevels.HARD), Seat(BotLevels.MEDIUM), Seat(BotLevels.EASY)), seed = 1),
            )
            var turns = 0
            while (true) {
                val move = graph.core.botMove(dictionary, state, seed = turns.toLong()) ?: break
                val played = graph.core.play(dictionary, state, move)
                check(played.error == null) { "bot move rejected: ${played.error}" }
                state = played.state
                turns++
            }
            turns to state.view
        }
        val (turns, view) = result
        val scores = view.players.joinToString { "${it.bot}: ${it.score}${if (it.won) " (won)" else ""}" }
        "$code: ${view.state} after $turns moves in $took, $scores"
    }

    private suspend fun solveLevel(code: String, jokers: Int): String {
        val level = graph.levels.list(code).firstOrNull() ?: return "$code: no levels"
        val dictionary = graph.languages.current(code)
        var position = level.position
        if (jokers > 0) {
            val tiles = position.rack.split("|").toMutableList()
            repeat(jokers) { tiles[it] = JOKER }
            position = position.copy(rack = tiles.joinToString("|"))
        }
        // Without jokers all moves are listed and checked against the level
        // file; with jokers only the best one, as a hint or a bot would ask.
        val limit = if (jokers == 0) 0 else 1
        val (moves, took) = measureTimedValue { graph.core.solve(dictionary, SolveRequest(position, limit)) }
        val best = moves.firstOrNull()?.score ?: 0
        if (jokers > 0) return "$code: best move $best in $took"
        val check = if (moves.size != level.moves || best != level.thresholds.champion) " MISMATCH" else ""
        return "$code: ${moves.size} moves, best $best in $took$check"
    }

    private suspend fun refresh() {
        val infos = graph.languages.available().map { code ->
            LanguageInfo(
                code = code,
                dictionaryId = graph.content.active(ContentKind.DICTIONARY, code)?.id.orEmpty(),
                levels = graph.levels.list(code).size,
            )
        }
        _state.update { it.copy(languages = infos) }
    }

    private fun run(title: String, block: suspend () -> String) {
        if (_state.value.busy) return
        _state.update { it.copy(busy = true, log = listOf("$title …") + it.log) }
        viewModelScope.launch {
            val message = try {
                block()
            } catch (e: Exception) {
                "Failed: ${e.message ?: e::class.simpleName}"
            }
            _state.update { it.copy(busy = false, log = listOf(message) + it.log) }
        }
    }

    private companion object {
        /** A joker on the rack, see tiles.Tile.Encode. */
        const val JOKER = "*_0_*"
    }
}
