package sowiemark.us.schmubble.ui

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.FilterChip
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.unit.dp
import androidx.lifecycle.ViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewModelScope
import coil3.compose.AsyncImage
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
import sowiemark.us.schmubble.api.skinUrl
import sowiemark.us.schmubble.api.skins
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

@Composable
fun FriendsScreen(graph: AppGraph, viewModel: FriendsViewModel, onProfile: (String) -> Unit) {
    val t = LocalTexts.current
    val state by viewModel.state.collectAsStateWithLifecycle()
    val overview = state.overview
    Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Text(t.friends, style = MaterialTheme.typography.headlineSmall)
        OutlinedTextField(
            value = state.query,
            onValueChange = viewModel::query,
            label = { Text(t.search) },
            supportingText = { Text(t.searchHint) },
            singleLine = true,
            keyboardOptions = KeyboardOptions(autoCorrectEnabled = false),
            modifier = Modifier.fillMaxWidth(),
        )
        state.message?.let { Text(it(t), color = MaterialTheme.colorScheme.error) }
        state.notice?.let { Text(it(t), color = MaterialTheme.colorScheme.primary) }
        if (state.searched && state.results.isEmpty()) Text(t.noResults)
        for (result in state.results) {
            PersonRow(graph, result.summary, onClick = { onProfile(result.username) }) {
                when (result.relation) {
                    Relations.NONE -> Button(onClick = { viewModel.add(result.summary) }) { Text(t.add) }
                    Relations.OUTGOING -> Text(t.requested, style = MaterialTheme.typography.bodySmall)
                    Relations.INCOMING -> Button(onClick = { viewModel.accept(result.summary) }) { Text(t.acceptRequest) }
                    Relations.FRIENDS -> Text(t.relationFriends, style = MaterialTheme.typography.bodySmall)
                }
            }
        }
        if (state.query.isNotEmpty()) HorizontalDivider()

        if (overview.incoming.isNotEmpty()) {
            Text(t.incoming, style = MaterialTheme.typography.titleMedium)
            for (request in overview.incoming) {
                PersonRow(graph, request.user, onClick = { onProfile(request.user.username) }) {
                    Button(onClick = { viewModel.accept(request.user) }) { Text(t.acceptRequest) }
                    TextButton(onClick = { viewModel.drop(request.user) }) { Text(t.decline) }
                }
            }
        }
        Text(t.friendList, style = MaterialTheme.typography.titleMedium)
        if (state.loading) CircularProgressIndicator()
        if (!state.loading && overview.friends.isEmpty()) {
            Text(t.noFriends, fontWeight = FontWeight.SemiBold)
            Text(t.noFriendsHint, style = MaterialTheme.typography.bodySmall)
        }
        for (friend in overview.friends.sortedByDescending { it.online }) {
            PersonRow(graph, friend.user, online = friend.online, onClick = { onProfile(friend.user.username) }) {
                TextButton(onClick = { viewModel.askRemove(friend.user) }) { Text(t.removeFriend) }
            }
        }
        if (overview.outgoing.isNotEmpty()) {
            Text(t.outgoing, style = MaterialTheme.typography.titleMedium)
            for (request in overview.outgoing) {
                PersonRow(graph, request.user, onClick = { onProfile(request.user.username) }) {
                    TextButton(onClick = { viewModel.drop(request.user) }) { Text(t.withdraw) }
                }
            }
        }
    }
    state.confirmRemove?.let { user ->
        AlertDialog(
            onDismissRequest = { viewModel.askRemove(null) },
            text = { Text(t.removeConfirm(user.displayName)) },
            confirmButton = { TextButton(onClick = viewModel::remove) { Text(t.removeFriend) } },
            dismissButton = { TextButton(onClick = { viewModel.askRemove(null) }) { Text(t.cancel) } },
        )
    }
}

