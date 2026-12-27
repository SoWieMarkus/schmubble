package sowiemark.us.schmubble.ui

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.FlowPreview
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.debounce
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.onEach
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import sowiemark.us.schmubble.AppGraph
import sowiemark.us.schmubble.core.Assists
import sowiemark.us.schmubble.core.BoardPreset
import sowiemark.us.schmubble.core.GameModes
import sowiemark.us.schmubble.core.GamePlayer
import sowiemark.us.schmubble.core.MoveRequest
import sowiemark.us.schmubble.core.PreviewResult
import sowiemark.us.schmubble.core.TileInput
import sowiemark.us.schmubble.core.boardOf
import sowiemark.us.schmubble.game.Bot
import sowiemark.us.schmubble.game.BoardLayout
import sowiemark.us.schmubble.game.Cell
import sowiemark.us.schmubble.game.Draft
import sowiemark.us.schmubble.game.Encoding
import sowiemark.us.schmubble.game.MoveBuilder
import sowiemark.us.schmubble.game.OfflineGame
import sowiemark.us.schmubble.game.Tile
import sowiemark.us.schmubble.ui.i18n.LocalTexts
import sowiemark.us.schmubble.ui.i18n.Message
import sowiemark.us.schmubble.ui.i18n.Texts

internal const val HUMAN = 1L

/** Name of a player: "You" for the human, the persona of a bot otherwise. */
internal fun playerName(t: Texts, game: OfflineGame, player: GamePlayer, bots: Map<String, Bot>): String {
    if (player.id == HUMAN) return t.you
    val botId = game.botIds.getOrNull((player.id - 2).toInt())
    return bots[botId]?.forLanguage(game.language)?.name ?: player.bot.orEmpty()
}

// Game list.

data class GamesState(val games: List<OfflineGame> = emptyList(), val bots: Map<String, Bot> = emptyMap())

class GamesViewModel(private val graph: AppGraph) : ViewModel() {
    private val bots = MutableStateFlow<Map<String, Bot>>(emptyMap())
    val state: StateFlow<GamesState> = combine(graph.games.games(), bots) { games, bots -> GamesState(games, bots) }
        .stateIn(viewModelScope, SharingStarted.WhileSubscribed(5_000), GamesState())

    init {
        viewModelScope.launch {
            graph.prepareContent()
            bots.value = graph.bots.byId()
        }
    }

    fun delete(id: Long) = viewModelScope.launch { graph.games.delete(id) }
}

// New game.

data class NewGameState(
    val languages: List<String> = emptyList(),
    val language: String? = null,
    val presets: List<BoardPreset> = emptyList(),
    val mode: String = GameModes.CLASSIC,
    /** The board of classic games; it is kept while another mode is chosen. */
    val preset: String = "default",
    val bots: List<Bot> = emptyList(),
    val chosen: List<String> = emptyList(),
    val assists: Assists = Assists(),
)

/**
 * The help for the player on turn in a game with assists. Only the fields
 * of the game's assists are set.
 */
data class AssistHelp(val hasMove: Boolean? = null, val bestScore: Int? = null)

class NewGameViewModel(private val graph: AppGraph) : ViewModel() {
    private val _state = MutableStateFlow(NewGameState())
    val state: StateFlow<NewGameState> = _state

    init {
        viewModelScope.launch {
            graph.prepareContent()
            val languages = graph.languages.available()
            val bots = graph.bots.available()
            _state.update {
                it.copy(
                    languages = languages,
                    language = languages.firstOrNull(),
                    presets = graph.core.boardPresets,
                    bots = bots,
                    chosen = bots.take(1).map(Bot::id),
                )
            }
        }
    }

    fun language(code: String) = _state.update { it.copy(language = code) }

    fun preset(name: String) = _state.update { it.copy(preset = name) }

    fun mode(mode: String) = _state.update { it.copy(mode = mode) }

    fun toggle(bot: Bot) = _state.update {
        val chosen = if (bot.id in it.chosen) it.chosen - bot.id else (it.chosen + bot.id).takeLast(3)
        it.copy(chosen = chosen)
    }

    fun toggleMoveRating() = _state.update { it.copy(assists = it.assists.copy(moveRating = !it.assists.moveRating)) }

    fun toggleNoMove() = _state.update { it.copy(assists = it.assists.copy(noMove = !it.assists.noMove)) }

    fun start(onStarted: (Long) -> Unit) {
        val s = _state.value
        val language = s.language ?: return
        val bots = s.chosen.mapNotNull { id -> s.bots.firstOrNull { it.id == id } }
        if (bots.isEmpty()) return
        viewModelScope.launch { onStarted(graph.games.create(language, s.presets.boardOf(s.mode, s.preset)?.name ?: s.preset, bots, s.assists)) }
    }
}

