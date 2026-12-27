package sowiemark.us.schmubble.ui

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.FlowPreview
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.debounce
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.onEach
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import sowiemark.us.schmubble.AppGraph
import sowiemark.us.schmubble.api.BotDto
import sowiemark.us.schmubble.api.FriendDto
import sowiemark.us.schmubble.api.GameDto
import sowiemark.us.schmubble.api.GameFilter
import sowiemark.us.schmubble.api.GameStates
import sowiemark.us.schmubble.api.GameSummaryDto
import sowiemark.us.schmubble.api.InviteStatus
import sowiemark.us.schmubble.api.MoveDto
import sowiemark.us.schmubble.api.MoveTypes
import sowiemark.us.schmubble.api.PlayerDto
import sowiemark.us.schmubble.core.Assists
import sowiemark.us.schmubble.core.BoardPreset
import sowiemark.us.schmubble.core.GameModes
import sowiemark.us.schmubble.core.PreviewResult
import sowiemark.us.schmubble.core.boardOf
import sowiemark.us.schmubble.game.BoardLayout
import sowiemark.us.schmubble.game.Cell
import sowiemark.us.schmubble.game.Draft
import sowiemark.us.schmubble.game.MoveBuilder
import sowiemark.us.schmubble.online.Emotes
import sowiemark.us.schmubble.online.OnlineGames
import sowiemark.us.schmubble.online.OnlineMoveResult
import sowiemark.us.schmubble.online.RealtimeEvent
import sowiemark.us.schmubble.online.ShownEmote
import sowiemark.us.schmubble.ui.i18n.LocalTexts
import sowiemark.us.schmubble.ui.i18n.Message
import sowiemark.us.schmubble.ui.i18n.Texts
import kotlin.time.Clock
import kotlin.time.Duration
import kotlin.time.Duration.Companion.hours
import kotlin.time.Instant

/** How long before the server gives up a game for the player on turn the app warns about it. The timeout itself lives on the server. */
internal val FORFEIT_WARNING: Duration = 24.hours

/** Time left until [forfeitAt], or null when there is no deadline or it is further away than [FORFEIT_WARNING]. */
internal fun forfeitWarning(forfeitAt: String?, now: Instant = Clock.System.now()): Duration? {
    val deadline = forfeitAt?.let { runCatching { Instant.parse(it) }.getOrNull() } ?: return null
    val left = (deadline - now).coerceAtLeast(Duration.ZERO)
    return left.takeIf { it <= FORFEIT_WARNING }
}

internal fun timeLeft(t: Texts, left: Duration): String = t.timeLeft(left.inWholeHours, left.inWholeMinutes)

internal fun status(t: Texts, game: GameSummaryDto): String {
    val current = game.players.firstOrNull { it.id == game.currentPlayerId }
    val warning = forfeitWarning(game.forfeitAt)
    return when (game.state) {
        GameStates.WAITING -> if (game.invited) t.invitedBy(game.players.firstOrNull { it.id == game.creatorPlayerId }?.name ?: t.somebody) else t.waitingPlayers
        GameStates.IN_PROGRESS if game.me?.active == false -> t.youGaveUp
        GameStates.IN_PROGRESS if warning != null ->
            if (game.myTurn) t.forfeitSoonYou(timeLeft(t, warning)) else t.forfeitSoon(current?.name ?: t.somebody, timeLeft(t, warning))
        GameStates.IN_PROGRESS -> if (game.myTurn) t.yourTurn else t.onTurn(current?.name ?: t.somebody)
        GameStates.COMPLETED -> if (game.me?.won == true) t.won else t.finished
        else -> t.cancelled
    }
}

// Game list.

data class OnlineGamesState(
    val loading: Boolean = true,
    /** The running games and invitations; finished games are not listed. */
    val active: List<GameSummaryDto> = emptyList(),
    val error: Message? = null,
)

class OnlineGamesViewModel(private val graph: AppGraph) : ViewModel() {
    private val _state = MutableStateFlow(OnlineGamesState())
    val state: StateFlow<OnlineGamesState> = _state

    init {
        viewModelScope.launch {
            graph.realtime.events.collect { if (it.isGame || it.type == RealtimeEvent.CONNECTED) refresh() }
        }
    }

    fun refresh() {
        viewModelScope.launch {
            graph.call({ e -> _state.update { it.copy(loading = false, error = e) } }) {
                val active = graph.online.list(GameFilter.Active)
                _state.update { OnlineGamesState(loading = false, active = active) }
            }
        }
    }

