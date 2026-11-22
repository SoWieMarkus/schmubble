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
import sowiemark.us.schmubble.game.OfflineGame
import sowiemark.us.schmubble.sync.SyncProblem
import sowiemark.us.schmubble.ui.Avatar
import sowiemark.us.schmubble.ui.BotAvatar
import sowiemark.us.schmubble.ui.GamesViewModel
import sowiemark.us.schmubble.ui.HUMAN
import sowiemark.us.schmubble.ui.OnlineGamesViewModel
import sowiemark.us.schmubble.ui.i18n.LocalTexts
import sowiemark.us.schmubble.ui.i18n.Texts
import sowiemark.us.schmubble.ui.kit.Badge
import sowiemark.us.schmubble.ui.kit.Button
import sowiemark.us.schmubble.ui.kit.ButtonSize
import sowiemark.us.schmubble.ui.kit.ButtonVariant
import sowiemark.us.schmubble.ui.kit.Card
import sowiemark.us.schmubble.ui.kit.EmptyState
import sowiemark.us.schmubble.ui.kit.Icon
import sowiemark.us.schmubble.ui.kit.IconButton
import sowiemark.us.schmubble.ui.kit.Icons
import sowiemark.us.schmubble.ui.kit.Logo
import sowiemark.us.schmubble.ui.kit.Schmubble
import sowiemark.us.schmubble.ui.kit.SectionTitle
import sowiemark.us.schmubble.ui.kit.Skeleton
import sowiemark.us.schmubble.ui.kit.Spinner
import sowiemark.us.schmubble.ui.kit.Text
import sowiemark.us.schmubble.ui.kit.Tone
import sowiemark.us.schmubble.ui.playerName
import sowiemark.us.schmubble.ui.shell.Page
import sowiemark.us.schmubble.ui.shell.appear
import sowiemark.us.schmubble.ui.status
import sowiemark.us.schmubble.ui.syncSummary

/** The first tab: the online games, the games against bots and new games. */
@Composable
fun PlayScreen(
    graph: AppGraph,
    online: OnlineGamesViewModel,
    offline: GamesViewModel,
    onNewOnline: () -> Unit,
    onNewOffline: () -> Unit,
    onOnlineGame: (Long) -> Unit,
    onOfflineGame: (Long) -> Unit,
    onLogin: () -> Unit,
    onProfile: () -> Unit,
) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    val account by graph.account.state.collectAsStateWithLifecycle()
    val sync by graph.sync.status.collectAsStateWithLifecycle()
    val onlineState by online.state.collectAsStateWithLifecycle()
    val offlineState by offline.state.collectAsStateWithLifecycle()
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
        if (user == null) {
            Card(Modifier.appear(0), highlight = c.primaryInk.copy(alpha = 0.35f)) {
                Text(if ((account as? AccountState.LoggedOut)?.expired == true) t.sessionEnded else t.playOnline, style = Schmubble.type.heading)
                Spacer(Modifier.height(4.dp))
                Text(t.loginToPlayOnline, color = c.fgMuted)
                Spacer(Modifier.height(12.dp))
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    Button(t.login, onLogin, icon = Icons.LogIn)
                }
            }
        } else {
            val invited = onlineState.active.filter { it.invited }
            val myTurn = onlineState.active.filter { it.myTurn }
            val theirTurn = onlineState.active.filter { it.state == GameStates.IN_PROGRESS && !it.myTurn }
            val waiting = onlineState.active.filter { it.state == GameStates.WAITING && !it.invited }
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text(t.onlineGames, style = Schmubble.type.title, modifier = Modifier.weight(1f))
                Button(t.newOnlineGame, onNewOnline, icon = Icons.Plus, size = ButtonSize.Sm)
            }
            onlineState.error?.let { Text(it(t), color = c.danger, style = Schmubble.type.small) }
            when {
                onlineState.loading && onlineState.active.isEmpty() -> repeat(2) { Skeleton(Modifier.fillMaxWidth().height(76.dp)) }
                onlineState.active.isEmpty() && onlineState.finished.isEmpty() ->
                    EmptyState(t.noOnlineGames, icon = Icons.Gamepad2, action = { Button(t.newOnlineGame, onNewOnline, icon = Icons.Plus) })
            }
            var index = 0
            if (invited.isNotEmpty()) {
                SectionTitle(t.invitations, count = invited.size)
                for (game in invited) OnlineGameCard(graph, game, onOnlineGame, Modifier.appear(index++), online::accept, online::decline)
            }
            if (myTurn.isNotEmpty()) {
                SectionTitle(t.yourTurn, count = myTurn.size)
                for (game in myTurn) OnlineGameCard(graph, game, onOnlineGame, Modifier.appear(index++))
            }
            if (theirTurn.isNotEmpty()) {
                SectionTitle(t.theirTurn, count = theirTurn.size)
                for (game in theirTurn) OnlineGameCard(graph, game, onOnlineGame, Modifier.appear(index++))
            }
            if (waiting.isNotEmpty()) {
                SectionTitle(t.waitingAnswers, count = waiting.size)
                for (game in waiting) OnlineGameCard(graph, game, onOnlineGame, Modifier.appear(index++))
            }
            if (onlineState.finished.isNotEmpty()) {
                SectionTitle(t.finished)
                for (game in onlineState.finished.take(5)) OnlineGameCard(graph, game, onOnlineGame, Modifier.appear(index++))
            }
        }

        Spacer(Modifier.height(8.dp))
        Row(verticalAlignment = Alignment.CenterVertically) {
            Text(t.offlineGames, style = Schmubble.type.title, modifier = Modifier.weight(1f))
            Button(t.newOfflineGame, onNewOffline, icon = Icons.Bot, size = ButtonSize.Sm, variant = ButtonVariant.Secondary)
        }
        if (offlineState.games.isEmpty()) {
            EmptyState(t.gamesOffline, text = t.noGamesOffline, icon = Icons.Bot)
        }
        offlineState.games.forEachIndexed { i, game ->
            OfflineGameCard(graph, t, game, offlineState.bots, onOfflineGame, offline::delete, Modifier.appear(i))
        }
        if (user != null) {
            Text(syncSummary(t, sync, loggedIn = true), style = Schmubble.type.caption, color = c.fgSubtle, modifier = Modifier.padding(top = 8.dp))
        }
    }
}

