package sowiemark.us.schmubble.ui.screens

import androidx.compose.animation.animateContentSize
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.platform.LocalUriHandler
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import sowiemark.us.schmubble.AppGraph
import sowiemark.us.schmubble.account.AccountState
import sowiemark.us.schmubble.api.Relations
import sowiemark.us.schmubble.api.ProgressDto
import sowiemark.us.schmubble.api.UnlockKinds
import sowiemark.us.schmubble.api.SkinDto
import sowiemark.us.schmubble.api.UserSummary
import sowiemark.us.schmubble.api.skinUrl
import sowiemark.us.schmubble.ui.Avatar
import sowiemark.us.schmubble.ui.FriendsViewModel
import sowiemark.us.schmubble.ui.ProfileViewModel
import sowiemark.us.schmubble.ui.SettingsViewModel
import sowiemark.us.schmubble.ui.i18n.LocalTexts
import sowiemark.us.schmubble.ui.i18n.Message
import sowiemark.us.schmubble.ui.kit.Button
import sowiemark.us.schmubble.ui.kit.ButtonSize
import sowiemark.us.schmubble.ui.kit.ButtonVariant
import sowiemark.us.schmubble.ui.kit.Card
import sowiemark.us.schmubble.ui.kit.Divider
import sowiemark.us.schmubble.ui.kit.ConfirmSheet
import sowiemark.us.schmubble.ui.kit.EmptyState
import sowiemark.us.schmubble.ui.kit.IconButton
import sowiemark.us.schmubble.ui.kit.Icons
import sowiemark.us.schmubble.ui.kit.ListGroup
import sowiemark.us.schmubble.ui.kit.ListRow
import sowiemark.us.schmubble.ui.kit.LocalToaster
import sowiemark.us.schmubble.ui.kit.Motion
import sowiemark.us.schmubble.ui.kit.countUp
import sowiemark.us.schmubble.ui.kit.Radii
import sowiemark.us.schmubble.ui.kit.Schmubble
import sowiemark.us.schmubble.ui.kit.SectionTitle
import sowiemark.us.schmubble.ui.kit.Segmented
import sowiemark.us.schmubble.ui.kit.SelectableCard
import sowiemark.us.schmubble.ui.kit.SelectedBadge
import sowiemark.us.schmubble.ui.kit.Sheet
import sowiemark.us.schmubble.ui.kit.Skeleton
import sowiemark.us.schmubble.ui.kit.Spinner
import sowiemark.us.schmubble.ui.kit.Text
import sowiemark.us.schmubble.ui.kit.TextField
import sowiemark.us.schmubble.ui.kit.TileBack
import sowiemark.us.schmubble.ui.kit.TileFace
import sowiemark.us.schmubble.ui.kit.Tone
import sowiemark.us.schmubble.ui.longDate
import sowiemark.us.schmubble.ui.minutesSince
import sowiemark.us.schmubble.ui.shell.Page
import sowiemark.us.schmubble.ui.shell.appear

/** Shows the messages of a view model as toasts. */
@Composable
fun Toasts(error: Message?, notice: Message? = null) {
    val t = LocalTexts.current
    val toaster = LocalToaster.current
    LaunchedEffect(error) { error?.let { toaster.error(it(t)) } }
    LaunchedEffect(notice) { notice?.let { toaster.show(it(t), Tone.Primary) } }
}

/** A page for logged out players that explains what an account brings. */
@Composable
fun LoginPrompt(title: String, text: String, onLogin: () -> Unit) {
    val t = LocalTexts.current
    Page(title) {
        EmptyState(t.loginPrompt, text = text, icon = Icons.Users, action = { Button(t.login, onLogin, icon = Icons.LogIn) })
    }
}

// Friends.

