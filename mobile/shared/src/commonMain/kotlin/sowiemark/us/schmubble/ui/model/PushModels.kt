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
import sowiemark.us.schmubble.ui.i18n.Message
import kotlin.time.Duration.Companion.milliseconds

data class PushState(
    /** Null until the server answered, or when it can not notify the app. */
    val settings: PushSettingsDto? = null,
    /** Whether this device gets notifications. */
    val enabled: Boolean = false,
    val busy: Boolean = false,
    val message: Message? = null,
)

class PushViewModel(private val graph: AppGraph) : ViewModel() {
    private val _state = MutableStateFlow(PushState())
    val state: StateFlow<PushState> = _state
    private var saving: Job? = null

    init {
        if (graph.push.available) viewModelScope.launch {
            // Servers without Firebase, or older ones, do not offer notifications.
            graph.call({ }) { load() }
        }
    }

    private suspend fun load() {
        val status = graph.account.api().pushStatus()
        if (status.fcm) _state.update { it.copy(settings = status.settings, enabled = graph.push.enabled && status.subscribed) }
    }

    fun setEnabled(enabled: Boolean) {
        if (_state.value.busy) return
        _state.update { it.copy(busy = true, message = null) }
        viewModelScope.launch {
            graph.call(::fail) {
                if (!enabled) graph.push.disable()
                else if (!graph.push.enable()) fail { pushBlocked }
                load()
            }
            _state.update { it.copy(busy = false) }
        }
    }

    fun setTurns(on: Boolean) = save { it.copy(turns = on) }

    fun setInvites(on: Boolean) = save { it.copy(invites = on) }

    fun setDaily(on: Boolean) = save { it.copy(daily = on) }

    fun moveDailyTime(steps: Int) = save { it.copy(dailyTime = moveTime(it.dailyTime, steps)) }

    private fun save(change: (PushSettingsDto) -> PushSettingsDto) {
        val changed = change(_state.value.settings ?: return).copy(timeZone = TimeZone.currentSystemDefault().id)
        _state.update { it.copy(settings = changed, message = null) }
        // Several taps in a row save once. The app's scope finishes that
        // when the player leaves the page meanwhile.
        saving?.cancel()
        saving = graph.scope.launch {
            delay(400.milliseconds)
            graph.call(::fail) { graph.account.api().savePushSettings(changed) }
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