@Composable
private fun PersonRow(
    graph: AppGraph,
    user: UserSummary,
    online: Boolean = false,
    onClick: () -> Unit,
    actions: @Composable () -> Unit,
) {
    val t = LocalTexts.current
    Row(Modifier.fillMaxWidth().clickable(onClick = onClick), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
        Avatar(graph, user.avatar, user.displayName)
        Column(Modifier.weight(1f)) {
            Text(user.displayName, fontWeight = FontWeight.SemiBold)
            Text("@${user.username}" + if (online) " · ${t.online}" else "", style = MaterialTheme.typography.bodySmall)
        }
        actions()
    }
}

// Profile.

data class ProfileState(
    val profile: ProfileDto? = null,
    val skins: List<SkinDto> = emptyList(),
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
    }

    private fun load() {
        val name = name ?: return
        viewModelScope.launch {
            graph.call(::fail) {
                val profile = graph.account.api().profile(name)
                val skins = if (profile.relation == Relations.SELF) graph.account.api().skins() else emptyList()
                _state.update { it.copy(profile = profile, skins = skins) }
            }
        }
    }

    fun selectSkin(skin: SkinDto) {
        if (!skin.unlocked || _state.value.busy) return
        _state.update { it.copy(busy = true, message = null) }
        viewModelScope.launch {
            graph.call(::fail) {
                val user = graph.account.api().selectSkin(skin.name)
                graph.account.updated(user)
                _state.update { it.copy(profile = it.profile?.copy(skin = user.skin)) }
            }
            _state.update { it.copy(busy = false) }
        }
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

@Composable
fun ProfileScreen(graph: AppGraph, viewModel: ProfileViewModel, onSettings: () -> Unit) {
    val t = LocalTexts.current
    val state by viewModel.state.collectAsStateWithLifecycle()
    val profile = state.profile ?: return run {
        Column(Modifier.fillMaxSize().padding(16.dp)) {
            state.message?.let { Text(it(t), color = MaterialTheme.colorScheme.error) } ?: CircularProgressIndicator()
        }
    }
    val self = profile.relation == Relations.SELF
    Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(16.dp)) {
            Avatar(graph, profile.avatar, profile.displayName, size = 72.dp)
            Column(Modifier.weight(1f)) {
                Text(profile.displayName, style = MaterialTheme.typography.headlineSmall)
                Text("@${profile.username}", style = MaterialTheme.typography.bodyMedium)
                if (profile.createdAt.isNotEmpty()) Text(t.member(day(profile.createdAt, t.code)), style = MaterialTheme.typography.bodySmall)
            }
        }
        if (self) {
            OutlinedButton(onClick = onSettings) { Text(t.settings) }
        } else {
            val label = when (profile.relation) {
                Relations.FRIENDS -> t.relationFriends
                Relations.INCOMING -> t.relationIncoming
                Relations.OUTGOING -> t.relationOutgoing
                else -> null
            }
            label?.let { Text(it, color = MaterialTheme.colorScheme.primary) }
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                when (profile.relation) {
                    Relations.NONE -> Button(onClick = viewModel::befriend) { Text(t.add) }
                    Relations.INCOMING -> Button(onClick = viewModel::befriend) { Text(t.acceptRequest) }
                    Relations.OUTGOING -> OutlinedButton(onClick = viewModel::befriend) { Text(t.withdraw) }
                    Relations.FRIENDS -> OutlinedButton(onClick = viewModel::befriend) { Text(t.removeFriend) }
                }
            }
        }
        state.message?.let { Text(it(t), color = MaterialTheme.colorScheme.error) }

        val stats = profile.stats
        FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Stat(t.statsFinished, stats.gamesFinished.toString())
            Stat(t.statsWon, stats.gamesWon.toString())
            Stat(t.statsBestGame, stats.bestGameScore.toString())
            Stat(t.statsBestMove, if (stats.bestMoveWord.isEmpty()) t.noBestMove else "${stats.bestMoveWord} ${stats.bestMoveScore}")
        }

        if (self && state.skins.isNotEmpty()) {
            Text(t.skins, style = MaterialTheme.typography.titleMedium)
            FlowRow(horizontalArrangement = Arrangement.spacedBy(12.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                for (skin in state.skins) {
                    SkinCell(graph, skin, selected = skin.name == profile.skin, onClick = { viewModel.selectSkin(skin) })
                }
            }
        }
    }
}