@Composable
fun FriendsScreen(graph: AppGraph, viewModel: FriendsViewModel, onProfile: (String) -> Unit) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    val state by viewModel.state.collectAsStateWithLifecycle()
    val overview = state.overview
    Toasts(state.message, state.notice)
    Page(t.friends) {
        TextField(
            state.query,
            viewModel::query,
            placeholder = t.search,
            hint = t.searchHint,
            leading = Icons.Search,
            imeAction = androidx.compose.ui.text.input.ImeAction.Search,
        )
        if (state.query.isNotEmpty()) {
            if (state.searched && state.results.isEmpty()) Text(t.noResults, color = c.fgMuted)
            if (state.results.isNotEmpty()) {
                ListGroup(Modifier.animateContentSize(Motion.tween())) {
                    for (result in state.results) {
                        PersonRow(graph, result.summary, onClick = { onProfile(result.username) }) {
                            when (result.relation) {
                                Relations.NONE -> Button(t.add, { viewModel.add(result.summary) }, size = ButtonSize.Sm, icon = Icons.UserPlus)
                                Relations.OUTGOING -> Text(t.requested, style = Schmubble.type.small, color = c.fgMuted)
                                Relations.INCOMING -> Button(t.acceptRequest, { viewModel.accept(result.summary) }, size = ButtonSize.Sm)
                                Relations.FRIENDS -> Text(t.relationFriends, style = Schmubble.type.small, color = c.primaryInk)
                            }
                        }
                    }
                }
            }
        }

        if (overview.incoming.isNotEmpty()) {
            SectionTitle(t.incoming, count = overview.incoming.size)
            ListGroup(highlight = c.primaryInk.copy(alpha = 0.3f)) {
                for (request in overview.incoming) {
                    PersonRow(graph, request.user, onClick = { onProfile(request.user.username) }) {
                        Button(t.acceptRequest, { viewModel.accept(request.user) }, size = ButtonSize.Sm)
                        IconButton(Icons.X, { viewModel.drop(request.user) }, size = 32.dp)
                    }
                }
            }
        }

        SectionTitle(t.friendList, count = overview.friends.size)
        when {
            state.loading && overview.friends.isEmpty() -> repeat(3) { Skeleton(Modifier.fillMaxWidth().height(56.dp)) }
            overview.friends.isEmpty() -> EmptyState(t.noFriends, text = t.noFriendsHint, icon = Icons.Users)
            else -> ListGroup {
                overview.friends.sortedByDescending { it.online }.forEachIndexed { i, friend ->
                    PersonRow(graph, friend.user, Modifier.appear(i), online = friend.online, onClick = { onProfile(friend.user.username) }) {
                        IconButton(Icons.UserMinus, { viewModel.askRemove(friend.user) }, size = 36.dp, tint = c.fgSubtle)
                    }
                }
            }
        }

        if (overview.outgoing.isNotEmpty()) {
            SectionTitle(t.outgoing, count = overview.outgoing.size)
            ListGroup {
                for (request in overview.outgoing) {
                    PersonRow(graph, request.user, onClick = { onProfile(request.user.username) }) {
                        Button(t.withdraw, { viewModel.drop(request.user) }, size = ButtonSize.Sm, variant = ButtonVariant.Ghost)
                    }
                }
            }
        }
    }
    ConfirmSheet(
        open = state.confirmRemove != null,
        title = t.removeFriend,
        text = state.confirmRemove?.let { t.removeConfirm(it.displayName) },
        confirm = t.removeFriend,
        cancel = t.cancel,
        onConfirm = viewModel::remove,
        onDismiss = { viewModel.askRemove(null) },
    )
}

@Composable
private fun PersonRow(
    graph: AppGraph,
    user: UserSummary,
    modifier: Modifier = Modifier,
    online: Boolean = false,
    onClick: () -> Unit,
    actions: @Composable () -> Unit,
) {
    val t = LocalTexts.current
    ListRow(
        title = user.displayName,
        subtitle = "@${user.username}" + if (online) " · ${t.online}" else "",
        modifier = modifier,
        onClick = onClick,
        leading = { Avatar(graph, user.avatar, user.displayName, online = online) },
        trailing = { Row(horizontalArrangement = Arrangement.spacedBy(4.dp), verticalAlignment = Alignment.CenterVertically) { actions() } },
    )
}

// Profile.

