package sowiemark.us.schmubble.ui

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import sowiemark.us.schmubble.AppGraph
import sowiemark.us.schmubble.api.FriendsOverviewDto
import sowiemark.us.schmubble.api.ProfileDto
import sowiemark.us.schmubble.api.Relations
import sowiemark.us.schmubble.api.SessionDto
import sowiemark.us.schmubble.api.ProgressDto
import sowiemark.us.schmubble.api.UnlockKinds
import sowiemark.us.schmubble.api.SkinDto
import sowiemark.us.schmubble.api.UpdateProfileBody
import sowiemark.us.schmubble.api.UserSummary
import sowiemark.us.schmubble.api.acceptFriendRequest
import sowiemark.us.schmubble.api.avatars
import sowiemark.us.schmubble.api.changePassword
import sowiemark.us.schmubble.api.deleteAccount
import sowiemark.us.schmubble.api.friendsOverview
import sowiemark.us.schmubble.api.profile
import sowiemark.us.schmubble.api.removeFriend
import sowiemark.us.schmubble.api.revokeSession
import sowiemark.us.schmubble.api.searchUsers
import sowiemark.us.schmubble.api.selectSkin
import sowiemark.us.schmubble.api.sendFriendRequest
import sowiemark.us.schmubble.api.sessions
import sowiemark.us.schmubble.api.signInMethods
import sowiemark.us.schmubble.api.skinUrl
import sowiemark.us.schmubble.api.skins
import sowiemark.us.schmubble.api.unlinkSSO
import sowiemark.us.schmubble.api.updateProfile
import sowiemark.us.schmubble.online.RealtimeEvent
import sowiemark.us.schmubble.ui.i18n.LocalTexts
import sowiemark.us.schmubble.ui.i18n.Message

// Friends.

data class FriendsState(
    val overview: FriendsOverviewDto = FriendsOverviewDto(),
    val loading: Boolean = true,
    val query: String = "",
    val results: List<ProfileDto> = emptyList(),
    val searched: Boolean = false,
    val message: Message? = null,
    val notice: Message? = null,
    val confirmRemove: UserSummary? = null,
)

class FriendsViewModel(private val graph: AppGraph) : ViewModel() {
    private val _state = MutableStateFlow(FriendsState())
    val state: StateFlow<FriendsState> = _state
    private var search: Job? = null

    init {
        viewModelScope.launch {
            graph.realtime.events.collect { event ->
                if (event.type.startsWith("friend.") || event.type == "presence" || event.type == RealtimeEvent.CONNECTED) refresh()
            }
        }
    }

    fun refresh() {
        viewModelScope.launch {
            graph.call(::fail) {
                val overview = graph.account.api().friendsOverview()
                _state.update { it.copy(overview = overview, loading = false) }
            }
            _state.update { it.copy(loading = false) }
        }
    }

    fun query(text: String) {
        _state.update { it.copy(query = text, message = null) }
        search?.cancel()
        if (text.trim().length < 2) {
            _state.update { it.copy(results = emptyList(), searched = false) }
            return
        }
        search = viewModelScope.launch {
            delay(300)
            graph.call(::fail) {
                val results = graph.account.api().searchUsers(text.trim())
                _state.update { it.copy(results = results, searched = true) }
            }
        }
    }

    fun add(user: UserSummary) = act {
        val relation = graph.account.api().sendFriendRequest(user.username)
        _state.update {
            it.copy(notice = if (relation == Relations.FRIENDS) ({ nowFriends(user.displayName) }) else ({ requestSent(user.displayName) }))
        }
    }

    fun accept(user: UserSummary) = act {
        graph.account.api().acceptFriendRequest(user.id)
        _state.update { it.copy(notice = { nowFriends(user.displayName) }) }
    }

    /** Declines or withdraws a request. */
    fun drop(user: UserSummary) = act { graph.account.api().removeFriend(user.id) }

    fun askRemove(user: UserSummary?) = _state.update { it.copy(confirmRemove = user) }

    fun remove() {
        val user = _state.value.confirmRemove ?: return
        _state.update { it.copy(confirmRemove = null) }
        act { graph.account.api().removeFriend(user.id) }
    }

    private fun act(block: suspend () -> Unit) {
        _state.update { it.copy(message = null, notice = null) }
        viewModelScope.launch {
            graph.call(::fail) { block() }
            refresh()
            if (_state.value.query.trim().length >= 2) query(_state.value.query)
        }
    }

