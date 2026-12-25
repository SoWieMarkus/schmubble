package sowiemark.us.schmubble.account

import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import sowiemark.us.schmubble.api.DailyEventDto
import sowiemark.us.schmubble.api.DailyOverviewDto
import sowiemark.us.schmubble.api.daily

/** The events the player just completed, waiting to be celebrated one after another. */
class EventAwards(private val account: Account, private val scope: CoroutineScope) {
    private val _waiting = MutableStateFlow<List<DailyEventDto>>(emptyList())
    val waiting: StateFlow<List<DailyEventDto>> = _waiting

    init {
        // The events of one user are no news for the next one.
        scope.launch {
            account.state.map { (it as? AccountState.LoggedIn)?.user?.id }.distinctUntilChanged().collect { _waiting.value = emptyList() }
        }
    }

    /** Loading [overview] may have awarded skins of events that are over. */
    fun notice(overview: DailyOverviewDto) = add(overview.events.filter { it.justAwarded })

    /** A move awarded [skins]: loads the events they belong to. */
    fun completed(skins: List<String>) {
        if (skins.isEmpty()) return
        val user = account.user?.id ?: return
        scope.launch {
            try {
                val events = account.api().daily().events.filter { it.skin in skins }
                if (account.user?.id == user) add(events)
            } catch (e: CancellationException) {
                throw e
            } catch (_: Exception) {
                // Offline right after the move: the skin is there, only the animation is missed.
            }
        }
    }

    /** The first waiting event was celebrated. */
    fun dismiss() = _waiting.update { it.drop(1) }

    private fun add(events: List<DailyEventDto>) = _waiting.update { waiting(it, events) }

    internal companion object {
        /** [queue] followed by the [events] that are not in it yet. */
        fun waiting(queue: List<DailyEventDto>, events: List<DailyEventDto>): List<DailyEventDto> = (queue + events).distinctBy { it.id }
    }
}