@Composable
fun ProfileScreen(graph: AppGraph, viewModel: ProfileViewModel, onSettings: (() -> Unit)?, onBack: (() -> Unit)?) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    val state by viewModel.state.collectAsStateWithLifecycle()
    Toasts(state.message)
    val profile = state.profile
    Page(title = null, onBack = onBack, tabbed = onBack == null) {
        if (profile == null) {
            Skeleton(Modifier.fillMaxWidth().height(140.dp), Radii.Lg)
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) { repeat(2) { Skeleton(Modifier.weight(1f).height(84.dp), Radii.Lg) } }
            return@Page
        }
        val self = profile.relation == Relations.SELF
        Column(Modifier.appear(0).padding(top = 8.dp, bottom = 4.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(16.dp)) {
                Avatar(graph, profile.avatar, profile.displayName, size = 72.dp)
                Column(Modifier.weight(1f)) {
                    // One line: a long name ends with dots instead of breaking inside the word.
                    Text(profile.displayName, style = Schmubble.type.pageTitle.copy(fontSize = 24.sp, lineHeight = 28.sp), maxLines = 1)
                    Text("@${profile.username}", color = c.fgMuted)
                    // The own level with the XP bar, another player's level alone.
                    val progress = state.progress
                    if (progress != null) LevelLine(progress)
                    else if (!self && profile.level > 0) Text(
                        t.levelOf(profile.level),
                        Modifier.padding(top = 2.dp),
                        style = Schmubble.type.small.copy(fontWeight = FontWeight.SemiBold),
                        color = c.primaryInk,
                        maxLines = 1,
                    )
                    if (profile.createdAt.isNotEmpty()) Text(t.member(longDate(t, profile.createdAt)), style = Schmubble.type.small, color = c.fgSubtle)
                }
                if (self && onSettings != null) IconButton(Icons.Settings, onSettings)
            }
            if (!self) {
                Spacer(Modifier.height(14.dp))
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
                    when (profile.relation) {
                        Relations.NONE -> Button(t.add, viewModel::befriend, icon = Icons.UserPlus)
                        Relations.INCOMING -> Button(t.acceptRequest, viewModel::befriend, icon = Icons.Check)
                        Relations.OUTGOING -> Button(t.withdraw, viewModel::befriend, variant = ButtonVariant.Secondary)
                        Relations.FRIENDS -> Button(t.removeFriend, viewModel::befriend, variant = ButtonVariant.Ghost, icon = Icons.UserMinus)
                    }
                    val label = when (profile.relation) {
                        Relations.FRIENDS -> t.relationFriends
                        Relations.INCOMING -> t.relationIncoming
                        Relations.OUTGOING -> t.relationOutgoing
                        else -> null
                    }
                    label?.let { Text(it, style = Schmubble.type.small, color = c.primaryInk) }
                }
            }
        }
        Divider()
        val stats = profile.stats
        Stat(t.statsStreak, stats.streak.current.toString(), Modifier.fillMaxWidth().appear(0), caption = t.streakLongest(stats.streak.longest))
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            Stat(t.statsFinished, stats.gamesFinished.toString(), Modifier.weight(1f).appear(1))
            Stat(t.statsWon, stats.gamesWon.toString(), Modifier.weight(1f).appear(2))
        }
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            Stat(t.statsBestGame, stats.bestGameScore.toString(), Modifier.weight(1f).appear(3))
            Stat(
                t.statsBestMove,
                if (stats.bestMoveWord.isEmpty()) "–" else stats.bestMoveScore.toString(),
                Modifier.weight(1f).appear(4),
                caption = stats.bestMoveWord.ifEmpty { t.noBestMove },
            )
        }
        if (self && state.avatars.size > 1) {
            SectionTitle(t.avatar)
            // An even grid over the whole width like the skins, each avatar centred in its cell.
            Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                for (row in state.avatars.chunked(4)) {
                    Row(Modifier.fillMaxWidth()) {
                        for (avatar in row) {
                            val owned = viewModel.owns(avatar)
                            val unlockLevel = if (owned) null else state.progress?.item(UnlockKinds.AVATAR, avatar)?.level
                            Box(Modifier.weight(1f), contentAlignment = Alignment.TopCenter) {
                                AvatarCell(graph, avatar, unlockLevel, owned, selected = avatar == profile.avatar, onClick = { viewModel.selectAvatar(avatar) })
                            }
                        }
                        repeat(4 - row.size) { Spacer(Modifier.weight(1f)) }
                    }
                }
            }
        }
        if (!self) {
            SectionTitle(t.tilesOf(profile.displayName))
            Row(Modifier.appear(5), horizontalArrangement = Arrangement.spacedBy(12.dp), verticalAlignment = Alignment.CenterVertically) {
                if (profile.skin == "default") TileBack(48.dp)
                else TileBack(48.dp, skinUrl = graph.account.api().skinUrl(profile.skin))
                Text(if (profile.skin == "default") t.skinDefault else profile.skin.replaceFirstChar { it.uppercase() }, color = c.fgMuted)
            }
        }
        if (self && state.skins.isNotEmpty()) {
            SectionTitle(t.skins)
            // An even grid over the whole width, four skins a row.
            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                for (row in state.skins.chunked(4)) {
                    Row(Modifier.fillMaxWidth()) {
                        for (skin in row) {
                            val unlockLevel = if (skin.unlocked) null else state.progress?.item(UnlockKinds.SKIN, skin.name)?.level
                            SkinCell(graph, skin, unlockLevel, selected = skin.name == profile.skin, busy = state.busy, onClick = { viewModel.selectSkin(skin) }, modifier = Modifier.weight(1f))
                        }
                        repeat(4 - row.size) { Spacer(Modifier.weight(1f)) }
                    }
                }
            }
        }
    }
}

