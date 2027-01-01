package sowiemark.us.schmubble.ui.screens

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.ui.draw.clip
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.runtime.Composable
import sowiemark.us.schmubble.ui.kit.ListRow
import sowiemark.us.schmubble.ui.kit.Sheet
import androidx.compose.runtime.setValue
import androidx.compose.runtime.remember
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.zIndex
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import sowiemark.us.schmubble.AppGraph
import sowiemark.us.schmubble.account.AccountState
import sowiemark.us.schmubble.api.GameStates
import sowiemark.us.schmubble.api.GameSummaryDto
import sowiemark.us.schmubble.api.PlayerDto
import sowiemark.us.schmubble.core.GameModes
import sowiemark.us.schmubble.game.OfflineGame
import sowiemark.us.schmubble.sync.SyncProblem
import sowiemark.us.schmubble.ui.Avatar
import sowiemark.us.schmubble.ui.BotAvatar
import sowiemark.us.schmubble.ui.DailyViewModel
import sowiemark.us.schmubble.ui.GamesViewModel
import sowiemark.us.schmubble.ui.HUMAN
import sowiemark.us.schmubble.ui.LanguageFlag
import sowiemark.us.schmubble.ui.OnlineGamesViewModel
import sowiemark.us.schmubble.ui.i18n.LocalTexts
import sowiemark.us.schmubble.ui.i18n.Texts
import sowiemark.us.schmubble.ui.kit.Button
import sowiemark.us.schmubble.ui.kit.ButtonSize
import sowiemark.us.schmubble.ui.kit.ButtonVariant
import sowiemark.us.schmubble.ui.kit.Divider
import sowiemark.us.schmubble.ui.kit.EmptyState
import sowiemark.us.schmubble.ui.kit.Icon
import sowiemark.us.schmubble.ui.kit.Icons
import sowiemark.us.schmubble.ui.kit.Logo
import sowiemark.us.schmubble.ui.kit.Schmubble
import sowiemark.us.schmubble.ui.kit.SectionTitle
import sowiemark.us.schmubble.ui.kit.Skeleton
import sowiemark.us.schmubble.ui.kit.Spinner
import sowiemark.us.schmubble.ui.kit.Text
import sowiemark.us.schmubble.ui.playerName
import sowiemark.us.schmubble.ui.shell.Page
import sowiemark.us.schmubble.ui.shell.appear
import sowiemark.us.schmubble.ui.forfeitWarning
import sowiemark.us.schmubble.ui.status
import sowiemark.us.schmubble.ui.syncSummary