    fun accept(id: Long) = act { graph.online.accept(id) }

    fun decline(id: Long) = act { graph.online.decline(id) }

    private fun act(block: suspend () -> Unit) {
        viewModelScope.launch {
            graph.call({ e -> _state.update { it.copy(error = e) } }) { block() }
            refresh()
        }
    }
}

// Archive of ended games.

data class ArchiveState(
    val loading: Boolean = true,
    /** Completed and cancelled online games, most recently changed first. */
    val online: List<GameSummaryDto> = emptyList(),
    val error: Message? = null,
)

class ArchiveViewModel(private val graph: AppGraph) : ViewModel() {
    private val _state = MutableStateFlow(ArchiveState())
    val state: StateFlow<ArchiveState> = _state

    init {
        if (graph.account.user == null) _state.value = ArchiveState(loading = false)
    }

    fun refresh() {
        viewModelScope.launch {
            graph.call({ e -> _state.update { it.copy(loading = false, error = e) } }) {
                val finished = graph.online.list(GameFilter.Finished)
                _state.update { ArchiveState(loading = false, online = finished) }
            }
        }
    }
}

// New game.

data class NewOnlineGameState(
    val languages: List<String> = emptyList(),
    val language: String? = null,
    val presets: List<BoardPreset> = emptyList(),
    val mode: String = GameModes.CLASSIC,
    /** The board of classic games; it is kept while another mode is chosen. */
    val preset: String = "default",
    val friends: List<FriendDto> = emptyList(),
    val bots: List<BotDto> = emptyList(),
    val chosenFriends: List<Long> = emptyList(),
    val chosenBots: List<String> = emptyList(),
    val assists: Assists = Assists(),
    val busy: Boolean = false,
    val error: Message? = null,
) {
    val opponents: Int get() = chosenFriends.size + chosenBots.size
}

class NewOnlineGameViewModel(private val graph: AppGraph) : ViewModel() {
    private val _state = MutableStateFlow(NewOnlineGameState())
    val state: StateFlow<NewOnlineGameState> = _state

    init {
        viewModelScope.launch {
            graph.prepareContent()
            val languages = graph.languages.available()
            _state.update { it.copy(languages = languages, language = languages.firstOrNull(), presets = graph.core.boardPresets) }
            graph.call({ e -> _state.update { it.copy(error = e) } }) {
                val friends = graph.online.friends()
                _state.update { it.copy(friends = friends) }
            }
            loadBots(_state.value.language)
        }
    }

    fun language(code: String) {
        _state.update { it.copy(language = code) }
        viewModelScope.launch { loadBots(code) }
    }

    /** Bots get the names of their personas for the game language. */
    private suspend fun loadBots(language: String?) {
        graph.call({ e -> _state.update { it.copy(error = e) } }) {
            val bots = graph.online.bots(language)
            _state.update { if (it.language == language) it.copy(bots = bots) else it }
        }
    }

    fun preset(name: String) = _state.update { it.copy(preset = name) }

    fun mode(mode: String) = _state.update { it.copy(mode = mode) }

    fun toggleFriend(id: Long) = _state.update {
        if (id in it.chosenFriends) it.copy(chosenFriends = it.chosenFriends - id)
        else if (it.opponents < MAX_OPPONENTS) it.copy(chosenFriends = it.chosenFriends + id) else it
    }

    fun toggleBot(id: String) = _state.update {
        if (id in it.chosenBots) it.copy(chosenBots = it.chosenBots - id)
        else if (it.opponents < MAX_OPPONENTS) it.copy(chosenBots = it.chosenBots + id) else it
    }

    fun toggleMoveRating() = _state.update { it.copy(assists = it.assists.copy(moveRating = !it.assists.moveRating)) }

    fun toggleNoMove() = _state.update { it.copy(assists = it.assists.copy(noMove = !it.assists.noMove)) }

    fun start(onStarted: (Long) -> Unit) {
        val s = _state.value
        val language = s.language ?: return
        if (s.opponents == 0 || s.busy) return
        _state.update { it.copy(busy = true, error = null) }
        viewModelScope.launch {
            graph.call({ e -> _state.update { it.copy(error = e) } }) {
                onStarted(graph.online.create(language, s.presets.boardOf(s.mode, s.preset)?.name ?: s.preset, s.chosenFriends, s.chosenBots, s.assists))
            }
            _state.update { it.copy(busy = false) }
        }
    }

    private companion object {
        const val MAX_OPPONENTS = 3
    }
}

// A game.

