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
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import sowiemark.us.schmubble.AppGraph
import sowiemark.us.schmubble.account.AccountState
import sowiemark.us.schmubble.api.ApiException
import sowiemark.us.schmubble.sync.SyncProblem
import sowiemark.us.schmubble.sync.SyncStatus
import kotlin.time.Clock

enum class AccountMode { SignIn, Register }

data class AccountUiState(
    val mode: AccountMode = AccountMode.SignIn,
    val username: String = "",
    val password: String = "",
    val displayName: String = "",
    val serverUrl: String = "",
    val busy: Boolean = false,
    val error: String? = null,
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
        val problem = when {
            s.username.isBlank() || s.password.isEmpty() -> "Enter your username and password."
            s.mode == AccountMode.Register && s.username.trim().length < 3 -> "The username needs at least 3 characters."
            s.mode == AccountMode.Register && s.password.length < 8 -> "The password needs at least 8 characters."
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
            val error = try {
                block()
                null
            } catch (e: CancellationException) {
                throw e
            } catch (e: ApiException) {
                e.message
            } catch (e: Exception) {
                "The server cannot be reached."
            }
            _state.update { it.copy(busy = false, error = error) }
        }
    }
}

@Composable
fun AccountScreen(viewModel: AccountViewModel) {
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
            title = { Text("Log out?") },
            text = { Text("$pending level ${if (pending == 1L) "move has" else "moves have"} not reached the server yet and will be lost.") },
            confirmButton = { TextButton(onClick = { viewModel.signOut(force = true) }) { Text("Log out") } },
            dismissButton = { TextButton(onClick = viewModel::dismissSignOut) { Text("Cancel") } },
        )
    }
}

@Composable
private fun SignedIn(account: AccountState.LoggedIn, sync: SyncStatus, state: AccountUiState, viewModel: AccountViewModel) {
    Text(account.user.displayName, style = MaterialTheme.typography.headlineMedium)
    Text("@${account.user.username} on ${state.serverUrl}", style = MaterialTheme.typography.bodyMedium)
    Text(
        "Your level medals sync with this account, also the ones you play offline.",
        style = MaterialTheme.typography.bodyMedium,
    )
    Text(syncSummary(sync, loggedIn = true), style = MaterialTheme.typography.bodyMedium)
    if (sync.rejected.isNotEmpty()) {
        Text(
            "The server did not count ${sync.rejected.values.sum()} moves: ${sync.rejected.keys.joinToString()}",
            color = MaterialTheme.colorScheme.error,
            style = MaterialTheme.typography.bodySmall,
        )
    }
    state.error?.let { Text(it, color = MaterialTheme.colorScheme.error) }
    Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
        Button(onClick = viewModel::syncNow, enabled = !state.busy && !sync.running) { Text("Sync now") }
        OutlinedButton(onClick = { viewModel.signOut() }, enabled = !state.busy) { Text("Log out") }
        if (state.busy || sync.running) CircularProgressIndicator(Modifier.size(24.dp))
    }
}

@Composable
private fun SignInForm(account: AccountState.LoggedOut, state: AccountUiState, viewModel: AccountViewModel) {
    Text("Account", style = MaterialTheme.typography.headlineMedium)
    Text(
        "Everything works without an account. With one, your level medals reach your other devices and the website.",
        style = MaterialTheme.typography.bodyMedium,
    )
    if (account.expired) Text("Your session ended, please log in again.", color = MaterialTheme.colorScheme.error)
    SingleChoiceSegmentedButtonRow(Modifier.fillMaxWidth()) {
        AccountMode.entries.forEachIndexed { index, mode ->
            SegmentedButton(
                selected = state.mode == mode,
                onClick = { viewModel.edit { it.copy(mode = mode) } },
                shape = SegmentedButtonDefaults.itemShape(index, AccountMode.entries.size),
            ) { Text(if (mode == AccountMode.SignIn) "Log in" else "Register") }
        }
    }
    OutlinedTextField(
        value = state.username,
        onValueChange = { v -> viewModel.edit { it.copy(username = v) } },
        label = { Text("Username") },
        singleLine = true,
        keyboardOptions = KeyboardOptions(autoCorrectEnabled = false, imeAction = ImeAction.Next),
        modifier = Modifier.fillMaxWidth(),
    )
    if (state.mode == AccountMode.Register) {
        OutlinedTextField(
            value = state.displayName,
            onValueChange = { v -> viewModel.edit { it.copy(displayName = v) } },
            label = { Text("Display name (optional)") },
            singleLine = true,
            modifier = Modifier.fillMaxWidth(),
        )
    }
    OutlinedTextField(
        value = state.password,
        onValueChange = { v -> viewModel.edit { it.copy(password = v) } },
        label = { Text("Password") },
        singleLine = true,
        visualTransformation = PasswordVisualTransformation(),
        keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password, imeAction = ImeAction.Done),
        modifier = Modifier.fillMaxWidth(),
    )
    OutlinedTextField(
        value = state.serverUrl,
        onValueChange = { v -> viewModel.edit { it.copy(serverUrl = v) } },
        label = { Text("Server") },
        singleLine = true,
        keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Uri, autoCorrectEnabled = false),
        modifier = Modifier.fillMaxWidth(),
    )
    state.error?.let { Text(it, color = MaterialTheme.colorScheme.error) }
    Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
        Button(onClick = viewModel::submit, enabled = !state.busy) {
            Text(if (state.mode == AccountMode.SignIn) "Log in" else "Create account")
        }
        if (state.busy) CircularProgressIndicator(Modifier.size(24.dp))
    }
}

/** The account card of the home screen. */
@Composable
fun AccountCard(account: AccountState, sync: SyncStatus, onClick: () -> Unit, modifier: Modifier = Modifier) {
    Card(modifier.fillMaxWidth().clickable(onClick = onClick)) {
        Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
            when (account) {
                is AccountState.LoggedIn -> Text(account.user.displayName, style = MaterialTheme.typography.titleMedium)
                is AccountState.LoggedOut -> Text(
                    if (account.expired) "Session ended, log in again" else "Log in to keep your medals on every device",
                    style = MaterialTheme.typography.titleMedium,
                )
            }
            Text(syncSummary(sync, loggedIn = account is AccountState.LoggedIn), style = MaterialTheme.typography.bodySmall)
        }
    }
}

/** One line about the state of the sync. */
fun syncSummary(sync: SyncStatus, loggedIn: Boolean): String {
    val waiting = if (sync.pending > 0) " · ${sync.pending} ${if (sync.pending == 1L) "move waits" else "moves wait"} for the sync" else ""
    val state = when {
        sync.running -> "Syncing …"
        sync.problem == SyncProblem.Offline -> "Offline"
        sync.problem == SyncProblem.UpdateRequired -> "Update the app to get new levels"
        sync.problem == SyncProblem.SessionExpired -> "Not synced, the session ended"
        sync.problem == SyncProblem.Failed -> "Sync failed: ${sync.message.orEmpty()}"
        sync.lastSynced != null -> "Synced ${ago(sync.lastSynced)}"
        else -> "Not synced yet"
    }
    return if (loggedIn) state + waiting else state
}

private fun ago(at: kotlin.time.Instant): String {
    val minutes = (Clock.System.now() - at).inWholeMinutes
    return when {
        minutes < 1 -> "just now"
        minutes < 60 -> "$minutes min ago"
        minutes < 24 * 60 -> "${minutes / 60} h ago"
        else -> "${minutes / (24 * 60)} d ago"
    }
}
