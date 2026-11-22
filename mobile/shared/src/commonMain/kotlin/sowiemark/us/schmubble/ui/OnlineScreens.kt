package sowiemark.us.schmubble.ui

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.FilterChip
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.lifecycle.ViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.FlowPreview
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.debounce
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import sowiemark.us.schmubble.AppGraph
import sowiemark.us.schmubble.api.ApiException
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
import sowiemark.us.schmubble.core.BoardPreset
import sowiemark.us.schmubble.core.PreviewResult
import sowiemark.us.schmubble.game.BoardLayout
import sowiemark.us.schmubble.game.Cell
import sowiemark.us.schmubble.game.Draft
import sowiemark.us.schmubble.game.MoveBuilder
import sowiemark.us.schmubble.online.OnlineGames
import sowiemark.us.schmubble.online.OnlineMoveResult
import sowiemark.us.schmubble.online.RealtimeEvent

/** Runs a server call; a 401 ends the session, other failures become a message. */
private suspend fun AppGraph.call(onError: (String) -> Unit, block: suspend () -> Unit) {
    try {
        block()
    } catch (e: CancellationException) {
        throw e
    } catch (e: ApiException) {
        if (e.unauthorized) account.expire()
        onError(e.message ?: "The server answered with an error.")
    } catch (e: Exception) {
        onError("The server cannot be reached.")
    }
}

private fun opponents(players: List<PlayerDto>, me: Long): String =
    players.filter { it.id != me }.joinToString(", ") { it.name }

private fun status(game: GameSummaryDto): String {
    val current = game.players.firstOrNull { it.id == game.currentPlayerId }
    return when (game.state) {
        GameStates.WAITING -> if (game.invited) "Invitation from ${game.players.firstOrNull { it.id == game.creatorPlayerId }?.name ?: "a friend"}" else "Waiting for players"
        GameStates.IN_PROGRESS -> if (game.myTurn) "Your turn" else "${current?.name ?: "Somebody"} is on turn"
        GameStates.COMPLETED -> if (game.me?.won == true) "Won" else "Finished"
        else -> "Cancelled"
    }
}

// Game list.

data class OnlineGamesState(
    val loading: Boolean = true,
    val active: List<GameSummaryDto> = emptyList(),
    val finished: List<GameSummaryDto> = emptyList(),
    val error: String? = null,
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
                val finished = graph.online.list(GameFilter.Finished)
                _state.update { OnlineGamesState(loading = false, active = active, finished = finished) }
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

@Composable
fun OnlineGamesScreen(viewModel: OnlineGamesViewModel, onNewGame: () -> Unit, onGame: (Long) -> Unit) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Text("Online games", style = MaterialTheme.typography.headlineSmall, modifier = Modifier.weight(1f))
            Button(onClick = onNewGame) { Text("New game") }
        }
        if (state.loading) CircularProgressIndicator()
        state.error?.let { Text(it, color = MaterialTheme.colorScheme.error) }
        if (!state.loading && state.active.isEmpty() && state.finished.isEmpty()) {
            Text("No games yet. Play against friends and bots, the server keeps the game while you are away.")
        }
        // Games waiting for the player first.
        val active = state.active.sortedByDescending { it.myTurn || it.invited }
        for (game in active) GameRow(game, onGame, viewModel)
        if (state.finished.isNotEmpty()) {
            Text("Finished", style = MaterialTheme.typography.titleMedium)
            for (game in state.finished) GameRow(game, onGame, viewModel)
        }
    }
}

@Composable
private fun GameRow(game: GameSummaryDto, onGame: (Long) -> Unit, viewModel: OnlineGamesViewModel) {
    Card(Modifier.fillMaxWidth().clickable { onGame(game.id) }) {
        Column(Modifier.padding(12.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Text(game.players.joinToString(" · ") { "${if (it.id == game.myPlayerId) "You" else it.name} ${it.score}" }, fontWeight = FontWeight.SemiBold)
            Text(
                "${game.language.uppercase()} · ${status(game)}",
                color = if (game.myTurn || game.invited) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.onSurfaceVariant,
            )
            if (game.invited) {
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    Button(onClick = { viewModel.accept(game.id) }) { Text("Accept") }
                    OutlinedButton(onClick = { viewModel.decline(game.id) }) { Text("Decline") }
                }
            }
        }
    }
}

