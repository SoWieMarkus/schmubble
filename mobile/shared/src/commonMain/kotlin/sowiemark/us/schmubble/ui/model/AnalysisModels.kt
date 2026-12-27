package sowiemark.us.schmubble.ui

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import sowiemark.us.schmubble.AppGraph
import sowiemark.us.schmubble.api.GameStates
import sowiemark.us.schmubble.game.BoardLayout
import sowiemark.us.schmubble.game.MoveAnalysis
import sowiemark.us.schmubble.game.PlayedMove
import sowiemark.us.schmubble.game.playedMoves
import sowiemark.us.schmubble.online.OnlineGames
import sowiemark.us.schmubble.ui.i18n.Message
import sowiemark.us.schmubble.ui.i18n.Texts

/** A player of an analyzed game. */
data class AnalyzedPlayer(
    val id: Long,
    val name: (Texts) -> String,
    /** The avatar of a human; null for bots and deleted accounts. */
    val avatar: String? = null,
    val botId: String? = null,
    val botLevel: String? = null,
)

/** A finished game, online or offline. */
data class AnalyzedGame(
    val language: String,
    val layout: BoardLayout,
    val players: List<AnalyzedPlayer>,
    val moves: List<PlayedMove>,
    /** The dictionary of the game is gone, the current one judges the words. */
    val otherDictionary: Boolean = false,
)

data class AnalysisUiState(
    val game: AnalyzedGame? = null,
    /** Index of the move on the board. */
    val index: Int = 0,
    val showBest: Boolean = false,
    /** By turn. */
    val analyses: Map<Int, MoveAnalysis> = emptyMap(),
    /** Why a turn has no analysis. */
    val failed: Map<Int, Message> = emptyMap(),
    /** Why the game could not be loaded. */
    val error: Message? = null,
) {
    val move: PlayedMove? get() = game?.moves?.getOrNull(index)
    val total: Int get() = game?.moves?.count { it.analyzable } ?: 0
    val done: Int get() = analyses.size + failed.size
}

/** Goes through a finished game and works out the best move of every turn. */
class AnalysisViewModel(private val graph: AppGraph, private val gameId: Long, private val online: Boolean) : ViewModel() {
    private val _state = MutableStateFlow(AnalysisUiState())
    val state: StateFlow<AnalysisUiState> = _state
    private var worker: Job? = null

    init {
        viewModelScope.launch {
            graph.call({ e -> _state.update { it.copy(error = e) } }) {
                val game = if (online) loadOnline() else loadOffline()
                _state.update { it.copy(game = game) }
                work()
            }
        }
    }

    fun show(index: Int) {
        if (_state.value.game?.moves?.getOrNull(index) == null) return
        // A turn that failed, without a connection say, gets another try.
        _state.update { it.copy(index = index, showBest = false, failed = emptyMap()) }
        work()
    }

    fun showBest(best: Boolean) = _state.update { it.copy(showBest = best) }

    /** Analyzes one move after another, always the one on the board first. */
    private fun work() {
        if (worker?.isActive == true) return
        worker = viewModelScope.launch {
            var failures = 0
            while (failures < MAX_FAILURES) {
                val state = _state.value
                val open = state.game?.moves.orEmpty().filter { it.analyzable && it.turn !in state.analyses && it.turn !in state.failed }
                val turn = (open.firstOrNull { it.turn == state.move?.turn } ?: open.firstOrNull())?.turn ?: break
                graph.call({ e ->
                    failures++
                    _state.update { it.copy(failed = it.failed + (turn to e)) }
                }) {
                    val analysis = if (online) graph.online.analyze(gameId, turn) else graph.games.analyze(checkNotNull(graph.games.game(gameId)), turn)
                    failures = 0
                    _state.update { it.copy(analyses = it.analyses + (turn to analysis)) }
                }
            }
        }
    }

    private suspend fun loadOnline(): AnalyzedGame {
        val game = graph.online.game(gameId)
        val over = game.state == GameStates.COMPLETED || game.state == GameStates.ABANDONED
        return AnalyzedGame(
            language = game.language,
            layout = BoardLayout(game.board.layout.joinToString("\n")),
            players = game.players.map { p ->
                AnalyzedPlayer(p.id, { t -> if (p.id == game.myPlayerId) t.you else p.name }, p.user?.avatar, p.botId, p.bot)
            },
            moves = if (over) graph.online.moves(gameId).map(OnlineGames::playedMove) else emptyList(),
        )
    }

    private suspend fun loadOffline(): AnalyzedGame {
        val game = checkNotNull(graph.games.game(gameId)) { "offline game $gameId is gone" }
        val bots = graph.bots.byId()
        val view = game.state.view
        return AnalyzedGame(
            language = game.language,
            layout = BoardLayout(view.layout),
            players = view.players.map { p ->
                AnalyzedPlayer(
                    p.id,
                    { t -> playerName(t, game, p, bots) },
                    avatar = if (p.id == HUMAN) graph.account.user?.avatar else null,
                    botId = game.botIds.getOrNull((p.id - 2).toInt()),
                    botLevel = p.bot,
                )
            },
            moves = view.playedMoves(),
            otherDictionary = !graph.games.hasDictionary(game),
        )
    }

    private companion object {
        /** After that many failures in a row the connection is probably gone; it goes on with the next move shown. */
        const val MAX_FAILURES = 2
    }
}