/** The level of the player with a bar towards the next one. */
@Composable
private fun LevelLine(progress: ProgressDto) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    // New XP counts up and fills the bar, instead of jumping.
    val xp = countUp(progress.xp)
    val share by animateFloatAsState(progress.share, Motion.tween(Motion.Slow), label = "levelShare")
    Column(Modifier.padding(top = 2.dp), verticalArrangement = Arrangement.spacedBy(3.dp)) {
        Text(
            "${t.levelOf(progress.level)} · ${t.xp(xp)}",
            style = Schmubble.type.small.copy(fontWeight = FontWeight.SemiBold),
            color = c.primaryInk,
            maxLines = 1,
        )
        Box(Modifier.fillMaxWidth().height(4.dp).clip(CircleShape).background(c.surface2)) {
            Box(Modifier.fillMaxWidth(share).height(4.dp).clip(CircleShape).background(c.primaryInk))
        }
    }
}

@Composable
private fun Stat(label: String, value: String, modifier: Modifier = Modifier, caption: String? = null) {
    val c = Schmubble.colors
    Column(modifier.padding(vertical = 6.dp), horizontalAlignment = Alignment.CenterHorizontally) {
        Text(value, style = Schmubble.type.pageTitle.copy(fontSize = 30.sp, lineHeight = 34.sp))
        if (caption != null) Text(caption.uppercase(), style = Schmubble.type.small.copy(fontWeight = FontWeight.SemiBold), color = c.primaryInk, maxLines = 1)
        Text(label, style = Schmubble.type.small, color = c.fgMuted)
    }
}

