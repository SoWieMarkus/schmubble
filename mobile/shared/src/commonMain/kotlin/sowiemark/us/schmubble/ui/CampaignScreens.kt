package sowiemark.us.schmubble.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.grid.GridCells
import androidx.compose.foundation.lazy.grid.LazyVerticalGrid
import androidx.compose.foundation.lazy.grid.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.FilterChip
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.lifecycle.ViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.FlowPreview
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.debounce
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import sowiemark.us.schmubble.AppGraph
import sowiemark.us.schmubble.content.Level
import sowiemark.us.schmubble.core.PreviewResult
import sowiemark.us.schmubble.game.AttemptResult
import sowiemark.us.schmubble.game.BoardLayout
import sowiemark.us.schmubble.game.Encoding
import sowiemark.us.schmubble.game.LevelSummary
import sowiemark.us.schmubble.game.Medal
import sowiemark.us.schmubble.game.MoveBuilder
import sowiemark.us.schmubble.api.RankingDto
import sowiemark.us.schmubble.api.levelFriends
import sowiemark.us.schmubble.ui.i18n.LocalTexts

// Level list.

data class CampaignState(val languages: List<String> = emptyList(), val language: String? = null, val levels: List<LevelSummary> = emptyList())

class CampaignViewModel(private val graph: AppGraph) : ViewModel() {
    private val _state = MutableStateFlow(CampaignState())
    val state: StateFlow<CampaignState> = _state

    init {
        viewModelScope.launch {
            graph.prepareContent()
            val languages = graph.languages.available()
            _state.update { it.copy(languages = languages) }
            languages.firstOrNull()?.let { select(it) }
        }
    }

    fun select(language: String) {
        viewModelScope.launch {
            _state.update { it.copy(language = language, levels = graph.campaign.levels(language)) }
        }
    }

    /** Reloads the medals after a level was played. */
    fun refresh() = _state.value.language?.let { select(it) }
}

@Composable
fun CampaignScreen(viewModel: CampaignViewModel, onLevel: (String, Int) -> Unit) {
    val t = LocalTexts.current
    val state by viewModel.state.collectAsStateWithLifecycle()
    Column(Modifier.fillMaxSize().padding(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Text(t.campaign, style = MaterialTheme.typography.headlineSmall)
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            for (language in state.languages) {
                FilterChip(selected = language == state.language, onClick = { viewModel.select(language) }, label = { Text(language.uppercase()) })
            }
        }
        val medals = state.levels.count { it.medal != Medal.None }
        Text(t.medalsOf(medals, state.levels.size), style = MaterialTheme.typography.bodyMedium)
        LazyVerticalGrid(columns = GridCells.Adaptive(64.dp), horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            items(state.levels) { summary ->
                LevelCell(summary) { state.language?.let { onLevel(it, summary.level.number) } }
            }
        }
    }
}

@Composable
private fun LevelCell(summary: LevelSummary, onClick: () -> Unit) {
    val medal = summary.medal
    Box(
        modifier = Modifier
            .aspectRatio(1f)
            .background(if (medal == Medal.None) MaterialTheme.colorScheme.surfaceVariant else medalColor(medal), RoundedCornerShape(12.dp))
            .clickable(onClick = onClick),
        contentAlignment = Alignment.Center,
    ) {
        Text(
            summary.level.number.toString(),
            style = MaterialTheme.typography.titleMedium,
            color = if (medal == Medal.None) MaterialTheme.colorScheme.onSurface else Color.White,
        )
    }
}

// A single level.

data class LevelState(
    val language: String = "",
    val summary: LevelSummary? = null,
    val builder: MoveBuilder = MoveBuilder(emptyList()),
    val alphabet: List<String> = emptyList(),
    val preview: PreviewResult? = null,
    val result: AttemptResult.Played? = null,
    val hasNext: Boolean = false,
    /** The best moves of the player's friends, null while logged out or not loaded. */
    val ranking: List<RankingDto>? = null,
)

@OptIn(FlowPreview::class)
class LevelViewModel(private val graph: AppGraph, private val language: String, private val number: Int) : ViewModel() {
    private val _state = MutableStateFlow(LevelState(language = language))
    val state: StateFlow<LevelState> = _state

    init {
        viewModelScope.launch {
            val summary = graph.campaign.level(language, number) ?: return@launch
            _state.update {
                it.copy(
                    summary = summary,
                    builder = MoveBuilder(Encoding.tiles(summary.level.rack)),
                    alphabet = graph.languages.alphabet(language),
                    hasNext = graph.levels.list(language).any { l -> l.number == number + 1 },
                )
            }
        }
        // Score the draft while it is built, like the website does.
        viewModelScope.launch {
            _state.map { it.builder.draft }.distinctUntilChanged().debounce(150).collect { draft ->
                val level = _state.value.summary?.level ?: return@collect
                val preview = if (draft.isEmpty) null else graph.campaign.preview(language, level, draft.toPlacements())
                _state.update { it.copy(preview = preview) }
            }
        }
    }

    fun update(change: (MoveBuilder) -> MoveBuilder) = _state.update { it.copy(builder = change(it.builder), result = null) }

    /** Loads the ranking among friends; the server knows a move once it is synced. */
    fun loadRanking() {
        if (graph.account.user == null) return
        viewModelScope.launch {
            graph.call({}) {
                val ranking = graph.account.api().levelFriends(language, number)
                _state.update { it.copy(ranking = ranking) }
            }
        }
    }