data class OnlineGameUiState(
    val game: GameDto? = null,
    val moves: List<MoveDto> = emptyList(),
    val builder: MoveBuilder = MoveBuilder(emptyList()),
    val alphabet: List<String> = emptyList(),
    val preview: PreviewResult? = null,
    /** The draft changed and its score is being worked out, [preview] is still that of the last one. */
    val checking: Boolean = false,
    val assist: AssistHelp? = null,
    val message: Message? = null,
    val busy: Boolean = false,
    /** Rack indices chosen in the exchange dialog, null while it is closed. */
    val exchange: Set<Int>? = null,
    /** Emotes on the avatars right now, by player id. */
    val emotes: Map<Long, ShownEmote> = emptyMap(),
    /** An emote was just sent, the next one has to wait. */
    val emoteResting: Boolean = false,
)

@OptIn(FlowPreview::class)
class OnlineGameViewModel(private val graph: AppGraph, private val gameId: Long) : ViewModel() {
    private val _state = MutableStateFlow(OnlineGameUiState())
    val state: StateFlow<OnlineGameUiState> = _state

    init {
        viewModelScope.launch {
            graph.realtime.events.collect { event ->
                if (event.type == RealtimeEvent.EMOTE) {
                    val playerId = event.playerId ?: return@collect
                    val emote = event.emote ?: return@collect
                    if (event.gameId == gameId) showEmote(playerId, emote)
                    return@collect
                }
                if (event.type == RealtimeEvent.PRESENCE) {
                    val userId = event.userId ?: return@collect
                    val online = event.online ?: return@collect
                    _state.update { it.copy(game = it.game?.withPresence(userId, online)) }
                    return@collect
                }
                val current = _state.value.game?.version ?: -1
                val changed = event.isGame && event.gameId == gameId && (event.version ?: Long.MAX_VALUE) > current
                if (changed || event.type == RealtimeEvent.CONNECTED) load()
            }
        }
        viewModelScope.launch {
            _state.map { it.builder.draft }
                .distinctUntilChanged()
                .onEach { draft -> _state.update { it.copy(checking = !draft.isEmpty) } }
                .debounce(150)
                .collect { draft ->
                    val game = _state.value.game ?: return@collect
                    // Also off turn: the player may try out a move while waiting.
                    val preview = if (draft.isEmpty || game.state != GameStates.IN_PROGRESS) null
                    else runCatching { graph.online.preview(game, draft.toPlacements()) }.getOrNull()
                    // Still checking when the draft changed again meanwhile: its own check follows.
                    _state.update { it.copy(preview = preview, checking = it.builder.draft != draft) }
                }
        }
        viewModelScope.launch { load() }
    }

    private suspend fun load() {
        graph.call({ e -> _state.update { it.copy(message = e) } }) {
            val game = graph.online.game(gameId)
            val moves = graph.online.moves(gameId)
            if (_state.value.alphabet.isEmpty()) {
                val alphabet = runCatching { graph.languages.alphabet(game.language) }.getOrDefault(emptyList())
                _state.update { it.copy(alphabet = alphabet) }
            }
            show(game, moves)
        }
    }

    private fun show(game: GameDto, moves: List<MoveDto>? = null) {
        _state.update {
            val rack = OnlineGames.rack(game.rack)
            // A new rack keeps the tiles that stayed and lets the drawn ones rise in.
            var builder = when {
                it.game == null -> MoveBuilder(rack)
                it.builder.rack.sortedBy(Any::toString) == rack.sortedBy(Any::toString) -> it.builder
                else -> it.builder.refill(rack)
            }
            // Every move of another player (place, pass, exchange, forfeit) sends
            // a draft laid while waiting back to the rack.
            var preview = it.preview
            val last = game.lastMove
            val seen = it.game?.lastMove?.turnNumber
            if (it.game != null && last != null && last.playerId != game.myPlayerId && last.turnNumber > (seen ?: -1)) {
                builder = builder.recall()
                preview = null
            }
            val assist = it.assist.takeIf { _ -> it.game?.version == game.version }
            it.copy(game = game, moves = moves ?: it.moves, builder = builder, assist = assist, preview = preview)
        }
        loadAssist(game)
    }

    /** Version of the game the help was asked for, so a refresh does not ask again. */
    private var assistVersion = -1L

    private fun loadAssist(game: GameDto) {
        if (!game.assists.any || !game.myTurn || assistVersion == game.version) return
        assistVersion = game.version
        viewModelScope.launch {
            val help = runCatching { graph.online.assist(game) }.getOrNull() ?: return@launch
            _state.update { if (it.game?.version != game.version) it else it.copy(assist = AssistHelp(help.hasMove, help.bestScore)) }
        }
    }