// New game.

data class NewOnlineGameState(
    val languages: List<String> = emptyList(),
    val language: String? = null,
    val presets: List<BoardPreset> = emptyList(),
    val preset: String = "default",
    val friends: List<FriendDto> = emptyList(),
    val bots: List<BotDto> = emptyList(),
    val chosenFriends: List<Long> = emptyList(),
    val chosenBots: List<String> = emptyList(),
    val busy: Boolean = false,
    val error: String? = null,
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
                val bots = graph.online.bots()
                _state.update { it.copy(friends = friends, bots = bots) }
            }
        }
    }

    fun language(code: String) = _state.update { it.copy(language = code) }

    fun preset(name: String) = _state.update { it.copy(preset = name) }

    fun toggleFriend(id: Long) = _state.update {
        if (id in it.chosenFriends) it.copy(chosenFriends = it.chosenFriends - id)
        else if (it.opponents < MAX_OPPONENTS) it.copy(chosenFriends = it.chosenFriends + id) else it
    }

    fun toggleBot(id: String) = _state.update {
        if (id in it.chosenBots) it.copy(chosenBots = it.chosenBots - id)
        else if (it.opponents < MAX_OPPONENTS) it.copy(chosenBots = it.chosenBots + id) else it
    }

    fun start(onStarted: (Long) -> Unit) {
        val s = _state.value
        val language = s.language ?: return
        if (s.opponents == 0 || s.busy) return
        _state.update { it.copy(busy = true, error = null) }
        viewModelScope.launch {
            graph.call({ e -> _state.update { it.copy(error = e) } }) {
                onStarted(graph.online.create(language, s.preset, s.chosenFriends, s.chosenBots))
            }
            _state.update { it.copy(busy = false) }
        }
    }

    private companion object {
        const val MAX_OPPONENTS = 3
    }
}

@Composable
fun NewOnlineGameScreen(viewModel: NewOnlineGameViewModel, onStarted: (Long) -> Unit) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Text("New online game", style = MaterialTheme.typography.headlineSmall)
        Text("Language", style = MaterialTheme.typography.titleSmall)
        FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            for (code in state.languages) {
                FilterChip(selected = code == state.language, onClick = { viewModel.language(code) }, label = { Text(code.uppercase()) })
            }
        }
        Text("Opponents (up to three)", style = MaterialTheme.typography.titleSmall)
        if (state.friends.isNotEmpty()) {
            Text("Friends get an invitation, the game starts when all of them accepted.", style = MaterialTheme.typography.bodySmall)
            FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                for (friend in state.friends) {
                    FilterChip(
                        selected = friend.user.id in state.chosenFriends,
                        onClick = { viewModel.toggleFriend(friend.user.id) },
                        label = { Text(friend.user.displayName + if (friend.online) " ●" else "") },
                    )
                }
            }
        }
        FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            for (bot in state.bots) {
                FilterChip(selected = bot.id in state.chosenBots, onClick = { viewModel.toggleBot(bot.id) }, label = { Text("${bot.name} (${bot.level})") })
            }
        }
        Text("Board", style = MaterialTheme.typography.titleSmall)
        FlowRow(horizontalArrangement = Arrangement.spacedBy(12.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
            for (preset in state.presets) {
                Column(Modifier.width(96.dp).clickable { viewModel.preset(preset.name) }, horizontalAlignment = Alignment.CenterHorizontally) {
                    BoardView(BoardLayout(preset.layout), emptyMap(), Draft(), showLabels = false)
                    FilterChip(selected = preset.name == state.preset, onClick = { viewModel.preset(preset.name) }, label = { Text(preset.name) })
                }
            }
        }
        state.error?.let { Text(it, color = MaterialTheme.colorScheme.error) }
        Button(
            onClick = { viewModel.start(onStarted) },
            enabled = state.opponents > 0 && state.language != null && !state.busy,
            modifier = Modifier.fillMaxWidth(),
        ) { Text("Start") }
    }
}

// A game.