/** An avatar to pick on the own profile; a locked one tells the level that unlocks it. */
@Composable
private fun AvatarCell(graph: AppGraph, avatar: String, unlockLevel: Int?, owned: Boolean, selected: Boolean, onClick: () -> Unit) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    val scale by animateFloatAsState(if (selected) 1f else 0.9f, Motion.bouncy(), label = "avatar")
    Column(horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(2.dp)) {
        Box(Modifier.graphicsLayer { scaleX = scale; scaleY = scale }) {
            Box(
                Modifier
                    .clip(CircleShape)
                    .background(if (selected) c.primarySoft else c.surface.copy(alpha = 0f))
                    .border(if (selected) 2.5.dp else 1.dp, if (selected) c.primaryInk else c.line, CircleShape)
                    .clickable(onClick = onClick)
                    .padding(4.dp),
                contentAlignment = Alignment.Center,
            ) {
                Box(Modifier.alpha(if (owned) 1f else 0.35f)) { Avatar(graph, avatar, avatar, size = 56.dp) }
                if (!owned) {
                    Box(Modifier.size(24.dp).clip(CircleShape).background(c.surface), contentAlignment = Alignment.Center) {
                        sowiemark.us.schmubble.ui.kit.Icon(Icons.Lock, size = 14.dp, color = c.fgMuted)
                    }
                }
            }
            SelectedBadge(selected, Modifier.align(Alignment.TopEnd))
        }
        if (unlockLevel != null) Text(t.levelOf(unlockLevel), style = Schmubble.type.caption, color = c.fgMuted, maxLines = 1)
    }
}

@Composable
private fun SkinCell(graph: AppGraph, skin: SkinDto, unlockLevel: Int?, selected: Boolean, busy: Boolean, onClick: () -> Unit, modifier: Modifier = Modifier) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    val scale by animateFloatAsState(if (selected) 1.06f else 1f, Motion.bouncy(), label = "skin")
    // A locked skin tells the level that unlocks it.
    SelectableCard(selected, onClick = onClick, modifier = modifier.padding(horizontal = 3.dp), enabled = (skin.unlocked || unlockLevel != null) && !busy) {
        Box(
            Modifier
                .size(56.dp)
                .graphicsLayer { scaleX = scale; scaleY = scale }
                .alpha(if (skin.unlocked) 1f else 0.35f),
            contentAlignment = Alignment.Center,
        ) {
            if (skin.name == "default") TileBack(48.dp)
            else TileBack(48.dp, skinUrl = graph.account.api().skinUrl(skin.name))
            if (!skin.unlocked) {
                Box(Modifier.size(24.dp).clip(CircleShape).background(c.surface), contentAlignment = Alignment.Center) {
                    sowiemark.us.schmubble.ui.kit.Icon(Icons.Lock, size = 14.dp, color = c.fgMuted)
                }
            }
        }
        Text(
            when {
                unlockLevel != null -> t.levelOf(unlockLevel)
                skin.name == "default" -> t.skinDefault
                else -> skin.name.replaceFirstChar { it.uppercase() }
            },
            style = Schmubble.type.caption,
            color = if (selected) c.primaryInk else c.fgMuted,
            maxLines = 1,
        )
    }
}

// Settings.

