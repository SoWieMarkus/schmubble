package sowiemark.us.schmubble.ui

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.SegmentedButton
import androidx.compose.material3.SegmentedButtonDefaults
import androidx.compose.material3.SingleChoiceSegmentedButtonRow
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.unit.dp
import androidx.lifecycle.ViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import sowiemark.us.schmubble.AppGraph
import sowiemark.us.schmubble.account.AccountState
import sowiemark.us.schmubble.sync.SyncProblem
import sowiemark.us.schmubble.sync.SyncStatus
import sowiemark.us.schmubble.ui.i18n.LocalTexts
import sowiemark.us.schmubble.ui.i18n.Message
import sowiemark.us.schmubble.ui.i18n.Texts
import kotlin.time.Clock

enum class AccountMode { SignIn, Register }

data class AccountUiState(
    val mode: AccountMode = AccountMode.SignIn,
    val username: String = "",
    val password: String = "",
    val displayName: String = "",
    val serverUrl: String = "",
    val busy: Boolean = false,
    val error: Message? = null,
    /** Asks before logging out while this many moves are not synced. */
    val confirmSignOut: Long? = null,
)

class AccountViewModel(private val graph: AppGraph) : ViewModel() {
    private val _state = MutableStateFlow(AccountUiState(serverUrl = graph.account.serverUrl))
    val state: StateFlow<AccountUiState> = _state
    val account = graph.account.state
    val sync = graph.sync.status

    fun edit(change: (AccountUiState) -> AccountUiState) = _state.update { change(it).copy(error = null) }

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

@Composable
fun AccountScreen(viewModel: AccountViewModel) {
    val t = LocalTexts.current
    val state by viewModel.state.collectAsStateWithLifecycle()
    val account by viewModel.account.collectAsStateWithLifecycle()
    val sync by viewModel.sync.collectAsStateWithLifecycle()
    Column(
        Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(16.dp),
        verticalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        when (val a = account) {
            is AccountState.LoggedIn -> SignedIn(a, sync, state, viewModel)
            is AccountState.LoggedOut -> SignInForm(a, state, viewModel)
        }
    }
    state.confirmSignOut?.let { pending ->
        AlertDialog(
            onDismissRequest = viewModel::dismissSignOut,
            title = { Text(t.logoutTitle) },
            text = { Text(t.logoutLoses(pending)) },
            confirmButton = { TextButton(onClick = { viewModel.signOut(force = true) }) { Text(t.logout) } },
            dismissButton = { TextButton(onClick = viewModel::dismissSignOut) { Text(t.cancel) } },
        )
    }
}

@Composable
private fun SignedIn(account: AccountState.LoggedIn, sync: SyncStatus, state: AccountUiState, viewModel: AccountViewModel) {
    val t = LocalTexts.current
    Text(account.user.displayName, style = MaterialTheme.typography.headlineMedium)
    Text(t.signedInAs(account.user.username, state.serverUrl), style = MaterialTheme.typography.bodyMedium)
    Text(t.syncIntro, style = MaterialTheme.typography.bodyMedium)
    Text(syncSummary(t, sync, loggedIn = true), style = MaterialTheme.typography.bodyMedium)
    if (sync.rejected.isNotEmpty()) {
        Text(
            t.rejected(sync.rejected.values.sum(), sync.rejected.keys.joinToString()),
            color = MaterialTheme.colorScheme.error,
            style = MaterialTheme.typography.bodySmall,
        )
    }
    state.error?.let { Text(it(t), color = MaterialTheme.colorScheme.error) }
    Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
        Button(onClick = viewModel::syncNow, enabled = !state.busy && !sync.running) { Text(t.syncNow) }
        OutlinedButton(onClick = { viewModel.signOut() }, enabled = !state.busy) { Text(t.logout) }
        if (state.busy || sync.running) CircularProgressIndicator(Modifier.size(24.dp))
    }
}

@Composable
private fun SignInForm(account: AccountState.LoggedOut, state: AccountUiState, viewModel: AccountViewModel) {
    val t = LocalTexts.current
    Text(t.account, style = MaterialTheme.typography.headlineMedium)
    Text(t.accountIntro, style = MaterialTheme.typography.bodyMedium)
    if (account.expired) Text(t.sessionEndedLogin, color = MaterialTheme.colorScheme.error)
    SingleChoiceSegmentedButtonRow(Modifier.fillMaxWidth()) {
        AccountMode.entries.forEachIndexed { index, mode ->
            SegmentedButton(
                selected = state.mode == mode,
                onClick = { viewModel.edit { it.copy(mode = mode) } },
                shape = SegmentedButtonDefaults.itemShape(index, AccountMode.entries.size),
            ) { Text(if (mode == AccountMode.SignIn) t.login else t.register) }
        }
    }
    OutlinedTextField(
        value = state.username,
        onValueChange = { v -> viewModel.edit { it.copy(username = v) } },
        label = { Text(t.username) },
        supportingText = if (state.mode == AccountMode.Register) ({ Text(t.usernameHint) }) else null,
        singleLine = true,
        keyboardOptions = KeyboardOptions(autoCorrectEnabled = false, imeAction = ImeAction.Next),
        modifier = Modifier.fillMaxWidth(),
    )
    if (state.mode == AccountMode.Register) {
        OutlinedTextField(
            value = state.displayName,
            onValueChange = { v -> viewModel.edit { it.copy(displayName = v) } },
            label = { Text(t.displayNameOptional) },
            singleLine = true,
            modifier = Modifier.fillMaxWidth(),
        )
    }
    OutlinedTextField(
        value = state.password,
        onValueChange = { v -> viewModel.edit { it.copy(password = v) } },
        label = { Text(t.password) },
        supportingText = if (state.mode == AccountMode.Register) ({ Text(t.passwordHint) }) else null,
        singleLine = true,
        visualTransformation = PasswordVisualTransformation(),
        keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password, imeAction = ImeAction.Done),
        modifier = Modifier.fillMaxWidth(),
    )
    OutlinedTextField(
        value = state.serverUrl,
        onValueChange = { v -> viewModel.edit { it.copy(serverUrl = v) } },
        label = { Text(t.server) },
        singleLine = true,
        keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Uri, autoCorrectEnabled = false),
        modifier = Modifier.fillMaxWidth(),
    )
    state.error?.let { Text(it(t), color = MaterialTheme.colorScheme.error) }
    Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
        Button(onClick = viewModel::submit, enabled = !state.busy) {
            Text(if (state.mode == AccountMode.SignIn) t.login else t.createAccount)
        }
        if (state.busy) CircularProgressIndicator(Modifier.size(24.dp))
    }
}

/** The account card of the home screen. */
@Composable
fun AccountCard(graph: AppGraph, account: AccountState, sync: SyncStatus, onClick: () -> Unit, modifier: Modifier = Modifier) {
    val t = LocalTexts.current
    Card(modifier.fillMaxWidth().clickable(onClick = onClick)) {
        Row(Modifier.padding(16.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            if (account is AccountState.LoggedIn) Avatar(graph, account.user.avatar, account.user.displayName)
            Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                when (account) {
                    is AccountState.LoggedIn -> Text(account.user.displayName, style = MaterialTheme.typography.titleMedium)
                    is AccountState.LoggedOut -> Text(if (account.expired) t.sessionEnded else t.loginPrompt, style = MaterialTheme.typography.titleMedium)
                }
                Text(syncSummary(t, sync, loggedIn = account is AccountState.LoggedIn), style = MaterialTheme.typography.bodySmall)
            }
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
