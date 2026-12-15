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
import sowiemark.us.schmubble.api.DailyAttemptDto
import sowiemark.us.schmubble.api.DailyCalendarDto
import sowiemark.us.schmubble.api.DailyChallengeDto
import sowiemark.us.schmubble.api.DailyOverviewDto
import sowiemark.us.schmubble.api.DailyRankingDto
import sowiemark.us.schmubble.api.PlacementBody
import sowiemark.us.schmubble.api.daily
import sowiemark.us.schmubble.api.dailyAttempt
import sowiemark.us.schmubble.api.dailyCalendar
import sowiemark.us.schmubble.api.dailyChallenge
import sowiemark.us.schmubble.api.dailyFriends
import sowiemark.us.schmubble.api.dailyPreview
import sowiemark.us.schmubble.core.Placement
import sowiemark.us.schmubble.core.PreviewResult
import sowiemark.us.schmubble.game.MoveBuilder
import sowiemark.us.schmubble.online.OnlineGames
import sowiemark.us.schmubble.ui.i18n.Message

// Overview.

data class DailyState(
    val overview: DailyOverviewDto? = null,
    val loading: Boolean = false,
    val error: Message? = null,
    /** Names of the events whose skin this load awarded, to celebrate once. */
    val awarded: List<String> = emptyList(),
    /** The language tab picked in this visit, null until one is picked. */
    val picked: String? = null,
    /** The month (YYYY-MM) picked in the calendar, null for the current one. */
    val month: String? = null,
    /** The months loaded so far. */
    val calendars: Map<String, DailyCalendarDto> = emptyMap(),
    val calendarError: Message? = null,
)

/** Today's and yesterday's challenges, the streak and the events around today. Online only. */
class DailyViewModel(private val graph: AppGraph) : ViewModel() {
    private val _state = MutableStateFlow(DailyState())
    val state: StateFlow<DailyState> = _state

    fun refresh() {
        if (graph.account.user == null) return
        _state.update { it.copy(loading = true, error = null) }
        viewModelScope.launch {
            graph.call({ e -> _state.update { it.copy(error = e) } }) {
                val overview = graph.account.api().daily()
                // Loading the overview pays the days that are over.
                val paid = overview.yesterday.sumOf { it.xpEarned }
                if (paid > 0 && paid != _state.value.overview?.yesterday?.sumOf { it.xpEarned }) graph.progress.request()
                _state.update { s ->
                    s.copy(overview = overview, awarded = overview.events.filter { it.justAwarded }.map { it.id })
                }
            }
            _state.update { it.copy(loading = false) }
        }
    }

    fun awardedShown() = _state.update { it.copy(awarded = emptyList()) }

    fun select(language: String) = _state.update { it.copy(picked = language) }

    /** Shows a month (YYYY-MM) in the calendar, null for the current one. */
    fun showMonth(month: String?) = _state.update { it.copy(month = month) }

    /** Loads a month of the calendar, again when it is known already: my scores may be new. */
    fun loadMonth(month: String) {
        if (graph.account.user == null) return
        _state.update { it.copy(calendarError = null) }
        viewModelScope.launch {
            graph.call({ e -> _state.update { it.copy(calendarError = e) } }) {
                val calendar = graph.account.api().dailyCalendar(month)
                _state.update { it.copy(calendars = it.calendars + (month to calendar)) }
            }
        }
    }
}

// A single challenge.

data class DailyChallengeState(
    val challenge: DailyChallengeDto? = null,
    val builder: MoveBuilder = MoveBuilder(emptyList()),
    val alphabet: List<String> = emptyList(),
    val preview: PreviewResult? = null,
    /** The draft changed and its score is being worked out, [preview] is still that of the last one. */
    val checking: Boolean = false,
    val result: DailyAttemptDto? = null,
    /** Counts the moves played on this screen, so each one can be celebrated. */
    val plays: Int = 0,
    /** How many tiles the last played move used, seven make a bingo. */
    val playedTiles: Int = 0,
    /** My move and those of my friends, best first, once the day is over. */
    val ranking: List<DailyRankingDto>? = null,
    /** On a revealed day: the id of the user whose move the board shows, null for the best possible one. */
    val shownUser: Long? = null,
    /** The words of my best move, to show it with its score like in the levels. */
    val bestWords: List<String> = emptyList(),
    val error: Message? = null,
)

