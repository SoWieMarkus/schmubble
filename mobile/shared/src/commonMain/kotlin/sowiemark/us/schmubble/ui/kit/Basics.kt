package sowiemark.us.schmubble.ui.kit

import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.RepeatMode
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.IndicationNodeFactory
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.interaction.InteractionSource
import androidx.compose.foundation.interaction.PressInteraction
import androidx.compose.foundation.interaction.collectIsPressedAsState
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.text.BasicText
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.composed
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.ColorFilter
import androidx.compose.ui.graphics.Shape
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.StrokeJoin
import androidx.compose.ui.graphics.drawscope.ContentDrawScope
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.graphics.vector.PathParser
import androidx.compose.ui.graphics.vector.rememberVectorPainter
import androidx.compose.ui.node.CompositionLocalConsumerModifierNode
import androidx.compose.ui.node.DelegatableNode
import androidx.compose.ui.node.DrawModifierNode
import androidx.compose.ui.node.currentValueOf
import androidx.compose.ui.node.invalidateDraw
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.launch

/** Builds a lucide icon: SVG paths on a 24 grid, stroked 2 wide with round ends. */
internal fun lucide(name: String, vararg paths: String, filled: Boolean = false): ImageVector =
    ImageVector.Builder(name, 24.dp, 24.dp, 24f, 24f).apply {
        for (d in paths) {
            addPath(
                pathData = PathParser().parsePathString(d).toNodes(),
                fill = if (filled) SolidColor(Color.Black) else null,
                stroke = SolidColor(Color.Black),
                strokeLineWidth = 2f,
                strokeLineCap = StrokeCap.Round,
                strokeLineJoin = StrokeJoin.Round,
            )
        }
    }.build()

@Composable
fun Icon(icon: ImageVector, modifier: Modifier = Modifier, size: Dp = 20.dp, color: Color = Schmubble.colors.fg) {
    Image(
        painter = rememberVectorPainter(icon),
        contentDescription = null,
        colorFilter = ColorFilter.tint(color),
        modifier = modifier.size(size),
    )
}

@Composable
fun Text(
    text: String,
    modifier: Modifier = Modifier,
    style: TextStyle = Schmubble.type.body,
    color: Color = Color.Unspecified,
    textAlign: TextAlign? = null,
    maxLines: Int = Int.MAX_VALUE,
    overflow: TextOverflow = TextOverflow.Ellipsis,
) {
    val ink = if (color != Color.Unspecified) color else if (style.color != Color.Unspecified) style.color else Schmubble.colors.fg
    BasicText(
        text = text,
        modifier = modifier,
        style = style.merge(color = ink, textAlign = textAlign ?: TextAlign.Unspecified),
        maxLines = maxLines,
        overflow = overflow,
    )
}

/** A soft overlay while something is pressed, the indication of the whole app. */
object PressIndication : IndicationNodeFactory {
    override fun create(interactionSource: InteractionSource): DelegatableNode = PressNode(interactionSource)
    override fun equals(other: Any?) = other === this
    override fun hashCode() = 7
}

private class PressNode(private val source: InteractionSource) :
    Modifier.Node(), DrawModifierNode, CompositionLocalConsumerModifierNode {
    private val alpha = Animatable(0f)

    override fun onAttach() {
        coroutineScope.launch {
            var pressed = 0
            source.interactions.collect { interaction ->
                when (interaction) {
                    is PressInteraction.Press -> {
                        pressed++
                        launch { alpha.animateTo(1f, tween(60)) { invalidateDraw() } }
                    }
                    is PressInteraction.Release, is PressInteraction.Cancel -> {
                        pressed = (pressed - 1).coerceAtLeast(0)
                        if (pressed == 0) launch { alpha.animateTo(0f, tween(240)) { invalidateDraw() } }
                    }
                }
            }
        }
    }

    override fun ContentDrawScope.draw() {
        drawContent()
        val value = alpha.value
        if (value > 0f) {
            val dark = currentValueOf(LocalColors).dark
            drawRect((if (dark) Color.White else Color(0xFF281E0F)).copy(alpha = (if (dark) 0.08f else 0.06f) * value))
        }
    }
}

/** Shrinks a little while pressed, the way buttons react in the app. */
fun Modifier.pressScale(source: InteractionSource, pressed: Float = 0.97f): Modifier = composedPressScale(source, pressed)

@Composable
private fun pressScaleValue(source: InteractionSource, pressed: Float): Float {
    val isPressed by source.collectIsPressedAsState()
    val scale by animateFloatAsState(if (isPressed) pressed else 1f, Motion.snappy(), label = "press")
    return scale
}

private fun Modifier.composedPressScale(source: InteractionSource, pressed: Float): Modifier =
    this.composed {
        val scale = pressScaleValue(source, pressed)
        Modifier.graphicsLayer { scaleX = scale; scaleY = scale }
    }

/** A turning arc while something loads. */
@Composable
fun Spinner(modifier: Modifier = Modifier, size: Dp = 20.dp, color: Color = Schmubble.colors.primaryInk) {
    val turn = rememberInfiniteTransition(label = "spinner")
    val angle by turn.animateFloat(0f, 360f, infiniteRepeatable(tween(900, easing = LinearEasing)), label = "angle")
    val sweep by turn.animateFloat(60f, 260f, infiniteRepeatable(tween(1200, easing = Motion.Ease), RepeatMode.Reverse), label = "sweep")
    Canvas(modifier.size(size)) {
        val stroke = this.size.minDimension * 0.12f
        drawArc(color.copy(alpha = 0.18f), 0f, 360f, false, style = Stroke(stroke))
        drawArc(color, angle, sweep, false, style = Stroke(stroke, cap = StrokeCap.Round))
    }
}

/** A shimmering placeholder in the shape of the content that is still loading. */
@Composable
fun Skeleton(modifier: Modifier = Modifier, shape: Shape = Radii.Md) {
    val colors = Schmubble.colors
    val shimmer = rememberInfiniteTransition(label = "skeleton")
    val x by shimmer.animateFloat(-1f, 2f, infiniteRepeatable(tween(1400, easing = LinearEasing)), label = "x")
    Box(
        modifier
            .clip(shape)
            .background(colors.surface2)
            .graphicsLayer { }
            .background(
                Brush.linearGradient(
                    0f to Color.Transparent,
                    0.5f to colors.surface3.copy(alpha = 0.9f),
                    1f to Color.Transparent,
                    start = androidx.compose.ui.geometry.Offset(x * 600f - 300f, 0f),
                    end = androidx.compose.ui.geometry.Offset(x * 600f + 300f, 0f),
                ),
            ),
    )
}

@Composable
fun Divider(modifier: Modifier = Modifier) {
    Box(modifier.fillMaxWidth().height(1.dp).background(Schmubble.colors.line))
}
