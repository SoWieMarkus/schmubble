package sowiemark.us.schmubble.ui.screens

import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.expandVertically
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.shrinkVertically
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalUriHandler
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import sowiemark.us.schmubble.AppGraph
import sowiemark.us.schmubble.account.AccountState
import sowiemark.us.schmubble.api.SessionDto
import sowiemark.us.schmubble.ui.AccountEdit
import sowiemark.us.schmubble.ui.AccountViewModel
import sowiemark.us.schmubble.ui.LoadState
import sowiemark.us.schmubble.ui.PushViewModel
import sowiemark.us.schmubble.ui.SettingsState
import sowiemark.us.schmubble.ui.SettingsViewModel
import sowiemark.us.schmubble.ui.i18n.LocalTexts
import sowiemark.us.schmubble.ui.kit.Button
import sowiemark.us.schmubble.ui.kit.ButtonVariant
import sowiemark.us.schmubble.ui.kit.ConfirmSheet
import sowiemark.us.schmubble.ui.kit.Divider
import sowiemark.us.schmubble.ui.kit.Icon
import sowiemark.us.schmubble.ui.kit.IconButton
import sowiemark.us.schmubble.ui.kit.Icons
import sowiemark.us.schmubble.ui.kit.ListRow
import sowiemark.us.schmubble.ui.kit.Motion
import sowiemark.us.schmubble.ui.kit.Radii
import sowiemark.us.schmubble.ui.kit.Schmubble
import sowiemark.us.schmubble.ui.kit.SectionTitle
import sowiemark.us.schmubble.ui.kit.Segmented
import sowiemark.us.schmubble.ui.kit.Sheet
import sowiemark.us.schmubble.ui.kit.Spinner
import sowiemark.us.schmubble.ui.kit.Switch
import sowiemark.us.schmubble.ui.kit.Text
import sowiemark.us.schmubble.ui.kit.TextField
import sowiemark.us.schmubble.ui.minutesSince
import sowiemark.us.schmubble.ui.shell.Page
import sowiemark.us.schmubble.ui.syncSummary

/** The start page of the settings: a row for every group, with its current value. */
@Composable
fun SettingsScreen(
    graph: AppGraph,
    settings: SettingsViewModel,
    push: PushViewModel,
    account: AccountViewModel,
    onLogin: () -> Unit,
    onAccount: () -> Unit,
    onAppearance: () -> Unit,
    onNotifications: () -> Unit,
    onApp: () -> Unit,
) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    val state by account.state.collectAsStateWithLifecycle()
    val accountState by account.account.collectAsStateWithLifecycle()
    val sync by account.sync.collectAsStateWithLifecycle()
    val language by settings.language.collectAsStateWithLifecycle()
    val theme by graph.account.theme.collectAsStateWithLifecycle()
    val pushState by push.state.collectAsStateWithLifecycle()
    val user = (accountState as? AccountState.LoggedIn)?.user
    Toasts(state.error)

    Page(t.settings) {
        Column {
            Divider()
            if (user != null) {
                PageRow(Icons.User, t.account, "${user.displayName} · @${user.username}", onAccount)
            } else {
                val expired = (accountState as? AccountState.LoggedOut)?.expired == true
                PageRow(Icons.LogIn, t.login, if (expired) t.sessionEndedLogin else t.accountIntro, onLogin)
            }
            PageRow(Icons.Palette, t.appearance, "${t.languageName(language ?: shownLanguage())}, ${t.themeName(theme)}", onAppearance)
            if (user != null && push.available) {
                val daily = pushState.settings?.takeIf { it.daily }
                val summary = when {
                    !pushState.enabled || pushState.load == LoadState.Unsupported -> t.pushOff
                    daily != null -> t.pushOnWithReminder(daily.dailyTime)
                    else -> t.pushOn
                }
                PageRow(Icons.Bell, t.notifications, summary, onNotifications)
            }
            PageRow(Icons.RefreshCw, t.appAndSync, syncSummary(t, sync, loggedIn = user != null), onApp)
        }
        if (user != null) ListRow(
            t.logout,
            onClick = { account.signOut() },
            leading = { if (state.busy) Spinner(size = 20.dp) else Icon(Icons.LogOut, color = c.danger) },
            titleColor = c.danger,
            enabled = !state.busy,
        )
    }

    ConfirmSheet(
        open = state.confirmSignOut != null,
        title = t.logoutTitle,
        text = state.confirmSignOut?.let { t.logoutLoses(it) },
        confirm = t.logout,
        cancel = t.cancel,
        onConfirm = { account.signOut(force = true) },
        onDismiss = account::dismissSignOut,
    )
}