// A game.

data class GameUiState(
    val game: OfflineGame? = null,
    val bots: Map<String, Bot> = emptyMap(),
    val builder: MoveBuilder = MoveBuilder(emptyList()),
    val alphabet: List<String> = emptyList(),
    val preview: PreviewResult? = null,
    /** The draft changed and its score is being worked out, [preview] is still that of the last one. */
    val checking: Boolean = false,
    val assist: AssistHelp? = null,
    val message: Message? = null,
    val botThinking: Boolean = false,
    /** Rack indices chosen in the exchange dialog, null while it is closed. */
    val exchange: Set<Int>? = null,
)

@OptIn(FlowPreview::class)
class GameViewModel(private val graph: AppGraph, private val gameId: Long) : ViewModel() {
    private val _state = MutableStateFlow(GameUiState())
    val state: StateFlow<GameUiState> = _state

    init {
        viewModelScope.launch {
            val game = graph.games.game(gameId) ?: return@launch
            _state.update {
                it.copy(bots = graph.bots.byId(), alphabet = graph.languages.alphabet(game.language))
            }
            show(game)
            runBots()
        }
        viewModelScope.launch {
            _state.map { it.builder.draft }
                .distinctUntilChanged()
                .onEach { draft -> _state.update { it.copy(checking = !draft.isEmpty) } }
                .debounce(150)
                .collect { draft ->
                    val game = _state.value.game ?: return@collect
                    val preview = if (draft.isEmpty || game.state.view.currentPlayer?.id != HUMAN) null
                    else graph.games.preview(game, draft.toPlacements())
                    // Still checking when the draft changed again meanwhile: its own check follows.
                    _state.update { it.copy(preview = preview, checking = it.builder.draft != draft) }
                }
        }
    }

    fun update(change: (MoveBuilder) -> MoveBuilder) = _state.update { it.copy(builder = change(it.builder), message = null) }

    fun play() = move(MoveRequest(HUMAN, MoveRequest.PLACE, placements = _state.value.builder.draft.toPlacements()))

    fun pass() = move(MoveRequest(HUMAN, MoveRequest.PASS))

    fun forfeit() = move(MoveRequest(HUMAN, MoveRequest.FORFEIT))

    fun openExchange() = _state.update { it.copy(exchange = emptySet(), builder = it.builder.recall()) }

    fun closeExchange() = _state.update { it.copy(exchange = null) }

    fun toggleExchange(index: Int) = _state.update {
        val chosen = it.exchange ?: return@update it
        it.copy(exchange = if (index in chosen) chosen - index else chosen + index)
    }

    fun exchange() {
        val s = _state.value
        val tiles = s.exchange.orEmpty().map { s.builder.rack[it] }.map { TileInput(if (it.isJoker) "" else it.letter, it.isJoker) }
        _state.update { it.copy(exchange = null) }
        move(MoveRequest(HUMAN, MoveRequest.EXCHANGE, exchange = tiles))
    }

    private fun move(request: MoveRequest) {
        val game = _state.value.game ?: return
        viewModelScope.launch {
            val result = graph.games.play(game, request)
            if (result.error != null) {
                _state.update { it.copy(message = { moveError(result.error.code, result.error.word) }) }
                return@launch
            }
            show(game.copy(state = result.state))
            runBots()
        }
    }

    /** Lets the bots move one after another, with a short pause so the moves can be followed. */
    private suspend fun runBots() {
        try {
            while (true) {
                val game = _state.value.game ?: return
                val current = game.state.view.currentPlayer ?: return
                if (current.id == HUMAN) return
                _state.update { it.copy(botThinking = true) }
                delay(700)
                val result = graph.games.botTurn(game) ?: return
                show(game.copy(state = result.state))
            }
        } finally {
            _state.update { it.copy(botThinking = false) }
        }
    }

    private fun show(game: OfflineGame) {
        val rack = game.state.view.players.firstOrNull { it.id == HUMAN }?.rack.orEmpty()
        _state.update {
            val tiles = Encoding.tiles(rack)
            // A new rack keeps the order of the tiles that stayed; drawn ones rise in.
            val builder = if (it.game == null) MoveBuilder(tiles) else it.builder.refill(tiles)
            it.copy(game = game, builder = builder, preview = null, assist = null)
        }
        if (game.state.view.currentPlayer?.id != HUMAN) return
        viewModelScope.launch {
            val result = runCatching { graph.games.assist(game) }.getOrNull() ?: return@launch
            val help = AssistHelp(
                hasMove = result.hasMove.takeIf { game.assists.noMove },
                bestScore = result.bestScore.takeIf { game.assists.moveRating },
            )
            _state.update { if (it.game?.state != game.state) it else it.copy(assist = help) }
        }
    }
}