    fun play() {
        val s = _state.value
        val level = s.summary?.level ?: return
        viewModelScope.launch {
            when (val result = graph.campaign.play(s.language, level, s.builder.draft.toPlacements())) {
                is AttemptResult.Played -> {
                    _state.update {
                        it.copy(result = result, summary = it.summary?.copy(best = result.best), builder = it.builder.recall(), preview = null)
                    }
                    // The move goes to the server right away when it can.
                    graph.sync.refreshPending()
                    graph.sync.request()
                }
                is AttemptResult.Invalid -> _state.update { it.copy(preview = result.preview) }
            }
        }
    }
}

@Composable
fun LevelScreen(graph: AppGraph, viewModel: LevelViewModel, onNext: () -> Unit, onBack: () -> Unit) {
    val t = LocalTexts.current
    val state by viewModel.state.collectAsStateWithLifecycle()
    val summary = state.summary ?: return
    val level = summary.level
    val tiles = Encoding.placements(level.tiles)
    val builder = state.builder
    Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(12.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Text(t.levelTitle(level.number), style = MaterialTheme.typography.headlineSmall, modifier = Modifier.weight(1f))
            summary.best?.let { Text(t.best(it.score), color = medalColor(it.medal), fontWeight = FontWeight.SemiBold) }
        }
        MedalTrack(level, summary.best?.score ?: 0)
        BoardView(
            layout = BoardLayout(level.board),
            tiles = tiles,
            draft = builder.draft,
            onCellClick = { cell -> viewModel.update { it.tapCell(cell, occupied = cell in tiles) } },
        )
        RackView(builder.rack, builder.draft, builder.selected, onTileClick = { i -> viewModel.update { it.selectRack(i) } })
        PreviewLine(state.preview)
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            OutlinedButton(onClick = { viewModel.update { it.recall() } }, enabled = !builder.draft.isEmpty) { Text(t.recall) }
            OutlinedButton(onClick = { viewModel.update { it.shuffle() } }) { Text(t.shuffle) }
            Spacer(Modifier.weight(1f))
            Button(onClick = viewModel::play, enabled = state.preview?.valid == true) { Text(t.play) }
        }
        state.result?.let { result ->
            Card(Modifier.fillMaxWidth()) {
                Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
                    Text(t.points(result.score), style = MaterialTheme.typography.titleLarge)
                    Text(
                        if (result.medal == Medal.None) t.noMedal else t.earned(result.medal),
                        color = medalColor(result.medal),
                        fontWeight = FontWeight.SemiBold,
                    )
                    if (result.newBest) Text(t.newBest)
                    Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        OutlinedButton(onClick = onBack) { Text(t.levels) }
                        if (state.hasNext) Button(onClick = onNext) { Text(t.nextLevel) }
                    }
                }
            }
        }
        if (builder.pendingJoker != null) {
            JokerPicker(state.alphabet, onPick = { l -> viewModel.update { it.chooseJoker(l) } }, onDismiss = { viewModel.update { it.cancelJoker() } })
        }
        state.ranking?.let { ranking ->
            Text(t.friendsRanking, style = MaterialTheme.typography.titleMedium)
            if (ranking.none { !it.me }) Text(t.friendsEmpty, style = MaterialTheme.typography.bodySmall)
            for (row in ranking) {
                Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                    Text("${row.rank}.", modifier = Modifier.width(28.dp))
                    Avatar(graph, row.user.avatar, row.user.displayName, size = 32.dp)
                    Text(if (row.me) t.you else row.user.displayName, fontWeight = if (row.me) FontWeight.Bold else FontWeight.Normal, modifier = Modifier.weight(1f))
                    Text("${row.score}", color = medalColor(Medal.entries.firstOrNull { m -> m.name.equals(row.medal, ignoreCase = true) } ?: Medal.None), fontWeight = FontWeight.SemiBold)
                }
            }
        }
        Spacer(Modifier.height(24.dp))
    }
}

@Composable
private fun MedalTrack(level: Level, best: Int) {
    val t = level.thresholds
    Row(horizontalArrangement = Arrangement.spacedBy(6.dp), modifier = Modifier.fillMaxWidth()) {
        for ((medal, points) in listOf(Medal.Bronze to t.bronze, Medal.Silver to t.silver, Medal.Gold to t.gold, Medal.Champion to t.champion)) {
            val reached = best >= points
            Box(
                Modifier.weight(1f)
                    .background(if (reached) medalColor(medal) else MaterialTheme.colorScheme.surfaceVariant, RoundedCornerShape(8.dp))
                    .padding(vertical = 6.dp),
                contentAlignment = Alignment.Center,
            ) {
                Text("${LocalTexts.current.medal(medal)} $points", style = MaterialTheme.typography.labelMedium, color = if (reached) Color.White else MaterialTheme.colorScheme.onSurfaceVariant)
            }
        }
    }
}

@Composable
fun PreviewLine(preview: PreviewResult?) {
    val t = LocalTexts.current
    val text = when {
        preview == null -> t.tapHint
        preview.valid -> t.previewScore(preview.score, preview.words.joinToString { it.word })
        else -> preview.error?.let { t.moveError(it.code, it.word) } ?: t.invalidMove
    }
    Text(
        text,
        color = if (preview != null && !preview.valid) MaterialTheme.colorScheme.error else MaterialTheme.colorScheme.onSurfaceVariant,
        style = MaterialTheme.typography.bodyMedium,
    )
}
