package sowiemark.us.schmubble.ui

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.distinctUntilChangedBy
import kotlinx.coroutines.launch
import sowiemark.us.schmubble.AppGraph
import sowiemark.us.schmubble.account.AccountState
import sowiemark.us.schmubble.api.GameFilter
import sowiemark.us.schmubble.api.friendsOverview
import sowiemark.us.schmubble.online.RealtimeEvent

/** What waits for the player, shown as dots on the tabs. */
data class Badges(val games: Int = 0, val friends: Int = 0)

class BadgesViewModel(private val graph: AppGraph) : ViewModel() {
    private val _badges = MutableStateFlow(Badges())
    val badges: StateFlow<Badges> = _badges

    init {
        viewModelScope.launch {
            graph.account.state.distinctUntilChangedBy { it is AccountState.LoggedIn }.collect { refresh() }
        }
        viewModelScope.launch {
            graph.realtime.events.collect { event ->
                if (event.isGame || event.type.startsWith("friend.") || event.type == RealtimeEvent.CONNECTED) refresh()
            }
        }
    }

    fun refresh() {
        if (graph.account.user == null) {
            _badges.value = Badges()
            return
        }
        viewModelScope.launch {
            graph.call({}) {
                val games = graph.online.list(GameFilter.Active).count { it.myTurn || it.invited }
                val friends = graph.account.api().friendsOverview().incoming.size
                _badges.value = Badges(games, friends)
            }
        }
    }
}
