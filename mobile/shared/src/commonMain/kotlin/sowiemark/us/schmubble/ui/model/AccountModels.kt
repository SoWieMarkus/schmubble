package sowiemark.us.schmubble.ui

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.delay
import kotlinx.coroutines.ensureActive
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.coroutines.withTimeout
import sowiemark.us.schmubble.AppGraph
import sowiemark.us.schmubble.account.AccountState
import sowiemark.us.schmubble.api.AuthConfig
import sowiemark.us.schmubble.sync.SyncProblem
import sowiemark.us.schmubble.sync.SyncStatus
import sowiemark.us.schmubble.ui.i18n.LocalTexts
import sowiemark.us.schmubble.ui.i18n.Message
import sowiemark.us.schmubble.ui.i18n.Texts
import kotlin.time.Clock
import kotlin.time.Duration.Companion.milliseconds
import kotlin.time.Duration.Companion.seconds

enum class AccountMode { SignIn, Register }

data class AccountUiState(
    val mode: AccountMode = AccountMode.SignIn,
    val username: String = "",
    val password: String = "",
    val displayName: String = "",
    val serverUrl: String = "",
    /** What the server allows, null until it answered or could not be reached. */
    val config: AuthConfig? = null,
    val busy: Boolean = false,
    val error: Message? = null,
    /** Asks before logging out while this many moves are not synced. */
    val confirmSignOut: Long? = null,
)

class AccountViewModel(private val graph: AppGraph) : ViewModel() {
    private val _state = MutableStateFlow(AccountUiState(serverUrl = graph.account.serverUrl))
    val state: StateFlow<AccountUiState> = _state
    val account = graph.account.state
    val language = graph.account.language
    val sync = graph.sync.status

    fun edit(change: (AccountUiState) -> AccountUiState) = _state.update { change(it).copy(error = null) }

    /** Asks the typed server how it lets players in, again until it answers. */
    suspend fun loadConfig(serverUrl: String) {
        // Wait for the end of typing.
        if (_state.value.config != null) delay(500.milliseconds)
        while (true) {
            val config = try {
                withTimeout(4.seconds) { graph.account.authConfig(serverUrl) }
            } catch (_: Exception) {
                currentCoroutineContext().ensureActive()
                null
            }
            _state.update {
                val known = config ?: AuthConfig()
                it.copy(config = known, mode = if (known.passwordRegistrationEnabled) it.mode else AccountMode.SignIn)
            }
            if (config != null) return
            delay(5.seconds)
        }
    }

    /** Continues in the browser, which comes back through [AppGraph.openLink]. */
    fun startSSO(locale: String, openUri: (String) -> Unit) = busy {
        graph.account.setServerUrl(_state.value.serverUrl)
        openUri(graph.account.startSSO(locale))
    }

    fun submit() {
        val s = _state.value
        val problem: Message? = when {
            s.username.isBlank() || s.password.isEmpty() -> ({ enterCredentials })
            s.mode == AccountMode.Register && s.username.trim().length < 3 -> ({ usernameHint })
            s.mode == AccountMode.Register && s.password.length < 8 -> ({ passwordHint })
            else -> null
        }
        if (problem != null) {
            _state.update { it.copy(error = problem) }
            return
        }
        busy {
            graph.account.setServerUrl(s.serverUrl)
            val user = when (s.mode) {
                AccountMode.SignIn -> graph.account.login(s.username, s.password)
                AccountMode.Register -> graph.account.register(s.username, s.password, s.displayName)
            }
            _state.update { it.copy(password = "") }
            graph.signedIn(user)
        }
    }

    fun syncNow() = busy { graph.sync.syncNow() }

    /** Syncs first; asks when moves would get lost. */
    fun signOut(force: Boolean = false) = busy {
        if (!force) {
            val status = graph.sync.syncNow()
            if (status.pending > 0) {
                _state.update { it.copy(confirmSignOut = status.pending) }
                return@busy
            }
        }
        _state.update { it.copy(confirmSignOut = null) }
        graph.signOut()
    }

    fun dismissSignOut() = _state.update { it.copy(confirmSignOut = null) }

    private fun busy(block: suspend () -> Unit) {
        if (_state.value.busy) return
        _state.update { it.copy(busy = true, error = null) }
        viewModelScope.launch {
            graph.call({ e -> _state.update { it.copy(error = e) } }) { block() }
            _state.update { it.copy(busy = false) }
        }
    }
}

/** One line about the state of the sync. */
fun syncSummary(t: Texts, sync: SyncStatus, loggedIn: Boolean): String {
    val waiting = if (sync.pending > 0) " · " + t.waitingMoves(sync.pending) else ""
    val state = when {
        sync.running -> t.syncing
        sync.problem == SyncProblem.Offline -> t.offline
        sync.problem == SyncProblem.UpdateRequired -> t.updateRequired
        sync.problem == SyncProblem.SessionExpired -> t.notSyncedSessionEnded
        sync.problem == SyncProblem.Failed -> t.syncFailed(sync.message.orEmpty())
        sync.lastSynced != null -> t.synced(t.ago((Clock.System.now() - sync.lastSynced).inWholeMinutes))
        else -> t.notSyncedYet
    }
    return if (loggedIn) state + waiting else state
}
