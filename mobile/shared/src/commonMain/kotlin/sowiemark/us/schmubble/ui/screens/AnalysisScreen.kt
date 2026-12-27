package sowiemark.us.schmubble.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.min
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import sowiemark.us.schmubble.AppGraph
import sowiemark.us.schmubble.core.MoveRequest
import sowiemark.us.schmubble.game.MoveBuilder
import sowiemark.us.schmubble.game.PlayedMove
import sowiemark.us.schmubble.game.Tile
import sowiemark.us.schmubble.game.summarize
import sowiemark.us.schmubble.game.tilesBefore
import sowiemark.us.schmubble.ui.AnalysisUiState
import sowiemark.us.schmubble.ui.AnalysisViewModel
import sowiemark.us.schmubble.ui.AnalyzedGame
import sowiemark.us.schmubble.ui.AnalyzedPlayer
import sowiemark.us.schmubble.ui.Avatar
import sowiemark.us.schmubble.ui.BotAvatar
import sowiemark.us.schmubble.ui.board.GamePlay
import sowiemark.us.schmubble.ui.i18n.LocalTexts
import sowiemark.us.schmubble.ui.i18n.Texts
import sowiemark.us.schmubble.ui.kit.EmptyState
import sowiemark.us.schmubble.ui.kit.Icon
import sowiemark.us.schmubble.ui.kit.IconButton
import sowiemark.us.schmubble.ui.kit.Icons
import sowiemark.us.schmubble.ui.kit.Schmubble
import sowiemark.us.schmubble.ui.kit.SectionTitle
import sowiemark.us.schmubble.ui.kit.Segmented
import sowiemark.us.schmubble.ui.kit.Sheet
import sowiemark.us.schmubble.ui.kit.Spinner
import sowiemark.us.schmubble.ui.kit.Text
import sowiemark.us.schmubble.ui.kit.TileFace
import sowiemark.us.schmubble.ui.shell.TopBar

private fun describe(t: Texts, move: PlayedMove): String = when (move.type) {
    MoveRequest.PLACE -> t.movePlace(move.words.joinToString(), move.score)
    MoveRequest.EXCHANGE -> t.moveExchange(move.exchanged)
    MoveRequest.PASS -> t.movePass
    else -> if (move.timedOut) t.moveTimedOut else t.moveForfeit
}

/** A finished game move by move: what was played and what was possible. */
@Composable
fun AnalysisScreen(graph: AppGraph, viewModel: AnalysisViewModel, onBack: () -> Unit) {
    val t = LocalTexts.current
    val state by viewModel.state.collectAsStateWithLifecycle()
    var list by remember { mutableStateOf(false) }
    val game = state.game
    val move = state.move
    if (game == null || move == null) {
        Column(Modifier.fillMaxSize()) {
            TopBar(t.analysis, onBack)
            val error = state.error
            when {
                error != null -> EmptyState(error(t))
                game != null -> EmptyState(t.noBestMove)
                else -> Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) { Spinner(size = 28.dp) }
            }
        }
        return
    }
    val best = state.analyses[move.turn]?.best
    // A swap or a pass has nothing to lay out, so the best move shows instead.
    val laid = if (best != null && (state.showBest || move.type != MoveRequest.PLACE)) best.placed else move.placed
    val before = remember(game, move) { game.moves.tilesBefore(move.turn) }

    // Other tiles on the board also zoom it out, so the move is always in view.
    GamePlay(
        layout = game.layout,
        tiles = remember(before, laid) { before + laid },
        builder = remember { MoveBuilder(emptyList()) },
        onChange = {},
        interactive = false,
        showRack = false,
        highlighted = laid.keys,
        topBar = { TopBar(t.analysis, onBack, actions = { IconButton(Icons.History, { list = true }) }) },
        panelTop = { MovePanel(graph, state, game, move, viewModel) },
        status = null,
        actions = {},
    )

    Sheet(open = list, onDismiss = { list = false }, title = t.analysis) {
        Details(graph, state, game) { index ->
            viewModel.show(index)
            list = false
        }
    }
}

/** The move below the board: who made it, how good it was and the tiles they had. */
@Composable
private fun MovePanel(graph: AppGraph, state: AnalysisUiState, game: AnalyzedGame, move: PlayedMove, viewModel: AnalysisViewModel) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    val analysis = state.analyses[move.turn]
    val best = analysis?.best
    val placed = move.type == MoveRequest.PLACE
    val player = game.players.firstOrNull { it.id == move.playerId }
    Column(Modifier.fillMaxWidth(), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            IconButton(Icons.ChevronLeft, { viewModel.show(state.index - 1) }, enabled = state.index > 0)
            Row(Modifier.weight(1f), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp, Alignment.CenterHorizontally)) {
                PlayerPicture(graph, game, player, 32.dp)
                Column(Modifier.weight(1f, fill = false)) {
                    Text("${player?.name?.invoke(t) ?: t.somebody} · ${describe(t, move)}", style = Schmubble.type.bodyStrong, maxLines = 1)
                    Text(t.analysisPosition(state.index + 1, game.moves.size), style = Schmubble.type.caption, color = c.fgSubtle)
                }
            }
            IconButton(Icons.ChevronRight, { viewModel.show(state.index + 1) }, enabled = state.index < game.moves.lastIndex)
        }
        // Fixed heights, so the board keeps its size from move to move.
        Box(Modifier.fillMaxWidth().height(18.dp), contentAlignment = Alignment.CenterStart) {
            if (best != null) RatingBar(move.score, best.score, t.analysisScore(move.score, best.score))
        }
        Row(Modifier.fillMaxWidth().height(36.dp).padding(horizontal = 4.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            if (placed && best != null) {
                Segmented(listOf(false to t.analysisPlayed, true to t.statsBestMove), state.showBest, viewModel::showBest, Modifier.width(196.dp))
            }
            val failure = state.failed[move.turn]
            val (text, color) = when {
                move.type == MoveRequest.FORFEIT -> "" to c.fgMuted
                !move.analyzable -> t.analysisNotRecorded to c.fgMuted
                failure != null -> failure(t) to c.danger
                analysis == null -> t.analysisLoading to c.fgMuted
                best == null -> t.analysisNoWord to c.fgMuted
                state.showBest || !placed -> t.analysisBest(best.words.joinToString(), best.score) to c.fgMuted
                else -> "" to c.fgMuted
            }
            Text(text, Modifier.weight(1f), style = Schmubble.type.small, color = color, maxLines = 2)
        }
        StillRack(analysis?.rack.orEmpty())
    }
}

