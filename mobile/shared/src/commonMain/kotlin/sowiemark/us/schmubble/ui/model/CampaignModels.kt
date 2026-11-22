package sowiemark.us.schmubble.ui

import androidx.lifecycle.ViewModel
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