data class OnlineGameUiState(
    val game: GameDto? = null,
    val moves: List<MoveDto> = emptyList(),
    val builder: MoveBuilder = MoveBuilder(emptyList()),
    val alphabet: List<String> = emptyList(),
    val preview: PreviewResult? = null,
    val message: String? = null,
    val busy: Boolean = false,
    /** Rack indices chosen in the exchange dialog, null while it is closed. */
    val exchange: Set<Int>? = null,
)

@OptIn(FlowPreview::class)
class OnlineGameViewModel(private val graph: AppGraph, private val gameId: Long) : ViewModel() {
    private val _state = MutableStateFlow(OnlineGameUiState())
    val state: StateFlow<OnlineGameUiState> = _state

    init {
        viewModelScope.launch {
            graph.realtime.events.collect { event ->
                val current = _state.value.game?.version ?: -1
                val changed = event.isGame && event.gameId == gameId && (event.version ?: Long.MAX_VALUE) > current
                if (changed || event.type == RealtimeEvent.CONNECTED) load()
            }
        }
        viewModelScope.launch {
            _state.map { it.builder.draft }.distinctUntilChanged().debounce(150).collect { draft ->
                val game = _state.value.game ?: return@collect
                val preview = if (draft.isEmpty || !game.myTurn) null
                else runCatching { graph.online.preview(game, draft.toPlacements()) }.getOrNull()
                _state.update { it.copy(preview = preview) }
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

    private fun show(game: GameDto, moves: List<MoveDto>? = null) = _state.update {
        val rack = OnlineGames.rack(game.rack)
        // Another player's move keeps the draft; a new rack starts over.
        val builder = if (it.builder.rack.sortedBy(Any::toString) == rack.sortedBy(Any::toString) && it.game != null) it.builder else MoveBuilder(rack)
        it.copy(game = game, moves = moves ?: it.moves, builder = builder)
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
                        _state.update { it.copy(builder = MoveBuilder(OnlineGames.rack(result.game.rack)), preview = null) }
                        show(result.game, graph.online.moves(gameId))
                    }
                    is OnlineMoveResult.Rejected -> {
                        val known = moveErrorText(result.error)
                        _state.update { it.copy(message = if (result.error.code in GENERIC_CODES) result.message else known) }
                        if (result.error.code == "game_changed") load()
                    }
                }
            }
            _state.update { it.copy(busy = false) }
        }
    }

    private companion object {
        /** Codes moveErrorText does not know; the server's text says more. */
        val GENERIC_CODES = setOf("game_changed", "player_inactive", "")
    }
}