/** The language of the texts while the app follows the system. */
@Composable
private fun shownLanguage(): String = LocalTexts.current.code

/** Opens a page of the settings. */
@Composable
private fun PageRow(icon: ImageVector, title: String, value: String, onClick: () -> Unit) {
    val c = Schmubble.colors
    ListRow(
        title,
        subtitle = value,
        onClick = onClick,
        leading = { Icon(icon, color = c.fgMuted) },
        trailing = { Icon(Icons.ChevronRight, color = c.fgSubtle) },
    )
    Divider()
}

/** Tells why a page is locked. */
@Composable
private fun OfflineNotice(load: LoadState, onRetry: () -> Unit) {
    if (load != LoadState.Offline) return
    val t = LocalTexts.current
    val c = Schmubble.colors
    Row(
        Modifier.fillMaxWidth().clip(Radii.Md).background(c.surface2).padding(horizontal = 12.dp, vertical = 10.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        Icon(Icons.WifiOff, color = c.fgMuted)
        Text(t.settingsOffline, Modifier.weight(1f), style = Schmubble.type.small, color = c.fgMuted)
        IconButton(Icons.RefreshCw, onRetry, Modifier.semantics { contentDescription = t.retry }, tint = c.fgMuted)
    }
}

/** Language and theme. They belong to the device and work without a connection. */
@Composable
fun AppearanceScreen(graph: AppGraph, viewModel: SettingsViewModel, onBack: () -> Unit) {
    val t = LocalTexts.current
    val language by viewModel.language.collectAsStateWithLifecycle()
    val theme by graph.account.theme.collectAsStateWithLifecycle()
    Page(t.appearance, onBack = onBack, tabbed = false) {
        Text(t.uiLanguage, style = Schmubble.type.label)
        Segmented(
            listOf<Pair<String?, String>>(null to t.systemLanguage, "de" to t.languageName("de"), "en" to t.languageName("en")),
            language,
            viewModel::setLanguage,
        )
        Spacer(Modifier.height(4.dp))
        Text(t.theme, style = Schmubble.type.label)
        Segmented(
            listOf<Pair<String?, String>>(null to t.themeName(null), "light" to t.themeName("light"), "dark" to t.themeName("dark")),
            theme,
            graph.account::setTheme,
        )
    }
}

/** What the player is notified about while the app is closed. */
@Composable
fun NotificationsScreen(viewModel: PushViewModel, onBack: () -> Unit) {
    val t = LocalTexts.current
    val state by viewModel.state.collectAsStateWithLifecycle()
    Toasts(state.message)
    Page(t.notifications, onBack = onBack, tabbed = false) {
        if (state.load == LoadState.Unsupported) {
            Text(t.pushUnsupported, color = Schmubble.colors.fgMuted)
            return@Page
        }
        OfflineNotice(state.load, viewModel::refresh)
        Column {
            SwitchRow(t.pushDevice, state.enabled, viewModel::setEnabled, state.editable)
            Divider()
            val settings = state.settings
            AnimatedVisibility(
                state.enabled && settings != null,
                enter = expandVertically(Motion.tween()) + fadeIn(),
                exit = shrinkVertically(Motion.tween()) + fadeOut(),
            ) {
                if (settings != null) Column(Modifier.padding(top = 8.dp)) {
                    SwitchRow(t.pushTurns, settings.turns, viewModel::setTurns, state.editable)
                    settings.invites?.let { SwitchRow(t.pushInvites, it, viewModel::setInvites, state.editable) }
                    SwitchRow(t.pushDaily, settings.daily, viewModel::setDaily, state.editable)
                    if (settings.daily) ListRow(
                        title = t.pushDailyTime,
                        titleColor = lockedColor(state.editable),
                        trailing = {
                            Row(verticalAlignment = Alignment.CenterVertically) {
                                IconButton(Icons.ChevronLeft, { viewModel.moveDailyTime(-1) }, size = 40.dp, enabled = state.editable)
                                Text(settings.dailyTime, style = Schmubble.type.bodyStrong, color = lockedColor(state.editable))
                                IconButton(Icons.ChevronRight, { viewModel.moveDailyTime(1) }, size = 40.dp, enabled = state.editable)
                            }
                        },
                    )
                }
            }
            if (settings == null && state.load == LoadState.Offline) NotLoaded()
        }
    }
}

@Composable
private fun NotLoaded() =
    Text(LocalTexts.current.settingsNotLoaded, Modifier.padding(top = 8.dp), style = Schmubble.type.small, color = Schmubble.colors.fgMuted)

@Composable
private fun SwitchRow(title: String, on: Boolean, onChange: (Boolean) -> Unit, enabled: Boolean) {
    ListRow(title, titleColor = lockedColor(enabled), trailing = { Switch(on, onChange, label = title, enabled = enabled) })
}

@Composable
private fun lockedColor(enabled: Boolean) = if (enabled) Color.Unspecified else Schmubble.colors.fgSubtle

/** The state of the sync, and what helps when something is wrong with the app. */
@Composable
fun AppAndSyncScreen(graph: AppGraph, viewModel: AccountViewModel, onDiagnostics: () -> Unit, onBack: () -> Unit) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    val state by viewModel.state.collectAsStateWithLifecycle()
    val account by viewModel.account.collectAsStateWithLifecycle()
    val sync by viewModel.sync.collectAsStateWithLifecycle()
    val user = (account as? AccountState.LoggedIn)?.user
    Toasts(state.error)
    Page(t.appAndSync, onBack = onBack, tabbed = false) {
        if (user != null) {
            Text(t.syncIntro, color = c.fgMuted)
            Text(t.signedInAs(user.username, graph.account.serverUrl.removePrefix("https://")), style = Schmubble.type.small, color = c.fgMuted)
        }
        if (sync.rejected.isNotEmpty()) {
            Text(t.rejected(sync.rejected.values.sum(), sync.rejected.keys.joinToString()), style = Schmubble.type.small, color = c.danger)
        }
        Column {
            Divider()
            ListRow(
                t.syncNow,
                subtitle = syncSummary(t, sync, loggedIn = user != null),
                onClick = { if (!state.busy && !sync.running) viewModel.syncNow() },
                leading = { if (sync.running) Spinner(size = 20.dp) else Icon(Icons.RefreshCw, color = c.primaryInk) },
            )
            Divider()
            ListRow(
                t.diagnostics,
                onClick = onDiagnostics,
                leading = { Icon(Icons.Info, color = c.fgMuted) },
                trailing = { Icon(Icons.ChevronRight, color = c.fgSubtle) },
            )
            Divider()
        }
    }
}