/** The first tab: the online games, the games against bots and new games. */
@Composable
fun PlayScreen(
    graph: AppGraph,
    online: OnlineGamesViewModel,
    offline: GamesViewModel,
    daily: DailyViewModel,
    onDaily: () -> Unit,
    onNewOnline: () -> Unit,
    onNewOffline: () -> Unit,
    onOnlineGame: (Long) -> Unit,
    onOfflineGame: (Long) -> Unit,
    onLogin: () -> Unit,
    onProfile: () -> Unit,
    onArchive: () -> Unit,
) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    val account by graph.account.state.collectAsStateWithLifecycle()
    val sync by graph.sync.status.collectAsStateWithLifecycle()
    val onlineState by online.state.collectAsStateWithLifecycle()
    val offlineState by offline.state.collectAsStateWithLifecycle()
    val dailyState by daily.state.collectAsStateWithLifecycle()
    val user = (account as? AccountState.LoggedIn)?.user

    Page(
        title = null,
        header = {
            Logo(Modifier.weight(1f), tile = 24.dp)
            if (sync.running) Spinner(size = 18.dp)
            else if (sync.problem == SyncProblem.Offline) Icon(Icons.WifiOff, size = 18.dp, color = c.fgSubtle)
            Spacer(Modifier.width(8.dp))
            if (user != null) {
                Avatar(graph, user.avatar, user.displayName, size = 38.dp, modifier = Modifier.clip(CircleShape).clickable(onClick = onProfile))
            }
        },
    ) {
        var choose by remember { mutableStateOf(false) }
        // Online and offline games in one list, sorted by whose turn it is.
        // Finished games are not listed, only the ones that go on.
        val running = offlineState.games.filter { !it.finished }
        val offlineMine = running.filter { it.state.view.currentPlayer?.id == HUMAN }
        val offlineBots = running.filter { it.state.view.currentPlayer?.id != HUMAN }
        val active = if (user != null) onlineState.active else emptyList()
        val invited = active.filter { it.invited }
        val myTurn = active.filter { it.myTurn }
        val theirTurn = active.filter { it.state == GameStates.IN_PROGRESS && !it.myTurn }
        val waiting = active.filter { it.state == GameStates.WAITING && !it.invited }
        var index = 0
        val onlineRow: @Composable (GameSummaryDto) -> Unit = { game -> OnlineGameCard(graph, game, onOnlineGame, Modifier.appear(index++)) }
        val offlineRow: @Composable (OfflineGame) -> Unit = { game -> OfflineGameCard(graph, t, game, offlineState.bots, onOfflineGame, Modifier.appear(index++)) }

        // The daily challenge is online only.
        dailyState.overview?.takeIf { user != null }?.let { overview ->
            DailyTeaser(overview.streak, overview.challenges, onDaily, Modifier.appear(index++))
        }
        Row(verticalAlignment = Alignment.CenterVertically) {
            Text(t.onlineGames, style = Schmubble.type.title, modifier = Modifier.weight(1f))
            Button(t.newOnlineGame, { choose = true }, icon = Icons.Plus, size = ButtonSize.Sm)
        }
        if (user == null) {
            Column(Modifier.appear(0)) {
                Text(if ((account as? AccountState.LoggedOut)?.expired == true) t.sessionEnded else t.playOnline, style = Schmubble.type.heading)
                Spacer(Modifier.height(2.dp))
                Text(t.loginToPlayOnline, color = c.fgMuted, style = Schmubble.type.small)
                Spacer(Modifier.height(10.dp))
                Button(t.login, onLogin, icon = Icons.LogIn, size = ButtonSize.Sm, variant = ButtonVariant.Secondary)
            }
        }
        if (user != null) onlineState.error?.let { Text(it(t), color = c.danger, style = Schmubble.type.small) }
        val loading = user != null && onlineState.loading && onlineState.active.isEmpty()
        when {
            loading && running.isEmpty() -> repeat(2) { Skeleton(Modifier.fillMaxWidth().height(76.dp)) }
            !loading && active.isEmpty() && running.isEmpty() ->
                EmptyState(t.noOnlineGames, icon = Icons.Gamepad2, action = { Button(t.newOnlineGame, { choose = true }, icon = Icons.Plus) })
        }
        if (invited.isNotEmpty()) {
            SectionTitle(t.invitations)
            Rows(invited.map { game -> @Composable { OnlineGameCard(graph, game, onOnlineGame, Modifier.appear(index++), online::accept, online::decline) } })
        }
        if (myTurn.size + offlineMine.size > 0) {
            SectionTitle(t.yourTurn)
            Rows(myTurn.map { game -> @Composable { onlineRow(game) } } + offlineMine.map { game -> @Composable { offlineRow(game) } })
        }
        if (theirTurn.size + offlineBots.size > 0) {
            SectionTitle(t.theirTurn)
            Rows(theirTurn.map { game -> @Composable { onlineRow(game) } } + offlineBots.map { game -> @Composable { offlineRow(game) } })
        }
        if (waiting.isNotEmpty()) {
            SectionTitle(t.waitingAnswers)
            Rows(waiting.map { game -> @Composable { onlineRow(game) } })
        }
        // Ended games leave this list and are kept in the archive.
        ListRow(
            t.archive,
            onClick = onArchive,
            leading = { Icon(Icons.History, color = c.fgMuted) },
            trailing = { Icon(Icons.ChevronRight, color = c.fgSubtle) },
            modifier = Modifier.appear(index++),
        )
        if (user != null) {
            Text(syncSummary(t, sync, loggedIn = true), style = Schmubble.type.caption, color = c.fgSubtle, modifier = Modifier.padding(top = 8.dp))
        }

        NewGameSheet(
            open = choose,
            loggedIn = user != null,
            onDismiss = { choose = false },
            onOnline = { choose = false; if (user != null) onNewOnline() else onLogin() },
            onOffline = { choose = false; onNewOffline() },
        )
    }
}

