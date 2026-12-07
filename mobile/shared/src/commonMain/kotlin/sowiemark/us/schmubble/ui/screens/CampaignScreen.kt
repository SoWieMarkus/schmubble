package sowiemark.us.schmubble.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.asPaddingValues
import androidx.compose.foundation.layout.navigationBars
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.statusBars
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.lazy.grid.GridCells
import androidx.compose.foundation.lazy.grid.GridItemSpan
import androidx.compose.foundation.lazy.grid.LazyVerticalGrid
import androidx.compose.foundation.lazy.grid.items
import androidx.compose.animation.core.Animatable
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import sowiemark.us.schmubble.game.LevelSort
import sowiemark.us.schmubble.game.LevelSummary
import sowiemark.us.schmubble.game.Medal
import sowiemark.us.schmubble.game.medalProgress
import sowiemark.us.schmubble.game.sortedFor
import sowiemark.us.schmubble.AppGraph
import sowiemark.us.schmubble.ui.CampaignViewModel
import sowiemark.us.schmubble.ui.LanguageFlag
import sowiemark.us.schmubble.ui.i18n.LocalTexts
import sowiemark.us.schmubble.ui.kit.Icon
import sowiemark.us.schmubble.ui.kit.IconButton
import sowiemark.us.schmubble.ui.kit.Icons
import sowiemark.us.schmubble.ui.kit.ListRow
import sowiemark.us.schmubble.ui.kit.Motion
import sowiemark.us.schmubble.ui.kit.PageTitle
import sowiemark.us.schmubble.ui.kit.ProgressBar
import sowiemark.us.schmubble.ui.kit.Radii
import sowiemark.us.schmubble.ui.kit.Schmubble
import sowiemark.us.schmubble.ui.kit.Segmented
import sowiemark.us.schmubble.ui.kit.Sheet
import sowiemark.us.schmubble.ui.kit.Skeleton
import sowiemark.us.schmubble.ui.kit.Text
import sowiemark.us.schmubble.ui.kit.pressScale
import sowiemark.us.schmubble.ui.shell.TabBarHeight

/** The levels of a language as a grid with their medals, like website/src/pages/Levels.tsx. */
@Composable
fun CampaignScreen(graph: AppGraph, viewModel: CampaignViewModel, onLevel: (String, Int) -> Unit) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    val state by viewModel.state.collectAsStateWithLifecycle()
    val language = state.language
    // The whole grid fades in at once when the levels arrive, rather than cell by cell. Only the
    // first time for a language: coming back to the tab, the levels are just there.
    val loaded = state.levels.isNotEmpty()
    val levels = remember(state.levels, state.sort) { state.levels.sortedFor(state.sort) }
    var shown by rememberSaveable(language) { mutableStateOf(false) }
    var sorting by remember { mutableStateOf(false) }
    val reveal = remember(language) { Animatable(if (shown) 1f else 0f) }
    LaunchedEffect(language, loaded) {
        if (loaded && reveal.value < 1f) {
            reveal.animateTo(1f, Motion.tween(Motion.Normal))
            shown = true
        }
    }
    LazyVerticalGrid(
        columns = GridCells.Adaptive(76.dp),
        modifier = Modifier.fillMaxSize().windowInsetsPadding(WindowInsets.statusBars),
        // Room for the tab bar and the navigation bar of the system below it.
        contentPadding = PaddingValues(
            start = 16.dp,
            end = 16.dp,
            top = 16.dp,
            bottom = TabBarHeight + 32.dp + WindowInsets.navigationBars.asPaddingValues().calculateBottomPadding(),
        ),
        horizontalArrangement = Arrangement.spacedBy(8.dp),
        verticalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        item(span = { GridItemSpan(maxLineSpan) }) {
            Column(verticalArrangement = Arrangement.spacedBy(12.dp), modifier = Modifier.padding(bottom = 8.dp)) {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    PageTitle(t.campaign, Modifier.weight(1f))
                    if (state.levels.isNotEmpty()) {
                        // Highlighted when the list is in another order than by number.
                        IconButton(Icons.ArrowDownUp, { sorting = true }, tint = if (state.sort == LevelSort.Number) c.fgMuted else c.primaryInk)
                    }
                }
                if (state.levels.isNotEmpty()) {
                    val progress = medalProgress(state.levels.map { it.medal })
                    Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                        ProgressBar(progress, Modifier.weight(1f))
                        Text("${(progress * 100).toInt()} %", style = Schmubble.type.caption.copy(fontWeight = FontWeight.Medium), color = c.fgMuted)
                    }
                }
                if (state.languages.size > 1 && language != null) {
                    Segmented(
                        state.languages.map { it to "" },
                        language,
                        viewModel::select,
                        leading = { code, chosen -> LanguageFlag(graph, code, Modifier.alpha(if (chosen) 1f else 0.45f)) },
                    )
                }
            }
        }
        if (state.levels.isEmpty()) {
            items(16) { Skeleton(Modifier.aspectRatio(1f), Radii.Lg) }
        }
        items(levels, key = { "${language}-${it.level.number}" }) { summary ->
            val cellModifier = Modifier.graphicsLayer {
                val p = reveal.value
                alpha = p
                translationY = (1f - p) * 8.dp.toPx()
            }
            LevelCell(summary, cellModifier) { language?.let { onLevel(it, summary.level.number) } }
        }
    }
    SortSheet(sorting, state.sort, { viewModel.sort(it); sorting = false }) { sorting = false }
}

