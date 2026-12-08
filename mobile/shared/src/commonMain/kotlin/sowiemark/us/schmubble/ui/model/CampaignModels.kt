package sowiemark.us.schmubble.ui

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.FlowPreview
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.debounce
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.onEach
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import sowiemark.us.schmubble.AppGraph
import sowiemark.us.schmubble.content.Level
import sowiemark.us.schmubble.core.PreviewResult
import sowiemark.us.schmubble.game.AttemptResult
import sowiemark.us.schmubble.game.BoardLayout
import sowiemark.us.schmubble.game.Encoding
import sowiemark.us.schmubble.game.LevelSort
import sowiemark.us.schmubble.game.LevelSummary
import sowiemark.us.schmubble.game.Medal
import sowiemark.us.schmubble.game.MoveBuilder
import sowiemark.us.schmubble.api.RankingDto
import sowiemark.us.schmubble.api.levelFriends
import sowiemark.us.schmubble.ui.i18n.LocalTexts

// Level list.

data class CampaignState(
    val languages: List<String> = emptyList(),
    val language: String? = null,
    /** The levels by number. */
    val levels: List<LevelSummary> = emptyList(),
    val sort: LevelSort = LevelSort.Number,
)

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

    fun sort(sort: LevelSort) = _state.update { it.copy(sort = sort) }

    /** Reloads the medals after a level was played. */
    fun refresh() = _state.value.language?.let { select(it) }
}

// A single level.

data class LevelState(
    val language: String = "",
    val summary: LevelSummary? = null,
    val builder: MoveBuilder = MoveBuilder(emptyList()),
    val alphabet: List<String> = emptyList(),
    val preview: PreviewResult? = null,
    /** The draft changed and its score is being worked out, [preview] is still that of the last one. */
    val checking: Boolean = false,
    val result: AttemptResult.Played? = null,
    /** Counts the moves played on this screen, so each one can be celebrated. */
    val plays: Int = 0,
    /** How many tiles the last played move used, seven make a bingo. */
    val playedTiles: Int = 0,
    /** The words of the best move, to show it with its score. */
    val bestWords: List<String> = emptyList(),
    /** The level to go on with: the next one without a medal, else simply the next; null after the last. */
    val next: Int? = null,
    /** The best moves of the player's friends, null while logged out or not loaded. */
    val ranking: List<RankingDto>? = null,
)

@OptIn(FlowPreview::class)
class LevelViewModel(private val graph: AppGraph, private val language: String, private val number: Int) : ViewModel() {
    private val _state = MutableStateFlow(LevelState(language = language))
    val state: StateFlow<LevelState> = _state

    init {
        viewModelScope.launch {
            val levels = graph.campaign.levels(language)
            val summary = levels.firstOrNull { it.level.number == number } ?: return@launch
            _state.update {
                it.copy(
                    summary = summary,
                    builder = MoveBuilder(Encoding.tiles(summary.level.rack)),
                    alphabet = graph.languages.alphabet(language),
                    next = next(levels),
                )
            }
            summary.best?.let { loadBestWords(summary.level, it.placements) }
        }
        // Score the draft while it is built, like the website does.
        viewModelScope.launch {
            _state.map { it.builder.draft }
                .distinctUntilChanged()
                .onEach { draft -> _state.update { it.copy(checking = !draft.isEmpty) } }
                .debounce(150)
                .collect { draft ->
                    val level = _state.value.summary?.level ?: return@collect
                    val preview = if (draft.isEmpty) null else graph.campaign.preview(language, level, draft.toPlacements())
                    // Still checking when the draft changed again meanwhile: its own check follows.
                    _state.update { it.copy(preview = preview, checking = it.builder.draft != draft) }
                }
        }
    }

    fun update(change: (MoveBuilder) -> MoveBuilder) = _state.update { it.copy(builder = change(it.builder), result = null) }

    /** The next level without a medal after this one, else the next one. */
    private fun next(levels: List<LevelSummary>): Int? =
        levels.firstOrNull { it.level.number > number && it.medal == Medal.None }?.level?.number
            ?: levels.firstOrNull { it.level.number == number + 1 }?.level?.number

    /** The words of the best move; the store keeps its tiles only. */
    private suspend fun loadBestWords(level: Level, placements: List<sowiemark.us.schmubble.core.Placement>) {
        val words = graph.campaign.preview(language, level, placements).words.map { it.word }
        _state.update { it.copy(bestWords = words) }
    }

    /** Lays the best move out on the board again, to look at it or to play it once more. */
    fun showBest() {
        val best = _state.value.summary?.best ?: return
        _state.update { s -> s.builder.withPlacements(best.placements)?.let { s.copy(builder = it, result = null) } ?: s }
    }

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
                    val words = s.preview?.words?.map { w -> w.word }.orEmpty()
                    val levels = graph.campaign.levels(s.language)
                    _state.update {
                        it.copy(
                            result = result,
                            plays = it.plays + 1,
                            playedTiles = it.builder.draft.toPlacements().size,
                            summary = it.summary?.copy(best = result.best),
                            bestWords = if (result.newBest && words.isNotEmpty()) words else it.bestWords,
                            next = next(levels),
                            builder = it.builder.recall(),
                            preview = null,
                        )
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