/** The tiles a player had, only to look at. */
@Composable
private fun StillRack(rack: List<Tile>) {
    BoxWithConstraints(Modifier.fillMaxWidth()) {
        val gap = 6.dp
        val size = min(54.dp, (maxWidth - gap * 6) / 7)
        Row(Modifier.fillMaxWidth().height(size + 12.dp), horizontalArrangement = Arrangement.spacedBy(gap, Alignment.CenterHorizontally)) {
            for (tile in rack) TileFace(if (tile.isBlankJoker) "" else tile.letter, tile.score, size, joker = tile.isJoker)
        }
    }
}

@Composable
private fun PlayerPicture(graph: AppGraph, game: AnalyzedGame, player: AnalyzedPlayer?, size: Dp) {
    val name = player?.name?.invoke(LocalTexts.current).orEmpty()
    when {
        player?.botLevel != null -> BotAvatar(graph, player.botId.orEmpty(), name, player.botLevel, size = size, language = game.language)
        player?.avatar != null -> Avatar(graph, player.avatar, name, size = size)
        else -> sowiemark.us.schmubble.ui.kit.Avatar(null, name.ifEmpty { "?" }, size = size)
    }
}

/** How close every player came to the best moves, and all moves with the points they left. */
@Composable
private fun Details(graph: AppGraph, state: AnalysisUiState, game: AnalyzedGame, onMove: (Int) -> Unit) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    if (state.done < state.total) {
        Text(t.analysisProgress(state.done, state.total), style = Schmubble.type.small, color = c.fgMuted)
    } else {
        for (summary in remember(game, state.analyses) { game.moves.summarize(state.analyses) }) {
            val player = game.players.firstOrNull { it.id == summary.playerId }
            Row(Modifier.fillMaxWidth().padding(vertical = 6.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                PlayerPicture(graph, game, player, 32.dp)
                Column(Modifier.weight(1f)) {
                    Text(player?.name?.invoke(t) ?: t.somebody, style = Schmubble.type.bodyStrong, maxLines = 1)
                    Text(t.analysisPoints(summary.played, summary.possible), style = Schmubble.type.small, color = c.fgMuted)
                    summary.missed?.let { missed ->
                        val index = game.moves.indexOfFirst { it.turn == missed.turn }
                        Text(
                            t.analysisMissed(missed.points, index + 1),
                            Modifier.clickable { onMove(index) }.padding(vertical = 2.dp),
                            style = Schmubble.type.small,
                            color = c.primaryInk,
                        )
                    }
                }
                summary.percent?.let { Text("$it %", style = Schmubble.type.score) }
            }
        }
    }
    Text(t.analysisHint, Modifier.padding(vertical = 6.dp), style = Schmubble.type.caption, color = c.fgSubtle)
    if (game.otherDictionary) Text(t.analysisOtherDictionary, Modifier.padding(bottom = 6.dp), style = Schmubble.type.caption, color = c.fgSubtle)
    SectionTitle(t.history, count = game.moves.size)
    game.moves.forEachIndexed { index, move ->
        val analysis = state.analyses[move.turn]
        Row(
            Modifier
                .fillMaxWidth()
                .clip(RoundedCornerShape(8.dp))
                .background(if (index == state.index) c.primarySoft else Color.Transparent)
                .clickable { onMove(index) }
                .heightIn(min = 44.dp)
                .padding(horizontal = 6.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(10.dp),
        ) {
            Text("${index + 1}", Modifier.width(22.dp), style = Schmubble.type.caption, color = c.fgSubtle, textAlign = TextAlign.End, maxLines = 1)
            PlayerPicture(graph, game, game.players.firstOrNull { it.id == move.playerId }, 24.dp)
            Text(describe(t, move), Modifier.weight(1f), style = Schmubble.type.small, maxLines = 1)
            if (analysis != null) {
                val left = (analysis.best?.score ?: 0) - move.score
                if (left > 0) Text("−$left", style = Schmubble.type.small, color = c.fgMuted, maxLines = 1)
                else Icon(Icons.Check, size = 16.dp, color = c.primaryInk)
            }
        }
    }
}