/** Avatars that overlap a little, like on the website. */
@Composable
private fun AvatarStack(count: Int, size: Dp = 40.dp, avatar: @Composable (Int, Modifier) -> Unit) {
    Row(horizontalArrangement = Arrangement.spacedBy(-size * 0.3f)) {
        for (i in 0 until count.coerceAtMost(3)) avatar(i, Modifier.zIndex((10 - i).toFloat()))
    }
}

@Composable
private fun PlayerAvatar(graph: AppGraph, player: PlayerDto, modifier: Modifier = Modifier) {
    val user = player.user
    if (user != null) Avatar(graph, user.avatar, user.displayName, modifier = modifier)
    else BotAvatar(graph, player.botId.orEmpty(), player.name, player.bot, modifier = modifier)
}

@Composable
private fun OnlineGameCard(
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
    Card(
        modifier.fillMaxWidth(),
        onClick = { onGame(game.id) },
        highlight = if (game.myTurn || game.invited) c.primaryInk.copy(alpha = 0.4f) else null,
    ) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            AvatarStack(others.size) { i, m -> PlayerAvatar(graph, others[i], m) }
            Column(Modifier.weight(1f)) {
                Text(others.joinToString { it.name }, style = Schmubble.type.bodyStrong, maxLines = 1)
                Text(
                    status(t, game),
                    style = Schmubble.type.small,
                    color = if (game.myTurn || game.invited) c.primaryInk else c.fgMuted,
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
                Badge(game.language.uppercase(), Modifier.offset(y = 2.dp))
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
private fun OfflineGameCard(
    graph: AppGraph,
    t: Texts,
    game: OfflineGame,
    bots: Map<String, sowiemark.us.schmubble.game.Bot>,
    onGame: (Long) -> Unit,
    onDelete: (Long) -> Unit,
    modifier: Modifier = Modifier,
) {
    val c = Schmubble.colors
    val view = game.state.view
    val me = view.players.firstOrNull { it.id == HUMAN }
    val opponents = view.players.filter { it.id != HUMAN }
    val myTurn = !game.finished && view.currentPlayer?.id == HUMAN
    val status = when {
        game.finished && me?.won == true -> t.won
        game.finished -> t.finished
        myTurn -> t.yourTurn
        else -> t.botsThinking
    }
    Card(modifier.fillMaxWidth(), onClick = { onGame(game.id) }, highlight = if (myTurn) c.primaryInk.copy(alpha = 0.4f) else null) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            AvatarStack(opponents.size) { i, m ->
                val botId = game.botIds.getOrNull((opponents[i].id - 2).toInt()).orEmpty()
                val bot = bots[botId]
                BotAvatar(graph, botId, bot?.name ?: "?", bot?.level, modifier = m)
            }
            Column(Modifier.weight(1f)) {
                Text(opponents.joinToString { playerName(t, game, it, bots) }, style = Schmubble.type.bodyStrong, maxLines = 1)
                Text(
                    "$status · ${t.boardName(game.preset)}",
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
                if (game.finished) {
                    IconButton(Icons.Trash2, { onDelete(game.id) }, size = 32.dp, tint = c.fgSubtle)
                } else {
                    Badge(game.language.uppercase(), Modifier.offset(y = 2.dp), Tone.Neutral)
                }
            }
        }
    }
}