@Composable
private fun Stat(label: String, value: String) {
    Card(Modifier.width(160.dp)) {
        Column(Modifier.padding(12.dp)) {
            Text(value, style = MaterialTheme.typography.titleLarge)
            Text(label, style = MaterialTheme.typography.bodySmall)
        }
    }
}

@Composable
private fun SkinCell(graph: AppGraph, skin: SkinDto, selected: Boolean, onClick: () -> Unit) {
    val t = LocalTexts.current
    Column(Modifier.width(88.dp).clickable(enabled = skin.unlocked, onClick = onClick), horizontalAlignment = Alignment.CenterHorizontally) {
        Box(
            Modifier.size(72.dp)
                .clip(RoundedCornerShape(12.dp))
                .border(
                    if (selected) BorderStroke(3.dp, MaterialTheme.colorScheme.primary) else BorderStroke(1.dp, MaterialTheme.colorScheme.outlineVariant),
                    RoundedCornerShape(12.dp),
                )
                .alpha(if (skin.unlocked) 1f else 0.35f),
            contentAlignment = Alignment.Center,
        ) {
            if (skin.name == "default") {
                TileView(sowiemark.us.schmubble.game.Tile("S", 1), 56.dp)
            } else {
                AsyncImage(model = graph.account.api().skinUrl(skin.name), contentDescription = skin.name, contentScale = ContentScale.Crop, modifier = Modifier.size(72.dp))
            }
        }
        Text(
            if (skin.name == "default") t.skinDefault else skin.name.replaceFirstChar { it.uppercase() },
            style = MaterialTheme.typography.bodySmall,
        )
        if (!skin.unlocked) Text(t.skinLocked, style = MaterialTheme.typography.labelSmall)
    }
}

// Settings.