@Composable
fun OnlineGameScreen(viewModel: OnlineGameViewModel) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val game = state.game ?: return run {
        Column(Modifier.fillMaxSize().padding(16.dp)) {
            state.message?.let { Text(it, color = MaterialTheme.colorScheme.error) } ?: CircularProgressIndicator()
        }
    }
    val tiles: Map<Cell, sowiemark.us.schmubble.game.Tile> = OnlineGames.tiles(game.board.tiles)
    val lastMove = game.lastMove?.placements?.map { Cell(it.row, it.column) }?.toSet().orEmpty()
    val myTurn = game.myTurn
    val builder = state.builder
    val names = game.players.associate { it.id to if (it.id == game.myPlayerId) "You" else it.name }

    Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(12.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
        Row(horizontalArrangement = Arrangement.spacedBy(12.dp), verticalAlignment = Alignment.CenterVertically) {
            for (player in game.players) {
                val current = game.currentPlayerId == player.id
                Column(horizontalAlignment = Alignment.CenterHorizontally) {
                    Text(names.getValue(player.id), fontWeight = if (current) FontWeight.Bold else FontWeight.Normal)
                    Text("${player.score}", style = MaterialTheme.typography.titleMedium)
                }
            }
            Spacer(Modifier.weight(1f))
            if (state.busy) CircularProgressIndicator(Modifier.size(24.dp), strokeWidth = 2.dp)
        }
        BoardView(
            layout = BoardLayout(game.board.layout.joinToString("\n")),
            tiles = tiles,
            draft = builder.draft,
            highlighted = lastMove,
            onCellClick = if (myTurn) ({ cell -> viewModel.update { it.tapCell(cell, occupied = cell in tiles) } }) else null,
        )
        Text("${game.bagCount} tiles in the bag · ${game.language.uppercase()}", style = MaterialTheme.typography.bodySmall)
        state.message?.let { Text(it, color = MaterialTheme.colorScheme.error) }

        when (game.state) {
            GameStates.WAITING -> WaitingRoom(game, names, viewModel)
            GameStates.IN_PROGRESS -> {
                RackView(builder.rack, builder.draft, builder.selected, onTileClick = { i -> if (myTurn) viewModel.update { it.selectRack(i) } })
                if (myTurn) PreviewLine(state.preview) else Text("Waiting for ${names[game.currentPlayerId] ?: "the others"} …")
                FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    Button(onClick = viewModel::play, enabled = myTurn && !state.busy && state.preview?.valid == true) { Text("Play") }
                    OutlinedButton(onClick = { viewModel.update { it.recall() } }, enabled = myTurn && !builder.draft.isEmpty) { Text("Recall") }
                    OutlinedButton(onClick = { viewModel.update { it.shuffle() } }) { Text("Shuffle") }
                    OutlinedButton(onClick = viewModel::openExchange, enabled = myTurn && !state.busy) { Text("Exchange") }
                    OutlinedButton(onClick = viewModel::pass, enabled = myTurn && !state.busy) { Text("Pass") }
                    TextButton(onClick = viewModel::forfeit, enabled = !state.busy && game.me?.active == true) { Text("Give up") }
                }
            }
            else -> Card(Modifier.fillMaxWidth()) {
                val text = when {
                    game.state == GameStates.ABANDONED -> "The game was cancelled"
                    game.me?.won == true -> "You won!"
                    else -> "Game over, ${game.players.filter { it.won }.joinToString { names.getValue(it.id) }} won"
                }
                Text(text, style = MaterialTheme.typography.titleLarge, modifier = Modifier.padding(16.dp))
            }
        }

        if (state.moves.isNotEmpty()) {
            Text("Moves", style = MaterialTheme.typography.titleMedium)
            for (move in state.moves.asReversed()) {
                Text("${names[move.playerId] ?: "?"}: ${moveText(move)}", style = MaterialTheme.typography.bodyMedium)
            }
        }
    }

    if (builder.pendingJoker != null) {
        JokerPicker(state.alphabet, onPick = { l -> viewModel.update { it.chooseJoker(l) } }, onDismiss = { viewModel.update { it.cancelJoker() } })
    }
    state.exchange?.let { chosen ->
        ExchangeDialog(builder.rack, chosen, viewModel::toggleExchange, viewModel::exchange, viewModel::closeExchange)
    }
}

@Composable
private fun WaitingRoom(game: GameDto, names: Map<Long, String>, viewModel: OnlineGameViewModel) {
    Card(Modifier.fillMaxWidth()) {
        Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
            Text("Waiting for players", style = MaterialTheme.typography.titleMedium)
            Text("The game starts when everybody accepted.", style = MaterialTheme.typography.bodySmall)
            for (player in game.players) {
                val status = when (player.inviteStatus) {
                    InviteStatus.PENDING -> "invited"
                    InviteStatus.DECLINED -> "declined"
                    else -> "ready"
                }
                Text("${names.getValue(player.id)} · $status")
            }
            val me = game.me
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                if (me?.inviteStatus == InviteStatus.PENDING) {
                    Button(onClick = viewModel::accept) { Text("Accept") }
                    OutlinedButton(onClick = viewModel::decline) { Text("Decline") }
                }
                if (game.creatorPlayerId == game.myPlayerId) OutlinedButton(onClick = viewModel::cancel) { Text("Cancel game") }
            }
        }
    }
}

private fun moveText(move: MoveDto): String = when (move.type) {
    MoveTypes.PLACE -> move.words.joinToString { it.word } + " +${move.score}"
    MoveTypes.EXCHANGE -> "exchanged ${move.exchangedCount} tiles"
    MoveTypes.PASS -> "passed"
    MoveTypes.FORFEIT -> "gave up"
    else -> move.type
}