@Composable
fun SettingsScreen(
    graph: AppGraph,
    viewModel: SettingsViewModel,
    /** The account card; logged in it also offers to delete the account. */
    account: @Composable (onDelete: (() -> Unit)?) -> Unit,
    /** What the player is notified about, only shown logged in. */
    notifications: @Composable () -> Unit,
    onDiagnostics: () -> Unit,
) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    val state by viewModel.state.collectAsStateWithLifecycle()
    val language by viewModel.language.collectAsStateWithLifecycle()
    val theme by graph.account.theme.collectAsStateWithLifecycle()
    val accountState by viewModel.account.collectAsStateWithLifecycle()
    val loggedIn = accountState is AccountState.LoggedIn
    val browser = LocalUriHandler.current
    Toasts(state.message.takeIf { state.deletePassword == null }, state.notice)

    Page(t.settings) {
        // Logged out, the login comes first: there is no profile yet.
        if (!loggedIn) account(null)

        if (loggedIn) SettingsCard(t.profile) {
            TextField(state.displayName, { v -> viewModel.edit { it.copy(displayName = v) } }, label = t.displayName)
            Button(t.save, viewModel::saveProfile, enabled = state.displayName.isNotBlank(), loading = state.busy)
        }

        SettingsCard(t.appearance) {
            Text(t.uiLanguage, style = Schmubble.type.label)
            Segmented(
                listOf<Pair<String?, String>>(null to t.systemLanguage, "de" to t.languageName("de"), "en" to t.languageName("en")),
                language,
                viewModel::setLanguage,
            )
            Spacer(Modifier.height(4.dp))
            Text(t.theme, style = Schmubble.type.label)
            Segmented(listOf<Pair<String?, String>>(null to t.themeName(null), "light" to t.themeName("light"), "dark" to t.themeName("dark")), theme, graph.account::setTheme)
        }

        if (loggedIn) {
            notifications()

            if (state.passwordLogin) SettingsCard(t.password) {
                if (state.hasPassword) TextField(state.currentPassword, { v -> viewModel.edit { it.copy(currentPassword = v) } }, label = t.currentPassword, password = true)
                TextField(state.newPassword, { v -> viewModel.edit { it.copy(newPassword = v) } }, label = t.newPassword, hint = t.passwordHint, password = true)
                Button(
                    if (state.hasPassword) t.changePassword else t.setPassword,
                    viewModel::changePassword,
                    variant = ButtonVariant.Secondary,
                    enabled = (state.currentPassword.isNotEmpty() || !state.hasPassword) && state.newPassword.isNotEmpty() && !state.busy,
                )
            }

            if (state.ssoName.isNotEmpty()) SettingsCard(state.ssoName) {
                Text(if (state.ssoLinked) t.ssoLinked else t.ssoNotLinked, color = c.fgMuted)
                if (!state.ssoLinked) {
                    Button(t.linkSso, { viewModel.linkSSO(browser::openUri) }, variant = ButtonVariant.Secondary, enabled = !state.busy)
                } else if (state.passwordLogin) {
                    // Without passwords the provider is the only way into the account.
                    Button(t.unlinkSso, viewModel::unlinkSSO, variant = ButtonVariant.Secondary, enabled = !state.busy)
                }
            }

            SettingsCard(t.sessions) {
                for (session in state.sessions.sortedByDescending { it.current }) {
                    val seen = minutesSince(session.lastSeenAt)?.let { t.lastSeen(t.ago(it)) }.orEmpty()
                    val device = deviceName(session.userAgent)
                    ListRow(
                        title = if (session.current) t.thisDevice else device?.name ?: session.ip,
                        subtitle = listOf(session.ip, seen).filter { it.isNotEmpty() }.joinToString(" · "),
                        leading = {
                            val icon = if (session.current || device?.mobile != false) Icons.Smartphone else Icons.Monitor
                            sowiemark.us.schmubble.ui.kit.Icon(icon, color = if (session.current) c.primaryInk else c.fgMuted)
                        },
                        trailing = {
                            if (!session.current) IconButton(Icons.LogOut, { viewModel.revoke(session) }, size = 40.dp, tint = c.fgMuted)
                        },
                    )
                }
            }

            account { viewModel.askDelete(true) }
        }

        Button(t.diagnostics, onDiagnostics, variant = ButtonVariant.Ghost, size = ButtonSize.Sm, icon = Icons.Info)
    }

    Sheet(
        open = state.deletePassword != null,
        onDismiss = { viewModel.askDelete(false) },
        title = t.deleteAccount,
        footer = {
            Button(t.cancel, { viewModel.askDelete(false) }, variant = ButtonVariant.Ghost)
            Button(t.deleteAccount, viewModel::delete, variant = ButtonVariant.Danger, enabled = !state.hasPassword || !state.deletePassword.isNullOrEmpty(), loading = state.busy)
        },
    ) {
        Text(t.dangerHint, color = c.fgMuted)
        if (state.hasPassword) {
            Text(t.deleteConfirm, color = c.fgMuted)
            TextField(
                state.deletePassword.orEmpty(),
                { v -> viewModel.edit { it.copy(deletePassword = v) } },
                label = t.password,
                password = true,
                error = state.message?.let { it(t) },
            )
        } else {
            state.message?.let { Text(it(t), color = c.danger) }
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

@Composable
internal fun SettingsCard(title: String, content: @Composable () -> Unit) {
    Divider()
    Card {
        Text(title, style = Schmubble.type.title.copy(fontSize = 20.sp))
        Spacer(Modifier.height(12.dp))
        Column(verticalArrangement = Arrangement.spacedBy(12.dp)) { content() }
    }
}

