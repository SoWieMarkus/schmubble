package sowiemark.us.schmubble.ui.screens

import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.expandVertically
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.shrinkVertically
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalUriHandler
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.intl.Locale
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import sowiemark.us.schmubble.AppGraph
import sowiemark.us.schmubble.account.AccountState
import sowiemark.us.schmubble.ui.AccountMode
import sowiemark.us.schmubble.ui.AccountViewModel
import sowiemark.us.schmubble.ui.Avatar
import sowiemark.us.schmubble.ui.i18n.LocalTexts
import sowiemark.us.schmubble.ui.kit.Button
import sowiemark.us.schmubble.ui.kit.ButtonSize
import sowiemark.us.schmubble.ui.kit.ButtonVariant
import sowiemark.us.schmubble.ui.kit.Icon
import sowiemark.us.schmubble.ui.kit.ListRow
import sowiemark.us.schmubble.ui.kit.Spinner
import sowiemark.us.schmubble.ui.kit.Card
import sowiemark.us.schmubble.ui.kit.ConfirmSheet
import sowiemark.us.schmubble.ui.kit.Icons
import sowiemark.us.schmubble.ui.kit.Logo
import sowiemark.us.schmubble.ui.kit.Schmubble
import sowiemark.us.schmubble.ui.kit.Segmented
import sowiemark.us.schmubble.ui.kit.Text
import sowiemark.us.schmubble.ui.kit.TextField
import sowiemark.us.schmubble.ui.shell.Page
import sowiemark.us.schmubble.ui.syncSummary

/** Login and registration. Closes itself once the player is logged in. */
@Composable
fun AccountScreen(viewModel: AccountViewModel, onBack: () -> Unit, onDone: () -> Unit) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    val state by viewModel.state.collectAsStateWithLifecycle()
    val account by viewModel.account.collectAsStateWithLifecycle()
    LaunchedEffect(account) { if (account is AccountState.LoggedIn) onDone() }
    LaunchedEffect(state.serverUrl) { viewModel.loadConfig(state.serverUrl) }
    val browser = LocalUriHandler.current
    val config = state.config
    val language by viewModel.language.collectAsStateWithLifecycle()
    val locale = language ?: Locale.current.language
    var advanced by remember { mutableStateOf(false) }
    val register = state.mode == AccountMode.Register

    Page(title = null, onBack = onBack, tabbed = false) {
        Column(Modifier.fillMaxWidth(), horizontalAlignment = Alignment.CenterHorizontally) {
            Spacer(Modifier.height(8.dp))
            Logo(tile = 30.dp)
            Spacer(Modifier.height(16.dp))
            Text(t.accountIntro, color = c.fgMuted, textAlign = androidx.compose.ui.text.style.TextAlign.Center)
        }
        if ((account as? AccountState.LoggedOut)?.expired == true) {
            Text(t.sessionEndedLogin, color = c.danger)
        }
        // Do not flash a form that may be turned off.
        if (config == null) Spinner(Modifier.align(Alignment.CenterHorizontally))
        else Card {
            Column(verticalArrangement = Arrangement.spacedBy(14.dp)) {
                if (config.passwordRegistrationEnabled) Segmented(
                    listOf(AccountMode.SignIn to t.login, AccountMode.Register to t.register),
                    state.mode,
                    { mode -> viewModel.edit { it.copy(mode = mode) } },
                    height = 40.dp,
                )
                if (config.passwordLoginEnabled) {
                    TextField(
                        state.username,
                        { v -> viewModel.edit { it.copy(username = v) } },
                        label = t.username,
                        hint = if (register) t.usernameHint else null,
                        keyboardType = KeyboardType.Ascii,
                    )
                    AnimatedVisibility(register, enter = expandVertically(ease()) + fadeIn(), exit = shrinkVertically(ease()) + fadeOut()) {
                        TextField(state.displayName, { v -> viewModel.edit { it.copy(displayName = v) } }, label = t.displayNameOptional)
                    }
                    TextField(
                        state.password,
                        { v -> viewModel.edit { it.copy(password = v) } },
                        label = t.password,
                        hint = if (register) t.passwordHint else null,
                        password = true,
                        imeAction = ImeAction.Done,
                        onImeAction = viewModel::submit,
                    )
                } else {
                    Text(t.ssoOnly(config.ssoName), color = c.fgMuted)
                }
                state.error?.let { Text(it(t), color = c.danger, style = Schmubble.type.small) }
                if (config.passwordLoginEnabled) Button(
                    if (register) t.createAccount else t.login,
                    viewModel::submit,
                    Modifier.fillMaxWidth(),
                    size = ButtonSize.Lg,
                    loading = state.busy,
                )
                if (config.ssoName.isNotEmpty()) Button(
                    t.loginWith(config.ssoName),
                    { viewModel.startSSO(locale, browser::openUri) },
                    Modifier.fillMaxWidth(),
                    variant = if (config.passwordLoginEnabled) ButtonVariant.Secondary else ButtonVariant.Primary,
                    size = ButtonSize.Lg,
                    enabled = !state.busy,
                )
            }
        }
        Button(t.server, { advanced = !advanced }, variant = ButtonVariant.Ghost, size = ButtonSize.Sm, icon = Icons.Globe)
        AnimatedVisibility(advanced, enter = expandVertically(ease()) + fadeIn(), exit = shrinkVertically(ease()) + fadeOut()) {
            TextField(state.serverUrl, { v -> viewModel.edit { it.copy(serverUrl = v) } }, label = t.server, keyboardType = KeyboardType.Uri)
        }
    }
}

