package sowiemark.us.schmubble.ui

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.datetime.TimeZone
import sowiemark.us.schmubble.AppGraph
import sowiemark.us.schmubble.api.PushSettingsDto
import sowiemark.us.schmubble.api.pushStatus
import sowiemark.us.schmubble.api.savePushSettings
import sowiemark.us.schmubble.online.RealtimeEvent
import sowiemark.us.schmubble.ui.i18n.Message
import kotlin.time.Duration.Companion.milliseconds

data class PushState(
    /** What the server said last, null when it never did. */
    val settings: PushSettingsDto? = null,
    /** Whether this device gets notifications. */
    val enabled: Boolean = false,
    val load: LoadState = LoadState.Loading,
    val busy: Boolean = false,
    val message: Message? = null,
) {
    /** Changes need the server. */
    val editable: Boolean get() = load == LoadState.Ready && !busy
}

class PushViewModel(private val graph: AppGraph) : ViewModel() {
    private val cache = graph.account.settingsCache
    private val _state = MutableStateFlow(known(LoadState.Loading))
    val state: StateFlow<PushState> = _state
    private var loading: Job? = null
    private var saving: Job? = null

    /** Whether this device can show notifications at all. */
    val available: Boolean get() = graph.push.available

    init {
        if (available) viewModelScope.launch {
            graph.realtime.events.collect { if (it.type == RealtimeEvent.CONNECTED) refresh() }
        }
    }

    /** The state as the server knows it, as far as this device heard of it. */
    private fun known(load: LoadState): PushState {
        val status = cache.push
        return PushState(status?.settings, graph.push.enabled && status?.subscribed != false, load)
    }

    fun refresh() {
        // What the player just changed is newer than what the server would answer.
        if (!available || loading?.isActive == true || saving?.isActive == true || _state.value.busy) return
        loading = viewModelScope.launch { load() }
    }

    private suspend fun load() {
        var supported = false
        val reached = graph.reach {
            val status = graph.account.api().pushStatus()
            if (graph.account.user != null) cache.push = status
            supported = status.fcm
        }
        if (saving?.isActive == true) return
        // Servers without Firebase, or older ones, do not offer notifications.
        val load = if (!reached) LoadState.Offline else if (supported) LoadState.Ready else LoadState.Unsupported
        _state.update { known(load).copy(busy = it.busy, message = it.message) }
    }

    fun setEnabled(enabled: Boolean) {
        if (!_state.value.editable) return
        _state.update { it.copy(busy = true, message = null) }
        viewModelScope.launch {
            graph.call(::fail) {
                if (!enabled) graph.push.disable()
                else if (!graph.push.enable()) fail { pushBlocked }
            }
            load()
            _state.update { it.copy(busy = false) }
        }
    }

    fun setTurns(on: Boolean) = save { it.copy(turns = on) }

    fun setInvites(on: Boolean) = save { it.copy(invites = on) }

    fun setDaily(on: Boolean) = save { it.copy(daily = on) }

    fun moveDailyTime(steps: Int) = save { it.copy(dailyTime = moveTime(it.dailyTime, steps)) }

    private fun save(change: (PushSettingsDto) -> PushSettingsDto) {
        if (!_state.value.editable) return
        val changed = change(_state.value.settings ?: return).copy(timeZone = TimeZone.currentSystemDefault().id)
        _state.update { it.copy(settings = changed, message = null) }
        // Several taps in a row save once. The app's scope finishes that
        // when the player leaves the page meanwhile.
        saving?.cancel()
        saving = graph.scope.launch {
            delay(400.milliseconds)
            var saved = false
            val reached = graph.reach(::fail) {
                graph.account.api().savePushSettings(changed)
                saved = true
            }
            if (saved) {
                if (graph.account.user != null) cache.push = cache.push?.copy(settings = changed)
            } else {
                // Back to what the server knows.
                _state.update { known(if (reached) LoadState.Ready else LoadState.Offline).copy(message = it.message) }
            }
        }
    }

    private fun fail(message: Message) = _state.update { it.copy(message = message) }
}

private const val STEP_MINUTES = 30
private const val DAY_MINUTES = 24 * 60

/** Moves a time (HH:MM) to the next or previous half hour, around midnight. */
internal fun moveTime(time: String, steps: Int): String {
    val (hours, minutes) = time.split(":").map { it.toInt() }
    val total = hours * 60 + minutes
    // From 19:10 a step back is 19:00, not 18:30.
    val base = if (steps < 0) (total + STEP_MINUTES - 1) / STEP_MINUTES else total / STEP_MINUTES
    val moved = ((base + steps) * STEP_MINUTES).mod(DAY_MINUTES)
    return "${(moved / 60).toString().padStart(2, '0')}:${(moved % 60).toString().padStart(2, '0')}"
}