    fun update(change: (MoveBuilder) -> MoveBuilder) = _state.update { it.copy(builder = change(it.builder), message = null) }

    fun play() = move { game -> graph.online.place(game, _state.value.builder.draft.toPlacements()) }

    fun pass() = move { graph.online.pass(it) }

    fun forfeit() = move { graph.online.forfeit(it) }

    fun openExchange() = _state.update { it.copy(exchange = emptySet(), builder = it.builder.recall()) }

    fun closeExchange() = _state.update { it.copy(exchange = null) }

    fun toggleExchange(index: Int) = _state.update {
        val chosen = it.exchange ?: return@update it
        it.copy(exchange = if (index in chosen) chosen - index else chosen + index)
    }

    fun exchange() {
        val s = _state.value
        val tiles = s.exchange.orEmpty().map { s.builder.rack[it] }
        _state.update { it.copy(exchange = null) }
        move { graph.online.exchange(it, tiles) }
    }

    private val emoteJobs = mutableMapOf<Long, Job>()
    private var emoteCount = 0

    /** Shows an emote on the avatar of a player for [Emotes.shown]. */
    private fun showEmote(playerId: Long, key: String) {
        val emoji = Emotes.emoji(key) ?: return
        emoteCount += 1
        val shown = ShownEmote(emoji, emoteCount)
        _state.update { it.copy(emotes = it.emotes + (playerId to shown)) }
        emoteJobs[playerId]?.cancel()
        emoteJobs[playerId] = viewModelScope.launch {
            delay(Emotes.shown)
            _state.update { s -> if (s.emotes[playerId] == shown) s.copy(emotes = s.emotes - playerId) else s }
        }
    }

    /** Sends an emote to the other players and shows it on the own avatar right away. */
    fun sendEmote(key: String) {
        val game = _state.value.game ?: return
        if (_state.value.emoteResting || game.state != GameStates.IN_PROGRESS) return
        showEmote(game.myPlayerId, key)
        _state.update { it.copy(emoteResting = true) }
        viewModelScope.launch {
            delay(Emotes.shown)
            _state.update { it.copy(emoteResting = false) }
        }
        // A lost emote is not worth an error message, the game goes on.
        viewModelScope.launch { runCatching { graph.online.emote(gameId, key) } }
    }

    fun accept() = action { graph.online.accept(gameId) }

    fun decline() = action { graph.online.decline(gameId) }

    fun cancel() = action { graph.online.cancel(gameId) }

    private fun action(block: suspend () -> GameDto) {
        if (_state.value.busy) return
        _state.update { it.copy(busy = true) }
        viewModelScope.launch {
            graph.call({ e -> _state.update { it.copy(message = e) } }) { show(block()) }
            _state.update { it.copy(busy = false) }
        }
    }

    private fun move(block: suspend (GameDto) -> OnlineMoveResult) {
        val game = _state.value.game ?: return
        if (_state.value.busy) return
        _state.update { it.copy(busy = true, message = null) }
        viewModelScope.launch {
            graph.call({ e -> _state.update { it.copy(message = e) } }) {
                when (val result = block(game)) {
                    is OnlineMoveResult.Played -> {
                        // The draft goes and the played tiles come in the same
                        // frame; the move list follows once it has loaded, or
                        // the tiles would vanish for that request.
                        _state.update { it.copy(builder = it.builder.refill(OnlineGames.rack(result.game.rack)), preview = null) }
                        show(result.game)
                        val moves = graph.online.moves(gameId)
                        _state.update { it.copy(moves = moves) }
                    }
                    is OnlineMoveResult.Rejected -> {
                        val error = result.error
                        _state.update { it.copy(message = { if (error.code.isEmpty()) result.message else moveError(error.code, error.word) }) }
                        if (result.error.code == "game_changed") load()
                    }
                }
            }
            _state.update { it.copy(busy = false) }
        }
    }

}

internal fun moveText(t: Texts, move: MoveDto): String = when (move.type) {
    MoveTypes.PLACE -> t.movePlace(move.words.joinToString { it.word }, move.score)
    MoveTypes.EXCHANGE -> t.moveExchange(move.exchangedCount)
    MoveTypes.PASS -> t.movePass
    MoveTypes.FORFEIT -> if (move.timedOut) t.moveTimedOut else t.moveForfeit
    else -> move.type
}