@OptIn(FlowPreview::class)
class DailyChallengeViewModel(private val graph: AppGraph, private val language: String, private val date: String) : ViewModel() {
    private val _state = MutableStateFlow(DailyChallengeState())
    val state: StateFlow<DailyChallengeState> = _state

    init {
        viewModelScope.launch {
            graph.call(::fail) {
                val challenge = graph.account.api().dailyChallenge(language, date)
                val alphabet = runCatching { graph.languages.alphabet(language) }.getOrDefault(emptyList())
                _state.update { it.copy(challenge = challenge, builder = MoveBuilder(OnlineGames.rack(challenge.rack)), alphabet = alphabet) }
                if (challenge.revealed) {
                    val ranking = graph.account.api().dailyFriends(language, date)
                    _state.update { it.copy(ranking = ranking) }
                } else {
                    challenge.best?.takeIf { it.placements.isNotEmpty() }?.let { best ->
                        // The best move comes as tiles only; scoring it again gives its words.
                        val words = runCatching { graph.account.api().dailyPreview(language, challenge.date, best.placements.map { PlacementBody(it.row, it.column, it.letter, it.isJoker) }).words }
                            .getOrDefault(emptyList())
                        _state.update { it.copy(bestWords = words.map { w -> w.word }) }
                    }
                }
            }
        }
        // Score the draft while it is built. The server scores it: the
        // challenge is played online only.
        viewModelScope.launch {
            _state.map { it.builder.draft }
                .distinctUntilChanged()
                .onEach { draft -> _state.update { it.copy(checking = !draft.isEmpty) } }
                .debounce(150)
                .collect { draft ->
                    val challenge = _state.value.challenge?.takeIf { !it.revealed } ?: return@collect
                    val preview = if (draft.isEmpty) null
                    else runCatching { graph.account.api().dailyPreview(language, challenge.date, draft.toPlacements().map { it.toBody() }) }.getOrNull()
                    // Still checking when the draft changed again meanwhile: its own check follows.
                    _state.update { it.copy(preview = preview, checking = it.builder.draft != draft) }
                }
        }
    }

    fun update(change: (MoveBuilder) -> MoveBuilder) = _state.update { it.copy(builder = change(it.builder), result = null) }

    /** Shows the move of a user on the board of a revealed day, null for the best possible one. */
    fun showMove(user: Long?) = _state.update { it.copy(shownUser = user) }

    /** Lays my best move out on the board again, like in the levels. */
    fun showBest() {
        val best = _state.value.challenge?.best ?: return
        val placements = best.placements.map { Placement(it.row, it.column, it.letter, isJoker = it.isJoker) }
        _state.update { s -> s.builder.withPlacements(placements)?.let { s.copy(builder = it, result = null) } ?: s }
    }

    fun play() {
        val s = _state.value
        val challenge = s.challenge ?: return
        if (s.preview?.valid != true) return
        viewModelScope.launch {
            graph.call(::fail) {
                val result = graph.account.api().dailyAttempt(language, challenge.date, s.builder.draft.toPlacements().map { it.toBody() })
                _state.update {
                    it.copy(
                        result = result,
                        plays = it.plays + 1,
                        playedTiles = it.builder.draft.toPlacements().size,
                        challenge = it.challenge?.copy(best = result.best),
                        bestWords = if (result.newBest) result.words.map { w -> w.word } else it.bestWords,
                        builder = it.builder.recall(),
                        preview = null,
                    )
                }
            }
        }
    }

    private fun fail(message: Message) = _state.update { it.copy(error = message) }

    private fun Placement.toBody() = PlacementBody(row, column, letter, isJoker)
}
