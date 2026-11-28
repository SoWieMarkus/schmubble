package sowiemark.us.schmubble.ui.screens

import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import sowiemark.us.schmubble.AppGraph
import sowiemark.us.schmubble.ui.ArchiveViewModel
import sowiemark.us.schmubble.ui.GamesViewModel
import sowiemark.us.schmubble.ui.i18n.LocalTexts
import sowiemark.us.schmubble.ui.kit.EmptyState
import sowiemark.us.schmubble.ui.kit.Icons
import sowiemark.us.schmubble.ui.kit.Schmubble
import sowiemark.us.schmubble.ui.kit.Skeleton
import sowiemark.us.schmubble.ui.kit.Text
import sowiemark.us.schmubble.ui.shell.Page
import sowiemark.us.schmubble.ui.shell.appear
import kotlin.time.Instant

/** Ended games, online and offline, most recently ended first. */
@Composable
fun ArchiveScreen(
    graph: AppGraph,
    archive: ArchiveViewModel,
    offline: GamesViewModel,
    onOnlineGame: (Long) -> Unit,
    onOfflineGame: (Long) -> Unit,
    onBack: () -> Unit,
) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    val state by archive.state.collectAsStateWithLifecycle()
    val offlineState by offline.state.collectAsStateWithLifecycle()

    Page(t.archive, subtitle = t.archiveHint, onBack = onBack, tabbed = false) {
        state.error?.let { Text(it(t), color = c.danger, style = Schmubble.type.small) }
        // One list, sorted by when the game last changed, which is when it ended.
        val rows: List<Pair<Long, @Composable (Modifier) -> Unit>> =
            state.online.map { game ->
                val at = runCatching { Instant.parse(game.updatedAt).toEpochMilliseconds() }.getOrDefault(0L)
                at to @Composable { m: Modifier -> OnlineGameCard(graph, game, onOnlineGame, m) }
            } + offlineState.games.filter { it.finished }.map { game ->
                game.updatedAt to @Composable { m: Modifier -> OfflineGameCard(graph, t, game, offlineState.bots, onOfflineGame, m) }
            }
        when {
            state.loading && rows.isEmpty() -> repeat(3) { Skeleton(Modifier.fillMaxWidth().height(76.dp)) }
            rows.isEmpty() -> EmptyState(t.archiveEmpty, icon = Icons.History)
            else -> Rows(rows.sortedByDescending { it.first }.mapIndexed { i, (_, row) -> @Composable { row(Modifier.appear(i)) } })
        }
    }
}
