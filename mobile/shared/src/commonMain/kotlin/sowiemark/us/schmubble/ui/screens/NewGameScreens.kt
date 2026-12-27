package sowiemark.us.schmubble.ui.screens

import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.navigationBars
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.Composable
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.runtime.remember
import androidx.compose.foundation.layout.Box
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.ui.draw.alpha
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import sowiemark.us.schmubble.AppGraph
import sowiemark.us.schmubble.core.Assists
import sowiemark.us.schmubble.core.BoardPreset
import sowiemark.us.schmubble.core.GameModes
import sowiemark.us.schmubble.core.boardOf
import sowiemark.us.schmubble.game.BoardLayout
import sowiemark.us.schmubble.ui.Avatar
import sowiemark.us.schmubble.ui.BotAvatar
import sowiemark.us.schmubble.ui.NewGameViewModel
import sowiemark.us.schmubble.ui.NewOnlineGameViewModel
import sowiemark.us.schmubble.ui.board.MiniBoard
import sowiemark.us.schmubble.ui.i18n.LocalTexts
import sowiemark.us.schmubble.ui.kit.Button
import sowiemark.us.schmubble.ui.kit.ButtonSize
import sowiemark.us.schmubble.ui.kit.Chip
import sowiemark.us.schmubble.ui.kit.Divider
import sowiemark.us.schmubble.ui.kit.Motion
import sowiemark.us.schmubble.ui.kit.PageTitle
import sowiemark.us.schmubble.ui.kit.Radii
import sowiemark.us.schmubble.ui.kit.Schmubble
import sowiemark.us.schmubble.ui.kit.SectionTitle
import sowiemark.us.schmubble.ui.kit.Segmented
import sowiemark.us.schmubble.ui.kit.SelectableCard
import sowiemark.us.schmubble.ui.kit.Text
import sowiemark.us.schmubble.ui.shell.TopBar

@Composable
fun NewOnlineGameScreen(graph: AppGraph, viewModel: NewOnlineGameViewModel, onStarted: (Long) -> Unit, onBack: () -> Unit) {
    val t = LocalTexts.current
    val state by viewModel.state.collectAsStateWithLifecycle()
    NewGameLayout(
        title = t.newOnlineGame,
        onBack = onBack,
        start = { Button(t.start, { viewModel.start(onStarted) }, Modifier.fillMaxWidth(), size = ButtonSize.Lg, enabled = state.opponents > 0 && state.language != null, loading = state.busy) },
        error = state.error?.let { it(t) },
    ) {
        LanguagePicker(state.languages, state.language, viewModel::language)
        ModePicker(state.presets, state.mode, state.preset, viewModel::mode)
        SectionTitle(t.opponents, count = state.opponents)
        if (state.friends.isNotEmpty()) {
            Text(t.friendsInviteHint, style = Schmubble.type.small, color = Schmubble.colors.fgMuted)
            FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                for (friend in state.friends) {
                    Chip(
                        friend.user.displayName,
                        friend.user.id in state.chosenFriends,
                        { viewModel.toggleFriend(friend.user.id) },
                        leading = { Avatar(graph, friend.user.avatar, friend.user.displayName, size = 28.dp, online = friend.online.takeIf { it }) },
                    )
                }
            }
        }
        FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            for (bot in state.bots) {
                Chip(
                    "${bot.name} · ${t.botLevel(bot.level)}",
                    bot.id in state.chosenBots,
                    { viewModel.toggleBot(bot.id) },
                    leading = { BotAvatar(graph, bot.id, bot.name, bot.level, size = 28.dp, language = state.language) },
                )
            }
        }
        AssistPicker(state.assists, viewModel::toggleMoveRating, viewModel::toggleNoMove)
        if (state.mode == GameModes.CLASSIC) BoardPicker(state.presets.filter { it.mode == GameModes.CLASSIC }, state.preset, viewModel::preset)
    }
}

@Composable
fun NewGameScreen(graph: AppGraph, viewModel: NewGameViewModel, onStarted: (Long) -> Unit, onBack: () -> Unit) {
    val t = LocalTexts.current
    val state by viewModel.state.collectAsStateWithLifecycle()
    NewGameLayout(
        title = t.newOfflineGame,
        onBack = onBack,
        start = { Button(t.start, { viewModel.start(onStarted) }, Modifier.fillMaxWidth(), size = ButtonSize.Lg, enabled = state.chosen.isNotEmpty() && state.language != null) },
    ) {
        LanguagePicker(state.languages, state.language, viewModel::language)
        ModePicker(state.presets, state.mode, state.preset, viewModel::mode)
        SectionTitle(t.opponents, count = state.chosen.size)
        FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            for (bot in state.bots) {
                val persona = bot.forLanguage(state.language)
                Chip(
                    "${persona.name} · ${t.botLevel(bot.level)}",
                    bot.id in state.chosen,
                    { viewModel.toggle(bot) },
                    leading = { BotAvatar(graph, bot.id, persona.name, bot.level, size = 28.dp, language = state.language) },
                )
            }
        }
        AssistPicker(state.assists, viewModel::toggleMoveRating, viewModel::toggleNoMove)
        if (state.mode == GameModes.CLASSIC) BoardPicker(state.presets.filter { it.mode == GameModes.CLASSIC }, state.preset, viewModel::preset)
    }
}

