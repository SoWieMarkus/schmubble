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
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import sowiemark.us.schmubble.game.LevelSummary
import sowiemark.us.schmubble.game.Medal
import sowiemark.us.schmubble.game.medalProgress
import sowiemark.us.schmubble.ui.CampaignViewModel
import sowiemark.us.schmubble.ui.i18n.LocalTexts
import sowiemark.us.schmubble.ui.kit.Icon
import sowiemark.us.schmubble.ui.kit.Icons
import sowiemark.us.schmubble.ui.kit.PageTitle
import sowiemark.us.schmubble.ui.kit.ProgressBar
import sowiemark.us.schmubble.ui.kit.Radii
import sowiemark.us.schmubble.ui.kit.Schmubble
import sowiemark.us.schmubble.ui.kit.Segmented
import sowiemark.us.schmubble.ui.kit.Skeleton
import sowiemark.us.schmubble.ui.kit.Text
import sowiemark.us.schmubble.ui.kit.pressScale
import sowiemark.us.schmubble.ui.shell.TabBarHeight
import sowiemark.us.schmubble.ui.shell.appear

/** The levels of a language as a grid with their medals, like website/src/pages/Levels.tsx. */
@Composable
fun CampaignScreen(viewModel: CampaignViewModel, onLevel: (String, Int) -> Unit) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    val state by viewModel.state.collectAsStateWithLifecycle()
    val language = state.language
    val medals = state.levels.count { it.medal != Medal.None }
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
                PageTitle(t.campaign, subtitle = t.medalsOf(medals, state.levels.size))
                if (state.levels.isNotEmpty()) {
                    val progress = medalProgress(state.levels.map { it.medal })
                    Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                        ProgressBar(progress, Modifier.weight(1f))
                        Text("${(progress * 100).toInt()} %", style = Schmubble.type.caption.copy(fontWeight = FontWeight.Medium), color = c.fgMuted)
                    }
                }
                if (state.languages.size > 1 && language != null) {
                    Segmented(state.languages.map { it to t.languageName(it) }, language, viewModel::select)
                }
            }
        }
        if (state.levels.isEmpty()) {
            items(16) { Skeleton(Modifier.aspectRatio(1f), Radii.Lg) }
        }
        items(state.levels, key = { "${language}-${it.level.number}" }) { summary ->
            LevelCell(summary, Modifier.appear(summary.level.number % 24)) { language?.let { onLevel(it, summary.level.number) } }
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