/** The choice of a new game: online against friends or offline against bots. */
@Composable
private fun NewGameSheet(open: Boolean, loggedIn: Boolean, onDismiss: () -> Unit, onOnline: () -> Unit, onOffline: () -> Unit) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    Sheet(open = open, onDismiss = onDismiss, title = t.newOnlineGame) {
        ListRow(
            t.newGameOnline,
            subtitle = if (loggedIn) null else t.loginToPlayOnline,
            onClick = onOnline,
            leading = { Icon(Icons.Users, color = c.primaryInk) },
            trailing = { Icon(Icons.ChevronRight, color = c.fgSubtle) },
        )
        Divider()
        ListRow(
            t.newGameOffline,
            onClick = onOffline,
            leading = { Icon(Icons.Bot, color = c.primaryInk) },
            trailing = { Icon(Icons.ChevronRight, color = c.fgSubtle) },
        )
    }
}

/** Rows of a list, without boxes around or lines between them. */
@Composable
internal fun Rows(rows: List<@Composable () -> Unit>) {
    Column {
        rows.forEach { row -> row() }
    }
}

/** A row of a game: the whole row opens it. */
@Composable
private fun GameRow(onClick: () -> Unit, modifier: Modifier = Modifier, content: @Composable androidx.compose.foundation.layout.ColumnScope.() -> Unit) {
    Column(modifier.fillMaxWidth().clickable(onClick = onClick).padding(vertical = 14.dp), content = content)
}

/** Avatars that overlap a little, like on the website. */
@Composable
private fun AvatarStack(count: Int, size: Dp = 40.dp, avatar: @Composable (Int, Modifier) -> Unit) {
    Row(horizontalArrangement = Arrangement.spacedBy(-size * 0.3f)) {
        for (i in 0 until count.coerceAtMost(3)) avatar(i, Modifier.zIndex((10 - i).toFloat()))
    }
}

@Composable
private fun PlayerAvatar(graph: AppGraph, player: PlayerDto, language: String, modifier: Modifier = Modifier) {
    val user = player.user
    if (user != null) Avatar(graph, user.avatar, user.displayName, modifier = modifier)
    else BotAvatar(graph, player.botId.orEmpty(), player.name, player.bot, modifier = modifier, language = language)
}