    private fun fail(message: Message) = _state.update { it.copy(message = message) }
}

// Profile.

data class ProfileState(
    val profile: ProfileDto? = null,
    val skins: List<SkinDto> = emptyList(),
    /** The avatars to pick from, on the own profile only. */
    val avatars: List<String> = emptyList(),
    /** XP, level and unlocks, on the own profile only. */
    val progress: ProgressDto? = null,
    val busy: Boolean = false,
    val message: Message? = null,
)

/** The profile of [username], the own one for null. */
class ProfileViewModel(private val graph: AppGraph, private val username: String?) : ViewModel() {
    private val _state = MutableStateFlow(ProfileState())
    val state: StateFlow<ProfileState> = _state

    private val name: String? get() = username ?: graph.account.user?.username

    init {
        load()
        // The own XP comes from the shared tracker, so it follows every level and game.
        if (username == null) viewModelScope.launch {
            var level: Int? = null
            graph.progress.progress.collect { progress ->
                _state.update { it.copy(progress = progress) }
                // A new level may unlock skins.
                if (progress != null && level != null && progress.level != level) load()
                level = progress?.level
            }
        }
    }

    /** Reloads the profile, and the XP of the own one. */
    fun refresh() {
        load()
        if (username == null) graph.progress.request()
    }

    private fun load() {
        val name = name ?: return
        viewModelScope.launch {
            graph.call(::fail) {
                val profile = graph.account.api().profile(name)
                val self = profile.relation == Relations.SELF
                val skins = if (self) graph.account.api().skins() else emptyList()
                val avatars = if (self) graph.account.api().avatars() else emptyList()
                _state.update { it.copy(profile = profile, skins = skins, avatars = avatars) }
            }
        }
    }

    /** Whether [avatar] can be picked: the default, the current one and those the level unlocked. */
    fun owns(avatar: String): Boolean {
        val progress = _state.value.progress ?: return true
        return avatar == "default" || avatar == graph.account.user?.avatar || progress.item(UnlockKinds.AVATAR, avatar)?.unlocked != false
    }

    /** Makes [avatar] the own one, or tells the level that unlocks it when it is locked. */
    fun selectAvatar(avatar: String) {
        val s = _state.value
        if (s.busy || avatar == s.profile?.avatar) return
        if (!owns(avatar)) {
            val item = s.progress?.item(UnlockKinds.AVATAR, avatar) ?: return
            _state.update { it.copy(message = { unlocksAt(item.level) }) }
            return
        }
        val me = graph.account.user ?: return
        _state.update { it.copy(busy = true, message = null) }
        viewModelScope.launch {
            graph.call(::fail) {
                val user = graph.account.api().updateProfile(UpdateProfileBody(me.displayName, avatar, me.locale))
                graph.account.updated(user)
                _state.update { it.copy(profile = it.profile?.copy(avatar = user.avatar)) }
            }
            _state.update { it.copy(busy = false) }
        }
    }

    fun selectSkin(skin: SkinDto) {
        if (_state.value.busy) return
        if (!skin.unlocked) {
            val item = _state.value.progress?.item(UnlockKinds.SKIN, skin.name) ?: return
            _state.update { it.copy(message = { unlocksAt(item.level) }) }
            return
        }
        _state.update { it.copy(busy = true, message = null) }
        viewModelScope.launch {
            graph.call(::fail) { select(skin.name) }
            _state.update { it.copy(busy = false) }
        }
    }

    private suspend fun select(name: String) {
        val user = graph.account.api().selectSkin(name)
        graph.account.updated(user)
        _state.update { it.copy(profile = it.profile?.copy(skin = user.skin)) }
    }

    /** Adds the player as a friend, accepts their request or ends the friendship. */
    fun befriend() = relation { profile ->
        if (profile.relation == Relations.FRIENDS || profile.relation == Relations.OUTGOING) graph.account.api().removeFriend(profile.id)
        else graph.account.api().sendFriendRequest(profile.username)
    }

    private fun relation(block: suspend (ProfileDto) -> Unit) {
        val profile = _state.value.profile ?: return
        viewModelScope.launch {
            graph.call(::fail) { block(profile) }
            load()
        }
    }

    private fun fail(message: Message) = _state.update { it.copy(message = message) }
}

// Settings.