/** Everything that belongs to the account on the server. */
@Composable
fun AccountSettingsScreen(viewModel: SettingsViewModel, onBack: () -> Unit) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    val state by viewModel.state.collectAsStateWithLifecycle()
    val account by viewModel.account.collectAsStateWithLifecycle()
    val browser = LocalUriHandler.current
    val user = (account as? AccountState.LoggedIn)?.user
    // The account was deleted, or its session ended.
    LaunchedEffect(user == null) { if (user == null) onBack() }
    // A sheet shows its own problems.
    Toasts(state.message.takeIf { state.edit == null }, state.notice)

    Page(t.account, onBack = onBack, tabbed = false) {
        OfflineNotice(state.load, viewModel::refresh)
        Column {
            Divider()
            ListRow(
                t.displayName,
                subtitle = user?.displayName,
                onClick = { viewModel.edit(AccountEdit.Name(user?.displayName.orEmpty())) },
                trailing = { Icon(Icons.ChevronRight, color = c.fgSubtle) },
                enabled = state.editable,
            )
            Divider()
            if (state.passwordLogin) {
                ListRow(
                    if (state.hasPassword) t.changePassword else t.setPassword,
                    onClick = { viewModel.edit(AccountEdit.Password()) },
                    trailing = { Icon(Icons.ChevronRight, color = c.fgSubtle) },
                    enabled = state.editable,
                )
                Divider()
            }
        }

        if (state.ssoName.isNotEmpty()) {
            SectionTitle(state.ssoName)
            Text(if (state.ssoLinked) t.ssoLinked else t.ssoNotLinked, color = c.fgMuted)
            if (!state.ssoLinked) {
                Button(t.linkSso, { viewModel.linkSSO(browser::openUri) }, variant = ButtonVariant.Secondary, enabled = state.editable)
            } else if (state.passwordLogin) {
                // Without passwords the provider is the only way into the account.
                Button(t.unlinkSso, viewModel::unlinkSSO, variant = ButtonVariant.Secondary, enabled = state.editable)
            }
        }

        SectionTitle(t.sessions)
        val sessions = state.sessions
        if (sessions == null) {
            if (state.load == LoadState.Offline) NotLoaded() else if (state.load == LoadState.Loading) Spinner()
        } else Column {
            for (session in sessions.sortedByDescending { it.current }) SessionRow(session, state.editable) { viewModel.revoke(session) }
        }

        Spacer(Modifier.height(8.dp))
        Button(t.deleteAccount, { viewModel.edit(AccountEdit.Delete()) }, variant = ButtonVariant.Danger, enabled = state.editable)
    }

    EditSheet(state, viewModel)
}

