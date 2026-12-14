package sowiemark.us.schmubble.ui.kit

import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.requiredSize
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.layout.wrapContentSize
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.graphics.lerp
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

/** The score the pill showed before the current one; a new best counts up from there. */
private class ScoreTrack(var current: Int, var before: Int)

/**
 * The best move in the top bar, like "REGIEN · 6"; a tap lays it out on the board again.
 * A new [celebrate] key marks a new best: the pill pops, glows gold, throws a few sparks
 * and counts up from the best before, or from 0 for the very first one.
 */
@Composable
fun BestMovePill(
    score: Int,
    label: (Int) -> String,
    onClick: () -> Unit,
    celebrate: Any?,
    modifier: Modifier = Modifier,
    maxWidth: Dp = 140.dp,
    icon: (@Composable () -> Unit)? = null,
) {
    val c = Schmubble.colors
    val track = remember { ScoreTrack(score, if (celebrate != null) 0 else score) }
    if (score != track.current) {
        track.before = track.current
        track.current = score
    }
    val count = remember { Animatable(track.before.toFloat()) }
    val pop = remember { Animatable(1f) }
    val glow = remember { Animatable(0f) }
    LaunchedEffect(celebrate, score) {
        if (celebrate == null || track.before >= score) {
            count.snapTo(score.toFloat())
            return@LaunchedEffect
        }
        count.snapTo(track.before.toFloat())
        launch {
            pop.animateTo(1.18f, tween(180, easing = Motion.Ease))
            pop.animateTo(1f, spring(dampingRatio = 0.4f, stiffness = Spring.StiffnessMediumLow))
        }
        launch {
            glow.animateTo(1f, tween(Motion.Fast))
            delay(1100)
            glow.animateTo(0f, tween(600))
        }
        count.animateTo(score.toFloat(), tween(700, easing = Motion.Ease))
    }
    val shown = count.value.toInt()
    Box(modifier, contentAlignment = Alignment.Center) {
        Row(
            Modifier
                .graphicsLayer {
                    scaleX = pop.value
                    scaleY = pop.value
                }
                .border(1.5.dp, c.gold.copy(alpha = glow.value * 0.7f), CircleShape)
                .clip(CircleShape)
                .clickable(onClick = onClick)
                .padding(horizontal = 8.dp, vertical = 6.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(4.dp),
        ) {
            icon?.invoke()
            Text(
                label(shown),
                style = Schmubble.type.label,
                color = lerp(c.fgMuted, c.gold, glow.value),
                maxLines = 1,
                modifier = Modifier.widthIn(max = maxWidth),
            )
        }
        // Larger than the pill and not clipped, so the sparks fly out of it; it takes no room in the bar.
        Burst(
            celebrate,
            Modifier.matchParentSize().wrapContentSize(unbounded = true).requiredSize(84.dp),
            count = 14,
        )
    }
}