data class SettingsState(
    val displayName: String = "",
    val currentPassword: String = "",
    val newPassword: String = "",
    val sessions: List<SessionDto> = emptyList(),
    val deletePassword: String? = null,
    /** False for accounts that only log in through the login provider. */
    val hasPassword: Boolean = true,
    /** False on servers that only allow the login provider. */
    val passwordLogin: Boolean = true,
    /** Name of the login provider, empty without one or until the server answered. */
    val ssoName: String = "",
    val ssoLinked: Boolean = false,
    val busy: Boolean = false,
    val message: Message? = null,
    val notice: Message? = null,
)

class SettingsViewModel(private val graph: AppGraph) : ViewModel() {
    private val _state = MutableStateFlow(SettingsState())
    val state: StateFlow<SettingsState> = _state
    val language = graph.account.language
    val account = graph.account.state

    init {
        val user = graph.account.user
        if (user != null) {
            _state.update { it.copy(displayName = user.displayName) }
            viewModelScope.launch {
                graph.call(::fail) {
                    val sessions = graph.account.api().sessions()
                    _state.update { it.copy(sessions = sessions) }
                }
            }
            viewModelScope.launch {
                // Now, and again when the browser comes back from linking.
                graph.links.collect { loadSignIn() }
            }
        }
    }

    /** Older servers do not know this, the password stays then. */
    private suspend fun loadSignIn() = graph.call({ }) {
        val methods = graph.account.api().signInMethods()
        val config = graph.account.authConfig()
        _state.update {
            it.copy(
                hasPassword = methods.password,
                passwordLogin = config.passwordLoginEnabled,
                ssoName = config.ssoName,
                ssoLinked = methods.sso,
            )
        }
    }

    /** Continues in the browser, which comes back through [AppGraph.openLink]. */
    fun linkSSO(openUri: (String) -> Unit) = busy {
        openUri(graph.account.startSSO(graph.account.user?.locale ?: "en"))
    }

    fun unlinkSSO() = busy {
        graph.account.api().unlinkSSO()
        _state.update { it.copy(ssoLinked = false, notice = { ssoUnlinked }) }
    }

    fun edit(change: (SettingsState) -> SettingsState) = _state.update { change(it).copy(message = null, notice = null) }

    /** Changes the language of the app, and the one of the account the website uses. */
    fun setLanguage(code: String?) {
        graph.account.setLanguage(code)
        val user = graph.account.user ?: return
        if (code == null || code == user.locale) return
        busy { saveProfile(locale = code) }
    }

    fun saveProfile() = busy {
        saveProfile(locale = graph.account.user?.locale ?: "en")
        _state.update { it.copy(notice = { saved }) }
    }

    private suspend fun saveProfile(locale: String) {
        val s = _state.value
        // The avatar is picked on the profile, saving here keeps the current one.
        val avatar = graph.account.user?.avatar ?: "default"
        val user = graph.account.api().updateProfile(UpdateProfileBody(s.displayName.trim(), avatar, locale))
        graph.account.updated(user)
    }

    fun changePassword() = busy {
        val s = _state.value
        if (s.newPassword.length < 8) {
            _state.update { it.copy(message = { passwordHint }) }
            return@busy
        }
        graph.account.api().changePassword(s.currentPassword, s.newPassword)
        _state.update { it.copy(currentPassword = "", newPassword = "", hasPassword = true, notice = { passwordChanged }) }
        // The other devices are logged out now.
        val sessions = graph.account.api().sessions()
        _state.update { it.copy(sessions = sessions) }
    }

    fun revoke(session: SessionDto) = busy {
        graph.account.api().revokeSession(session.id)
        _state.update { it.copy(sessions = it.sessions - session) }
    }

    fun askDelete(open: Boolean) = _state.update { it.copy(deletePassword = if (open) "" else null) }

    fun delete() = busy {
        val password = _state.value.deletePassword ?: return@busy
        graph.account.api().deleteAccount(password)
        _state.update { it.copy(deletePassword = null) }
        graph.accountDeleted()
    }

    private fun busy(block: suspend () -> Unit) {
        if (_state.value.busy) return
        _state.update { it.copy(busy = true, message = null, notice = null) }
        viewModelScope.launch {
            graph.call(::fail) { block() }
            _state.update { it.copy(busy = false) }
        }
    }

    private fun fail(message: Message) = _state.update { it.copy(message = message) }
}