/** The orders of the level list to pick from, the chosen one with a check. */
@Composable
private fun SortSheet(open: Boolean, sort: LevelSort, onSort: (LevelSort) -> Unit, onDismiss: () -> Unit) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    Sheet(open = open, onDismiss = onDismiss, title = t.sortLabel) {
        for ((option, label) in listOf(LevelSort.Number to t.sortNumber, LevelSort.Best to t.sortBest, LevelSort.Worst to t.sortWorst)) {
            ListRow(
                label,
                onClick = { onSort(option) },
                trailing = { if (option == sort) Icon(Icons.Check, color = c.primaryInk) },
                titleColor = if (option == sort) c.primaryInk else Color.Unspecified,
            )
        }
    }
}

@Composable
private fun LevelCell(summary: LevelSummary, modifier: Modifier = Modifier, onClick: () -> Unit) {
    val c = Schmubble.colors
    val medal = summary.medal
    val source = remember { MutableInteractionSource() }
    val champion = medal == Medal.Champion
    Column(
        modifier
            .aspectRatio(1f)
            .pressScale(source, 0.94f)
            .clip(Radii.Lg)
            .background(if (medal == Medal.None) c.surface else c.medal(medal).copy(alpha = if (c.dark) 0.16f else 0.12f))
            .border(if (champion) 2.dp else 1.dp, if (medal == Medal.None) c.line else c.medal(medal).copy(alpha = 0.6f), Radii.Lg)
            .clickable(source, androidx.compose.foundation.LocalIndication.current, onClick = onClick)
            .padding(6.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Center,
    ) {
        Text(summary.level.number.toString(), style = Schmubble.type.title.copy(fontSize = 24.sp, lineHeight = 26.sp))
        Spacer(Modifier.height(2.dp))
        Box(Modifier.height(16.dp), contentAlignment = Alignment.Center) {
            if (medal != Medal.None) Icon(if (champion) Icons.Crown else Icons.Medal, size = 16.dp, color = c.medal(medal))
        }
        val best = summary.best
        Row {
            Text(best?.score?.toString() ?: "–", style = Schmubble.type.caption.copy(fontWeight = FontWeight.Medium), color = if (best == null) c.fgSubtle else c.fgMuted)
        }
    }
}
