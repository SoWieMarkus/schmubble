package sowiemark.us.schmubble.ui

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.AlertDialog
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
import kotlinx.coroutines.FlowPreview
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.debounce
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import sowiemark.us.schmubble.AppGraph
import sowiemark.us.schmubble.core.BoardPreset
import sowiemark.us.schmubble.core.GamePlayer
import sowiemark.us.schmubble.core.MoveRequest
import sowiemark.us.schmubble.core.PreviewResult
import sowiemark.us.schmubble.core.TileInput
import sowiemark.us.schmubble.game.Bot
import sowiemark.us.schmubble.game.BoardLayout
import sowiemark.us.schmubble.game.Cell
import sowiemark.us.schmubble.game.Draft
import sowiemark.us.schmubble.game.Encoding
import sowiemark.us.schmubble.game.MoveBuilder
import sowiemark.us.schmubble.game.OfflineGame
import sowiemark.us.schmubble.game.Tile

private const val HUMAN = 1L

/** Name of a player: "You" for the human, the persona of a bot otherwise. */
private fun playerName(game: OfflineGame, player: GamePlayer, bots: Map<String, Bot>): String {
    if (player.id == HUMAN) return "You"
    val botId = game.botIds.getOrNull((player.id - 2).toInt())
    return bots[botId]?.name ?: player.bot.orEmpty()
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

@Composable
fun GamesScreen(viewModel: GamesViewModel, onNewGame: () -> Unit, onGame: (Long) -> Unit) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    Column(Modifier.fillMaxSize().padding(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Text("Games against bots", style = MaterialTheme.typography.headlineSmall, modifier = Modifier.weight(1f))
            Button(onClick = onNewGame) { Text("New game") }
        }
        if (state.games.isEmpty()) Text("No games yet. They are played on this device, also without a connection.")
        LazyColumn(verticalArrangement = Arrangement.spacedBy(8.dp)) {
            items(state.games, key = { it.id }) { game ->
                val view = game.state.view
                Card(Modifier.fillMaxWidth().clickable { onGame(game.id) }) {
                    Column(Modifier.padding(12.dp)) {
                        Text(
                            view.players.joinToString(" · ") { "${playerName(game, it, state.bots)} ${it.score}" },
                            fontWeight = FontWeight.SemiBold,
                        )
                        val status = when {
                            game.finished && view.players.firstOrNull { it.id == HUMAN }?.won == true -> "Won"
                            game.finished -> "Finished"
                            view.currentPlayer?.id == HUMAN -> "Your turn"
                            else -> "Bots are thinking"
                        }
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            Text("${game.language.uppercase()} · ${game.preset} · $status", modifier = Modifier.weight(1f))
                            if (game.finished) TextButton(onClick = { viewModel.delete(game.id) }) { Text("Delete") }
                        }
                    }
                }
            }
        }
    }
}

// New game.

data class NewGameState(
    val languages: List<String> = emptyList(),
    val language: String? = null,
    val presets: List<BoardPreset> = emptyList(),
    val preset: String = "default",
    val bots: List<Bot> = emptyList(),
    val chosen: List<String> = emptyList(),
)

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

    fun toggle(bot: Bot) = _state.update {
        val chosen = if (bot.id in it.chosen) it.chosen - bot.id else (it.chosen + bot.id).takeLast(3)
        it.copy(chosen = chosen)
    }

    fun start(onStarted: (Long) -> Unit) {
        val s = _state.value
        val language = s.language ?: return
        val bots = s.chosen.mapNotNull { id -> s.bots.firstOrNull { it.id == id } }
        if (bots.isEmpty()) return
        viewModelScope.launch { onStarted(graph.games.create(language, s.preset, bots)) }
    }
}

@Composable
fun NewGameScreen(viewModel: NewGameViewModel, onStarted: (Long) -> Unit) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Text("New game", style = MaterialTheme.typography.headlineSmall)
        Text("Language", style = MaterialTheme.typography.titleSmall)
        FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            for (code in state.languages) {
                FilterChip(selected = code == state.language, onClick = { viewModel.language(code) }, label = { Text(code.uppercase()) })
            }
        }
        Text("Opponents (up to three)", style = MaterialTheme.typography.titleSmall)
        FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            for (bot in state.bots) {
                FilterChip(selected = bot.id in state.chosen, onClick = { viewModel.toggle(bot) }, label = { Text("${bot.name} (${bot.level})") })
            }
        }
        Text("Board", style = MaterialTheme.typography.titleSmall)
        FlowRow(horizontalArrangement = Arrangement.spacedBy(12.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
            for (preset in state.presets) {
                Column(
                    Modifier.width(96.dp).clickable { viewModel.preset(preset.name) },
                    horizontalAlignment = Alignment.CenterHorizontally,
                ) {
                    BoardView(BoardLayout(preset.layout), emptyMap(), Draft(), showLabels = false)
                    FilterChip(selected = preset.name == state.preset, onClick = { viewModel.preset(preset.name) }, label = { Text(preset.name) })
                }
            }
        }
        Button(onClick = { viewModel.start(onStarted) }, enabled = state.chosen.isNotEmpty() && state.language != null, modifier = Modifier.fillMaxWidth()) {
            Text("Start")
        }
    }
}