/** The account card of the settings: who is logged in, the sync, logging out. */
@Composable
fun AccountSection(graph: AppGraph, viewModel: AccountViewModel, onLogin: () -> Unit, onDelete: (() -> Unit)? = null) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    val state by viewModel.state.collectAsStateWithLifecycle()
    val account by viewModel.account.collectAsStateWithLifecycle()
    val sync by viewModel.sync.collectAsStateWithLifecycle()
    Card {
        Text(t.account, style = Schmubble.type.title.copy(fontSize = 20.sp))
        Spacer(Modifier.height(12.dp))
        when (val a = account) {
            is AccountState.LoggedOut -> {
                Text(if (a.expired) t.sessionEndedLogin else t.accountIntro, color = c.fgMuted)
                Spacer(Modifier.height(12.dp))
                Button(t.login, onLogin, icon = Icons.LogIn)
            }
            is AccountState.LoggedIn -> {
                Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                    Avatar(graph, a.user.avatar, a.user.displayName, size = 44.dp)
                    Column(Modifier.weight(1f)) {
                        Text(a.user.displayName, style = Schmubble.type.bodyStrong)
                        Text(t.signedInAs(a.user.username, graph.account.serverUrl.removePrefix("https://")), style = Schmubble.type.small, color = c.fgMuted)
                    }
                }
                Spacer(Modifier.height(12.dp))
                Text(t.syncIntro, style = Schmubble.type.small, color = c.fgMuted)
                Text(syncSummary(t, sync, loggedIn = true), style = Schmubble.type.small, color = if (sync.problem != null) c.danger else c.fg)
                if (sync.rejected.isNotEmpty()) {
                    Text(t.rejected(sync.rejected.values.sum(), sync.rejected.keys.joinToString()), style = Schmubble.type.small, color = c.danger)
                }
                state.error?.let { Text(it(t), color = c.danger, style = Schmubble.type.small) }
                Spacer(Modifier.height(4.dp))
                // Rows instead of buttons side by side: long labels, like the German ones, get the whole width.
                ListRow(
                    t.syncNow,
                    onClick = if (state.busy || sync.running) null else viewModel::syncNow,
                    leading = { if (sync.running) Spinner(size = 20.dp) else Icon(Icons.RefreshCw, color = c.primaryInk) },
                )
                ListRow(
                    t.logout,
                    onClick = if (state.busy) null else ({ viewModel.signOut() }),
                    leading = { Icon(Icons.LogOut, color = c.danger) },
                    titleColor = c.danger,
                )
                if (onDelete != null) {
                    ListRow(
                        t.deleteAccount,
                        onClick = if (state.busy) null else onDelete,
                        leading = { Icon(Icons.Trash2, color = c.danger) },
                        titleColor = c.danger,
                    )
                }
            }
        }
    }
    ConfirmSheet(
        open = state.confirmSignOut != null,
        title = t.logoutTitle,
        text = state.confirmSignOut?.let { t.logoutLoses(it) },
        confirm = t.logout,
        cancel = t.cancel,
        onConfirm = { viewModel.signOut(force = true) },
        onDismiss = viewModel::dismissSignOut,
    )
}

private fun <T> ease() = sowiemark.us.schmubble.ui.kit.Motion.tween<T>()
