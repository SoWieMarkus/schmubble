package sowiemark.us.schmubble.ui

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.drop
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import sowiemark.us.schmubble.AppGraph
import sowiemark.us.schmubble.account.SignIn
import sowiemark.us.schmubble.api.SessionDto
import sowiemark.us.schmubble.api.UpdateProfileBody
import sowiemark.us.schmubble.api.changePassword
import sowiemark.us.schmubble.api.deleteAccount
import sowiemark.us.schmubble.api.revokeSession
import sowiemark.us.schmubble.api.sessions
import sowiemark.us.schmubble.api.signInMethods
import sowiemark.us.schmubble.api.unlinkSSO
import sowiemark.us.schmubble.api.updateProfile
import sowiemark.us.schmubble.online.RealtimeEvent
import sowiemark.us.schmubble.ui.i18n.Message

/** What the player changes in a sheet above the account settings. */
sealed interface AccountEdit {
    data class Name(val name: String) : AccountEdit

    data class Password(val current: String = "", val new: String = "") : AccountEdit

    data class Delete(val password: String = "") : AccountEdit
}

data class SettingsState(
    val load: LoadState = LoadState.Loading,
    /** Null when the server never told them. */
    val sessions: List<SessionDto>? = null,
    /** False for accounts that only log in through the login provider. */
    val hasPassword: Boolean = true,
    /** False on servers that only allow the login provider. */
    val passwordLogin: Boolean = true,
    /** Name of the login provider, empty without one or until the server answered. */
    val ssoName: String = "",
    val ssoLinked: Boolean = false,
    /** The open sheet, null without one. */
    val edit: AccountEdit? = null,
    val busy: Boolean = false,
    val message: Message? = null,
    val notice: Message? = null,
) {
    /** Changes need the server. */
    val editable: Boolean get() = load == LoadState.Ready && !busy
}

/** The account settings. Shows what the server said last until it answers again. */
class SettingsViewModel(private val graph: AppGraph) : ViewModel() {
    private val cache = graph.account.settingsCache
    private val _state = MutableStateFlow(SettingsState(sessions = cache.sessions).with(cache.signIn))
    val state: StateFlow<SettingsState> = _state
    val language = graph.account.language
    val account = graph.account.state
    private var loading: Job? = null

    init {
        viewModelScope.launch {
            // The browser came back from linking.
            graph.links.drop(1).collect { refresh() }
        }
        if (graph.account.user != null) viewModelScope.launch {
            graph.realtime.events.collect { if (it.type == RealtimeEvent.CONNECTED) refresh() }
        }
    }

    private fun SettingsState.with(signIn: SignIn?) = if (signIn == null) this else copy(
        hasPassword = signIn.methods.password,
        passwordLogin = signIn.config.passwordLoginEnabled,
        ssoName = signIn.config.ssoName,
        ssoLinked = signIn.methods.sso,
    )

    fun refresh() {
        if (graph.account.user == null || loading?.isActive == true) return
        loading = viewModelScope.launch {
            val reached = graph.reach { loadSessions() }
            // Older servers do not know this, the password stays then.
            if (reached) graph.call({ }) { loadSignIn() }
            _state.update { it.copy(load = if (reached) LoadState.Ready else LoadState.Offline) }
        }
    }

    private suspend fun loadSessions() {
        val sessions = graph.account.api().sessions()
        if (graph.account.user != null) cache.sessions = sessions
        _state.update { it.copy(sessions = sessions) }
    }

    private suspend fun loadSignIn() {
        val signIn = SignIn(graph.account.api().signInMethods(), graph.account.authConfig())
        if (graph.account.user != null) cache.signIn = signIn
        _state.update { it.with(signIn) }
    }

    /** Continues in the browser, which comes back through [AppGraph.openLink]. */
    fun linkSSO(openUri: (String) -> Unit) = busy {
        openUri(graph.account.startSSO(graph.account.user?.locale ?: "en"))
    }

    fun unlinkSSO() = busy {
        graph.account.api().unlinkSSO()
        loadSignIn()
        _state.update { it.copy(ssoLinked = false, notice = { ssoUnlinked }) }
    }

    /** Opens a sheet, takes over what is typed there, or closes it with null. */
    fun edit(edit: AccountEdit?) = _state.update { it.copy(edit = edit, message = null, notice = null) }

    /** Changes the language of the app right away, and the one of the account once it can be reached. */
    fun setLanguage(code: String?) {
        graph.account.setLanguage(code)
        graph.sendLanguage()
    }

    /** Saves what is typed in the open sheet. */
    fun submit() {
        when (val edit = _state.value.edit) {
            is AccountEdit.Name -> busy { saveName(edit.name.trim()) }
            is AccountEdit.Password ->
                if (edit.new.length < 8) _state.update { it.copy(message = { passwordHint }) }
                else busy { changePassword(edit) }
            is AccountEdit.Delete -> busy {
                graph.account.api().deleteAccount(edit.password)
                _state.update { it.copy(edit = null) }
                graph.accountDeleted()
            }
            null -> {}
        }
    }

    private suspend fun saveName(name: String) {
        // The avatar is picked on the profile, saving here keeps the current one.
        val user = graph.account.user ?: return
        graph.account.updated(graph.account.api().updateProfile(UpdateProfileBody(name, user.avatar, user.locale)))
        _state.update { it.copy(edit = null, notice = { saved }) }
    }

    private suspend fun changePassword(edit: AccountEdit.Password) {
        graph.account.api().changePassword(edit.current, edit.new)
        _state.update { it.copy(edit = null, hasPassword = true, notice = { passwordChanged }) }
        // The other devices are logged out now.
        loadSessions()
        loadSignIn()
    }

    fun revoke(session: SessionDto) = busy {
        graph.account.api().revokeSession(session.id)
        loadSessions()
    }

    private fun busy(block: suspend () -> Unit) {
        if (!_state.value.editable) return
        _state.update { it.copy(busy = true, message = null, notice = null) }
        viewModelScope.launch {
            val reached = graph.reach({ message -> _state.update { it.copy(message = message) } }, block)
            _state.update { it.copy(busy = false, load = if (reached) it.load else LoadState.Offline) }
        }
    }
}