data class SettingsState(
    val displayName: String = "",
    val avatar: String = "",
    val avatars: List<String> = emptyList(),
    val currentPassword: String = "",
    val newPassword: String = "",
    val sessions: List<SessionDto> = emptyList(),
    val deletePassword: String? = null,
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
            _state.update { it.copy(displayName = user.displayName, avatar = user.avatar) }
            viewModelScope.launch {
                graph.call(::fail) {
                    val avatars = graph.account.api().avatars()
                    val sessions = graph.account.api().sessions()
                    _state.update { it.copy(avatars = avatars, sessions = sessions) }
                }
            }
        }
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
        val user = graph.account.api().updateProfile(UpdateProfileBody(s.displayName.trim(), s.avatar, locale))
        graph.account.updated(user)
    }

    fun changePassword() = busy {
        val s = _state.value
        if (s.newPassword.length < 8) {
            _state.update { it.copy(message = { passwordHint }) }
            return@busy
        }
        graph.account.api().changePassword(s.currentPassword, s.newPassword)
        _state.update { it.copy(currentPassword = "", newPassword = "", notice = { passwordChanged }) }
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

@Composable
fun SettingsScreen(graph: AppGraph, viewModel: SettingsViewModel) {
    val t = LocalTexts.current
    val state by viewModel.state.collectAsStateWithLifecycle()
    val language by viewModel.language.collectAsStateWithLifecycle()
    val account by viewModel.account.collectAsStateWithLifecycle()
    val loggedIn = account is sowiemark.us.schmubble.account.AccountState.LoggedIn
    Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Text(t.settings, style = MaterialTheme.typography.headlineSmall)
        state.message?.let { Text(it(t), color = MaterialTheme.colorScheme.error) }
        state.notice?.let { Text(it(t), color = MaterialTheme.colorScheme.primary) }

        Text(t.uiLanguage, style = MaterialTheme.typography.titleMedium)
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            FilterChip(selected = language == null, onClick = { viewModel.setLanguage(null) }, label = { Text(t.systemLanguage) })
            for (code in listOf("de", "en")) {
                FilterChip(selected = language == code, onClick = { viewModel.setLanguage(code) }, label = { Text(t.languageName(code)) })
            }
        }
        if (!loggedIn) return@Column

        HorizontalDivider()
        Text(t.profile, style = MaterialTheme.typography.titleMedium)
        OutlinedTextField(
            value = state.displayName,
            onValueChange = { v -> viewModel.edit { it.copy(displayName = v) } },
            label = { Text(t.displayName) },
            singleLine = true,
            modifier = Modifier.fillMaxWidth(),
        )
        Text(t.avatar, style = MaterialTheme.typography.titleSmall)
        FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            for (avatar in state.avatars) {
                val selected = avatar == state.avatar
                Box(
                    Modifier.clip(CircleShape)
                        .border(if (selected) BorderStroke(3.dp, MaterialTheme.colorScheme.primary) else BorderStroke(0.dp, MaterialTheme.colorScheme.surface), CircleShape)
                        .clickable { viewModel.edit { it.copy(avatar = avatar) } }
                        .padding(3.dp),
                ) { Avatar(graph, avatar, avatar, size = 52.dp) }
            }
        }
        Button(onClick = viewModel::saveProfile, enabled = !state.busy && state.displayName.isNotBlank()) { Text(t.save) }

        HorizontalDivider()
        Text(t.password, style = MaterialTheme.typography.titleMedium)
        OutlinedTextField(
            value = state.currentPassword,
            onValueChange = { v -> viewModel.edit { it.copy(currentPassword = v) } },
            label = { Text(t.currentPassword) },
            singleLine = true,
            visualTransformation = PasswordVisualTransformation(),
            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password),
            modifier = Modifier.fillMaxWidth(),
        )
        OutlinedTextField(
            value = state.newPassword,
            onValueChange = { v -> viewModel.edit { it.copy(newPassword = v) } },
            label = { Text(t.newPassword) },
            supportingText = { Text(t.passwordHint) },
            singleLine = true,
            visualTransformation = PasswordVisualTransformation(),
            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password),
            modifier = Modifier.fillMaxWidth(),
        )
        Button(onClick = viewModel::changePassword, enabled = !state.busy && state.currentPassword.isNotEmpty() && state.newPassword.isNotEmpty()) {
            Text(t.changePassword)
        }

        HorizontalDivider()
        Text(t.sessions, style = MaterialTheme.typography.titleMedium)
        for (session in state.sessions.sortedByDescending { it.current }) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Column(Modifier.weight(1f)) {
                    Text(if (session.current) t.thisDevice else session.userAgent.ifEmpty { session.ip }, fontWeight = FontWeight.SemiBold, maxLines = 1)
                    val seen = minutesSince(session.lastSeenAt)?.let { t.lastSeen(t.ago(it)) }.orEmpty()
                    Text(listOf(session.ip, seen).filter { it.isNotEmpty() }.joinToString(" · "), style = MaterialTheme.typography.bodySmall)
                }
                if (!session.current) TextButton(onClick = { viewModel.revoke(session) }, enabled = !state.busy) { Text(t.revoke) }
            }
        }

        HorizontalDivider()
        Text(t.danger, style = MaterialTheme.typography.titleMedium, color = MaterialTheme.colorScheme.error)
        Text(t.dangerHint, style = MaterialTheme.typography.bodySmall)
        OutlinedButton(onClick = { viewModel.askDelete(true) }) { Text(t.deleteAccount, color = MaterialTheme.colorScheme.error) }
    }

    state.deletePassword?.let { password ->
        AlertDialog(
            onDismissRequest = { viewModel.askDelete(false) },
            title = { Text(t.deleteAccount) },
            text = {
                Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text(t.deleteConfirm)
                    OutlinedTextField(
                        value = password,
                        onValueChange = { v -> viewModel.edit { it.copy(deletePassword = v) } },
                        label = { Text(t.password) },
                        singleLine = true,
                        visualTransformation = PasswordVisualTransformation(),
                    )
                    state.message?.let { Text(it(t), color = MaterialTheme.colorScheme.error) }
                }
            },
            confirmButton = {
                TextButton(onClick = viewModel::delete, enabled = password.isNotEmpty() && !state.busy) {
                    Text(t.deleteAccount, color = MaterialTheme.colorScheme.error)
                }
            },
            dismissButton = { TextButton(onClick = { viewModel.askDelete(false) }) { Text(t.cancel) } },
        )
    }
}