// A game.

data class GameUiState(
    val game: OfflineGame? = null,
    val bots: Map<String, Bot> = emptyMap(),
    val builder: MoveBuilder = MoveBuilder(emptyList()),
    val alphabet: List<String> = emptyList(),
    val preview: PreviewResult? = null,
    val message: String? = null,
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
            _state.map { it.builder.draft }.distinctUntilChanged().debounce(150).collect { draft ->
                val game = _state.value.game ?: return@collect
                val preview = if (draft.isEmpty || game.state.view.currentPlayer?.id != HUMAN) null
                else graph.games.preview(game, draft.toPlacements())
                _state.update { it.copy(preview = preview) }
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
                _state.update { it.copy(message = moveErrorText(result.error)) }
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
            it.copy(game = game, builder = MoveBuilder(Encoding.tiles(rack)), preview = null)
        }
    }
}

@Composable
fun GameScreen(viewModel: GameViewModel) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val game = state.game ?: return
    val view = game.state.view
    val tiles: Map<Cell, Tile> = view.moves.filter { it.type == MoveRequest.PLACE }.flatMap { Encoding.placements(it.payload).entries }.associate { it.key to it.value }
    val lastMove = view.moves.lastOrNull { it.type == MoveRequest.PLACE }?.let { Encoding.placements(it.payload).keys }.orEmpty()
    val myTurn = view.currentPlayer?.id == HUMAN
    val builder = state.builder

    Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(12.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
        Row(horizontalArrangement = Arrangement.spacedBy(12.dp), verticalAlignment = Alignment.CenterVertically) {
            for (player in view.players) {
                val current = view.currentPlayer?.id == player.id
                Column(horizontalAlignment = Alignment.CenterHorizontally) {
                    Text(playerName(game, player, state.bots), fontWeight = if (current) FontWeight.Bold else FontWeight.Normal)
                    Text("${player.score}", style = MaterialTheme.typography.titleMedium)
                }
            }
            Spacer(Modifier.weight(1f))
            if (state.botThinking) CircularProgressIndicator(Modifier.width(24.dp).height(24.dp), strokeWidth = 2.dp)
        }
        BoardView(
            layout = BoardLayout(view.layout),
            tiles = tiles,
            draft = builder.draft,
            highlighted = lastMove,
            onCellClick = if (myTurn) ({ cell -> viewModel.update { it.tapCell(cell, occupied = cell in tiles) } }) else null,
        )
        Text("${Encoding.tiles(view.bag).size} tiles in the bag", style = MaterialTheme.typography.bodySmall)
        if (!view.inProgress) {
            val me = view.players.first { it.id == HUMAN }
            Card(Modifier.fillMaxWidth()) {
                Text(if (me.won) "You won!" else "Game over", style = MaterialTheme.typography.titleLarge, modifier = Modifier.padding(16.dp))
            }
            return@Column
        }
        RackView(builder.rack, builder.draft, builder.selected, onTileClick = { i -> if (myTurn) viewModel.update { it.selectRack(i) } })
        if (myTurn) PreviewLine(state.preview) else Text("Waiting for the bots …")
        state.message?.let { Text(it, color = MaterialTheme.colorScheme.error) }
        FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Button(onClick = viewModel::play, enabled = myTurn && state.preview?.valid == true) { Text("Play") }
            OutlinedButton(onClick = { viewModel.update { it.recall() } }, enabled = myTurn && !builder.draft.isEmpty) { Text("Recall") }
            OutlinedButton(onClick = { viewModel.update { it.shuffle() } }, enabled = myTurn) { Text("Shuffle") }
            OutlinedButton(onClick = viewModel::openExchange, enabled = myTurn) { Text("Exchange") }
            OutlinedButton(onClick = viewModel::pass, enabled = myTurn) { Text("Pass") }
            TextButton(onClick = viewModel::forfeit) { Text("Give up") }
        }
    }

    if (builder.pendingJoker != null) {
        JokerPicker(state.alphabet, onPick = { l -> viewModel.update { it.chooseJoker(l) } }, onDismiss = { viewModel.update { it.cancelJoker() } })
    }
    state.exchange?.let { chosen ->
        ExchangeDialog(builder.rack, chosen, viewModel::toggleExchange, viewModel::exchange, viewModel::closeExchange)
    }
}

/** Lets the player choose the rack tiles to swap with the bag. */
@Composable
fun ExchangeDialog(rack: List<Tile>, chosen: Set<Int>, onToggle: (Int) -> Unit, onConfirm: () -> Unit, onDismiss: () -> Unit) {
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text("Exchange tiles") },
        text = {
            Row(horizontalArrangement = Arrangement.spacedBy(2.dp)) {
                rack.forEachIndexed { index, tile ->
                    TileView(tile, 40.dp, Modifier.clickable { onToggle(index) }, selected = index in chosen)
                }
            }
        },
        confirmButton = { TextButton(onClick = onConfirm, enabled = chosen.isNotEmpty()) { Text("Exchange ${chosen.size}") } },
        dismissButton = { TextButton(onClick = onDismiss) { Text("Cancel") } },
    )
}