/** The assists of the new game, for every player. */
@Composable
private fun AssistPicker(assists: Assists, onMoveRating: () -> Unit, onNoMove: () -> Unit) {
    val t = LocalTexts.current
    SectionTitle(t.assists)
    Text(t.assistsHint, style = Schmubble.type.small, color = Schmubble.colors.fgMuted)
    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Chip(t.assistMoveRating, assists.moveRating, onMoveRating)
        Chip(t.assistNoMove, assists.noMove, onNoMove)
    }
}

@Composable
private fun NewGameLayout(
    title: String,
    onBack: () -> Unit,
    start: @Composable () -> Unit,
    error: String? = null,
    content: @Composable ColumnScope.() -> Unit,
) {
    Column(Modifier.fillMaxSize()) {
        TopBar(null, onBack)
        Column(
            Modifier.weight(1f).fillMaxWidth().verticalScroll(rememberScrollState()).padding(horizontal = 16.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
        ) {
            Column(Modifier.widthIn(max = 720.dp).fillMaxWidth(), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                PageTitle(title)
                content()
                Spacer(Modifier.height(16.dp))
            }
        }
        Divider()
        Column(Modifier.fillMaxWidth().background(Schmubble.colors.surface).padding(16.dp).windowInsetsPadding(WindowInsets.navigationBars)) {
            if (error != null) {
                Text(error, color = Schmubble.colors.danger, style = Schmubble.type.small)
                Spacer(Modifier.height(8.dp))
            }
            start()
        }
    }
}

@Composable
private fun LanguagePicker(languages: List<String>, language: String?, onSelect: (String) -> Unit) {
    val t = LocalTexts.current
    if (languages.size < 2 || language == null) return
    SectionTitle(t.language)
    Segmented(languages.map { it to t.languageName(it) }, language, onSelect)
}

/**
 * How long the game takes. The boards are drawn to the same scale, so the
 * cards show how much smaller or larger a mode is.
 */
@Composable
private fun ModePicker(presets: List<BoardPreset>, selected: String, classicBoard: String, onSelect: (String) -> Unit) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    val boards = remember(presets, classicBoard) {
        GameModes.all.mapNotNull { mode -> presets.boardOf(mode, classicBoard)?.let { Triple(mode, it.layout, BoardLayout(it.layout)) } }
    }
    // A core without modes only has classic games.
    if (boards.size < 2) return
    val largest = boards.maxOf { (_, _, board) -> maxOf(board.columns, board.rows) }
    SectionTitle(t.gameMode)
    Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(12.dp)) {
        for ((mode, layout, board) in boards) {
            val active = mode == selected
            val ink by animateColorAsState(if (active) c.primaryInk else c.fg, Motion.tween(Motion.Fast), label = "modeInk")
            SelectableCard(active, onClick = { onSelect(mode) }, modifier = Modifier.weight(1f)) {
                Box(Modifier.fillMaxWidth().aspectRatio(1f).alpha(if (active) 1f else 0.75f), contentAlignment = Alignment.Center) {
                    MiniBoard(layout, Modifier.fillMaxWidth(board.columns.toFloat() / largest))
                }
                Spacer(Modifier.height(2.dp))
                Text(t.modeName(mode), style = Schmubble.type.label.copy(fontWeight = if (active) FontWeight.SemiBold else FontWeight.Medium), color = ink, maxLines = 1)
                Text("${board.columns} × ${board.rows}", style = Schmubble.type.caption, color = c.fgSubtle, maxLines = 1)
            }
        }
    }
    Text(t.modeHint(selected), style = Schmubble.type.small, color = c.fgMuted)
}

/** The boards as a flat grid, three a row: a small picture, the name and the size; the chosen one tinted and checked. */
@Composable
private fun BoardPicker(presets: List<BoardPreset>, selected: String, onSelect: (String) -> Unit) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    SectionTitle(t.board)
    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        for (row in presets.chunked(3)) {
            Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                for (preset in row) {
                    val active = preset.name == selected
                    val board = remember(preset.layout) { BoardLayout(preset.layout) }
                    val ink by animateColorAsState(if (active) c.primaryInk else c.fg, Motion.tween(Motion.Fast), label = "boardInk")
                    SelectableCard(active, onClick = { onSelect(preset.name) }, modifier = Modifier.weight(1f)) {
                        // A square for every picture, so the names line up whatever the shape of the board.
                        Box(Modifier.fillMaxWidth().aspectRatio(1f).alpha(if (active) 1f else 0.75f), contentAlignment = Alignment.Center) {
                            MiniBoard(preset.layout)
                        }
                        Spacer(Modifier.height(2.dp))
                        Text(t.boardName(preset.name), style = Schmubble.type.label.copy(fontWeight = if (active) FontWeight.SemiBold else FontWeight.Medium), color = ink, maxLines = 1)
                        Text("${board.columns} × ${board.rows}", style = Schmubble.type.caption, color = c.fgSubtle, maxLines = 1)
                    }
                }
                repeat(3 - row.size) { Spacer(Modifier.weight(1f)) }
            }
        }
    }
}