@Composable
private fun SessionRow(session: SessionDto, enabled: Boolean, onRevoke: () -> Unit) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    val seen = minutesSince(session.lastSeenAt)?.let { t.lastSeen(t.ago(it)) }.orEmpty()
    val device = deviceName(session.userAgent)
    ListRow(
        title = if (session.current) t.thisDevice else device?.name ?: session.ip,
        subtitle = listOf(session.ip, seen).filter { it.isNotEmpty() }.joinToString(" · "),
        leading = {
            val icon = if (session.current || device?.mobile != false) Icons.Smartphone else Icons.Monitor
            Icon(icon, color = if (session.current) c.primaryInk else c.fgMuted)
        },
        trailing = {
            if (!session.current) IconButton(Icons.LogOut, onRevoke, Modifier.semantics { contentDescription = t.revoke }, tint = c.fgMuted, enabled = enabled)
        },
    )
}

/** The sheet to change the name or the password, or to delete the account. */
@Composable
private fun EditSheet(state: SettingsState, viewModel: SettingsViewModel) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    val problem = state.message?.let { it(t) }
    val close = { viewModel.edit(null) }

    @Composable
    fun Buttons(label: String, ready: Boolean, variant: ButtonVariant = ButtonVariant.Primary) {
        Button(t.cancel, close, variant = ButtonVariant.Ghost)
        Button(label, viewModel::submit, variant = variant, enabled = ready && state.editable, loading = state.busy)
    }

    val name = state.edit as? AccountEdit.Name
    Sheet(name != null, close, title = t.displayName, footer = { Buttons(t.save, !name?.name.isNullOrBlank()) }) {
        TextField(name?.name.orEmpty(), { viewModel.edit(AccountEdit.Name(it)) }, label = t.displayName, error = problem)
    }

    val password = state.edit as? AccountEdit.Password
    Sheet(
        password != null,
        close,
        title = if (state.hasPassword) t.changePassword else t.setPassword,
        footer = { Buttons(t.save, password != null && password.new.isNotEmpty() && (password.current.isNotEmpty() || !state.hasPassword)) },
    ) {
        val typed = password ?: AccountEdit.Password()
        if (state.hasPassword) {
            TextField(typed.current, { viewModel.edit(typed.copy(current = it)) }, label = t.currentPassword, password = true)
        }
        TextField(typed.new, { viewModel.edit(typed.copy(new = it)) }, label = t.newPassword, hint = t.passwordHint, password = true, error = problem)
    }

    val delete = state.edit as? AccountEdit.Delete
    Sheet(
        delete != null,
        close,
        title = t.deleteAccount,
        footer = { Buttons(t.deleteAccount, !state.hasPassword || !delete?.password.isNullOrEmpty(), ButtonVariant.Danger) },
    ) {
        Text(t.dangerHint, color = c.fgMuted)
        if (state.hasPassword) {
            Text(t.deleteConfirm, color = c.fgMuted)
            TextField(delete?.password.orEmpty(), { viewModel.edit(AccountEdit.Delete(it)) }, label = t.password, password = true, error = problem)
        } else if (problem != null) {
            Text(problem, color = c.danger)
        }
    }
}

/** A device as people call it, read from the user agent of its session: "Firefox on Mac". */
private data class Device(val name: String, val mobile: Boolean)

private fun deviceName(userAgent: String): Device? {
    if (userAgent.isBlank()) return null
    val ua = userAgent.lowercase()
    val system = when {
        "iphone" in ua -> "iPhone"
        "ipad" in ua -> "iPad"
        "android" in ua -> "Android"
        "macintosh" in ua || "mac os" in ua -> "Mac"
        "windows" in ua -> "Windows"
        "linux" in ua -> "Linux"
        else -> null
    }
    val browser = when {
        "edg/" in ua -> "Edge"
        "firefox" in ua -> "Firefox"
        "chrome" in ua || "crios" in ua -> "Chrome"
        "safari" in ua -> "Safari"
        "okhttp" in ua || "ktor" in ua -> "Schmubble"
        else -> null
    }
    val name = listOfNotNull(browser, system).joinToString(" · ").ifEmpty { userAgent.substringBefore(' ').take(32) }
    return Device(name, mobile = system in setOf("iPhone", "iPad", "Android") || browser == "Schmubble")
}
