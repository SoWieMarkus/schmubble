package sowiemark.us.schmubble.ui.kit

import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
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
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.graphics.lerp
import androidx.compose.ui.layout.layout
import androidx.compose.ui.unit.Constraints
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

/** The score the pill showed before the current one; a new best counts up from there. */
private class ScoreTrack(var current: Int, var before: Int)

/** Places the content centered just below its parent's bounds, without taking any room. */
private fun Modifier.below(gap: Dp) = layout { measurable, constraints ->
    val placeable = measurable.measure(Constraints())
    layout(constraints.maxWidth, constraints.maxHeight) {
        placeable.place((constraints.maxWidth - placeable.width) / 2, constraints.maxHeight + gap.roundToPx())
    }
}

/**
 * The best move in the top bar, like "REGIEN · 6"; a tap lays it out on the board again.
 * A new [celebrate] key marks a new best: the pill pops, glows gold, throws a few sparks,
 * its medal springs in and it counts up from the best before, or from 0 for the very first
 * one. A [chip] like "+20 XP" pops out under it and fades away; it may come a moment later.
 */
@Composable
fun BestMovePill(
    score: Int,
    label: (Int) -> String,
    onClick: () -> Unit,
    celebrate: Any?,
    modifier: Modifier = Modifier,
    maxWidth: Dp = 140.dp,
    chip: String? = null,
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
    val iconPop = remember { Animatable(1f) }
    val chipShow = remember { Animatable(0f) }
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
        launch {
            iconPop.snapTo(0f)
            delay(120)
            iconPop.animateTo(1f, Motion.bouncy())
        }
        count.animateTo(score.toFloat(), tween(700, easing = Motion.Ease))
    }
    // The chip pops in, stays a moment and fades away.
    LaunchedEffect(celebrate, chip) {
        if (celebrate == null || chip == null) {
            chipShow.snapTo(0f)
            return@LaunchedEffect
        }
        chipShow.snapTo(0f)
        delay(300)
        chipShow.animateTo(1f, Motion.bouncy())
        delay(2200)
        chipShow.animateTo(0f, tween(500))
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
            if (icon != null) {
                // A new medal springs in with a little turn, like in the toasts.
                Box(
                    Modifier.graphicsLayer {
                        scaleX = iconPop.value
                        scaleY = iconPop.value
                        rotationZ = (1f - iconPop.value) * -40f
                    },
                ) { icon() }
            }
            // The final score holds the width, so the pill does not grow while it counts up;
            // digits of equal width keep the number itself from wobbling.
            val style = Schmubble.type.label.copy(fontFeatureSettings = "tnum")
            Box(Modifier.widthIn(max = maxWidth), contentAlignment = Alignment.CenterStart) {
                Text(label(score), Modifier.alpha(0f), style = style, maxLines = 1)
                Text(label(shown), style = style, color = lerp(c.fgMuted, c.gold, glow.value), maxLines = 1)
            }
        }
        // Larger than the pill and not clipped, so the sparks fly out of it; it takes no room in the bar.
        Burst(
            celebrate,
            Modifier.matchParentSize().wrapContentSize(unbounded = true).requiredSize(84.dp),
            count = 14,
        )
        if (chip != null && chipShow.value > 0f) {
            Text(
                chip,
                Modifier
                    .matchParentSize()
                    .below(4.dp)
                    .graphicsLayer {
                        scaleX = 0.4f + 0.6f * chipShow.value
                        scaleY = 0.4f + 0.6f * chipShow.value
                        alpha = chipShow.value.coerceIn(0f, 1f)
                    }
                    .clip(CircleShape)
                    .background(c.surface)
                    .background(c.primaryInk.copy(alpha = 0.14f))
                    .padding(horizontal = 8.dp, vertical = 2.dp),
                style = Schmubble.type.label,
                color = c.primaryInk,
                maxLines = 1,
            )
        }
    }
}
