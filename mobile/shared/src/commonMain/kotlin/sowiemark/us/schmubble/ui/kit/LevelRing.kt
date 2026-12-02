package sowiemark.us.schmubble.ui.kit

import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.size
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

/**
 * The level of the player in a ring that fills up towards the next level,
 * like the badge in the header of the website. [share] is 0 to 1.
 */
@Composable
fun LevelRing(
    level: Int,
    share: Float,
    modifier: Modifier = Modifier,
    size: Dp = 24.dp,
    ink: Color = Schmubble.colors.fg,
    animate: Boolean = true,
) {
    val c = Schmubble.colors
    val shown by animateFloatAsState(share.coerceIn(0f, 1f), Motion.tween(Motion.Slow), label = "levelRing")
    val fill = if (animate) shown else share.coerceIn(0f, 1f)
    val stroke = size * 0.1f
    Box(modifier.size(size), contentAlignment = Alignment.Center) {
        Canvas(Modifier.fillMaxSize()) {
            val width = stroke.toPx()
            val inset = width / 2
            val arcSize = androidx.compose.ui.geometry.Size(this.size.width - width, this.size.height - width)
            val topLeft = androidx.compose.ui.geometry.Offset(inset, inset)
            drawArc(c.surface3, 0f, 360f, false, topLeft, arcSize, style = Stroke(width))
            if (fill > 0f) drawArc(c.gold, -90f, 360f * fill, false, topLeft, arcSize, style = Stroke(width, cap = StrokeCap.Round))
        }
        val digits = level.toString().length
        val font = (size.value * if (digits > 1) 0.42f else 0.5f).sp
        Text(level.toString(), style = Schmubble.type.caption.copy(fontSize = font, lineHeight = font, fontWeight = FontWeight.Bold), color = ink, maxLines = 1)
    }
}