/** The language of a game, with its mode when it is not classic. */
@Composable
private fun GameKind(graph: AppGraph, language: String, mode: String) {
    val t = LocalTexts.current
    Row(Modifier.offset(y = 4.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
        if (mode != GameModes.CLASSIC) Text(t.modeName(mode), style = Schmubble.type.caption, color = Schmubble.colors.fgMuted, maxLines = 1)
        LanguageFlag(graph, language)
    }
}

@Composable
internal fun OnlineGameCard(
    graph: AppGraph,
    game: GameSummaryDto,
    onGame: (Long) -> Unit,
    modifier: Modifier = Modifier,
    onAccept: ((Long) -> Unit)? = null,
    onDecline: ((Long) -> Unit)? = null,
) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    val others = game.players.filter { it.id != game.myPlayerId }
    val me = game.me
    val leading = me != null && game.players.all { it.score <= me.score } && me.score > 0
    // The player on turn is close to having the game given up for them by the server.
    val warning = game.state == GameStates.IN_PROGRESS && forfeitWarning(game.forfeitAt) != null
    GameRow({ onGame(game.id) }, modifier) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            AvatarStack(others.size) { i, m -> PlayerAvatar(graph, others[i], game.language, m) }
            Column(Modifier.weight(1f)) {
                Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                    Text(others.joinToString { it.name }, style = Schmubble.type.bodyStrong, maxLines = 1, modifier = Modifier.weight(1f, fill = false))
                    if (warning) Icon(Icons.Hourglass, size = 15.dp, color = c.danger)
                }
                Text(
                    status(t, game),
                    style = Schmubble.type.small,
                    color = when {
                        warning -> c.danger
                        game.myTurn || game.invited -> c.primaryInk
                        else -> c.fgMuted
                    },
                    maxLines = 1,
                )
            }
            Column(horizontalAlignment = Alignment.End) {
                if (game.state != GameStates.WAITING && me != null) {
                    Row(verticalAlignment = Alignment.Bottom) {
                        Text(me.score.toString(), style = Schmubble.type.score, color = if (leading) c.primaryInk else c.fg)
                        Text(" : " + (others.maxOfOrNull { it.score } ?: 0), style = Schmubble.type.score.copy(fontWeight = FontWeight.Medium), color = c.fgSubtle)
                    }
                }
                GameKind(graph, game.language, game.mode)
            }
        }
        if (onAccept != null && onDecline != null) {
            Spacer(Modifier.height(12.dp))
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                Button(t.accept, { onAccept(game.id) }, size = ButtonSize.Sm, icon = Icons.Check)
                Button(t.decline, { onDecline(game.id) }, size = ButtonSize.Sm, variant = ButtonVariant.Ghost)
            }
        }
    }
}

@Composable
internal fun OfflineGameCard(
    graph: AppGraph,
    t: Texts,
    game: OfflineGame,
    bots: Map<String, sowiemark.us.schmubble.game.Bot>,
    onGame: (Long) -> Unit,
    modifier: Modifier = Modifier,
) {
    val c = Schmubble.colors
    val view = game.state.view
    val me = view.players.firstOrNull { it.id == HUMAN }
    val opponents = view.players.filter { it.id != HUMAN }
    val myTurn = view.inProgress && view.currentPlayer?.id == HUMAN
    val status = when {
        !view.inProgress -> if (me?.won == true) t.won else t.finished
        myTurn -> t.yourTurn
        else -> t.botsThinking
    }
    GameRow({ onGame(game.id) }, modifier) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            AvatarStack(opponents.size) { i, m ->
                val botId = game.botIds.getOrNull((opponents[i].id - 2).toInt()).orEmpty()
                val bot = bots[botId]?.forLanguage(game.language)
                BotAvatar(graph, botId, bot?.name ?: "?", bot?.level, modifier = m, language = game.language)
            }
            Column(Modifier.weight(1f)) {
                // Games against bots run on this device; the offline icon marks them in the list of all games.
                Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                    Text(opponents.joinToString { playerName(t, game, it, bots) }, style = Schmubble.type.bodyStrong, maxLines = 1, modifier = Modifier.weight(1f, fill = false))
                    Icon(Icons.WifiOff, size = 15.dp, color = c.fgSubtle)
                }
                Text(
                    status,
                    style = Schmubble.type.small,
                    color = if (myTurn) c.primaryInk else c.fgMuted,
                    maxLines = 1,
                )
            }
            Column(horizontalAlignment = Alignment.End) {
                if (me != null) {
                    Row(verticalAlignment = Alignment.Bottom) {
                        Text(me.score.toString(), style = Schmubble.type.score)
                        Text(" : " + (opponents.maxOfOrNull { it.score } ?: 0), style = Schmubble.type.score.copy(fontWeight = FontWeight.Medium), color = c.fgSubtle)
                    }
                }
                GameKind(graph, game.language, GameModes.of(game.preset))
            }
        }
    }
}

