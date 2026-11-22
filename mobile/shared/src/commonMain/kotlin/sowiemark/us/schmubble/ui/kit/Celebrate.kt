package sowiemark.us.schmubble.ui.kit

import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.animateIntAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Canvas
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Color
import kotlin.math.PI
import kotlin.math.cos
import kotlin.math.sin
import kotlin.random.Random

/** Confetti that bursts out from the middle once for every new [trigger]. */
@Composable
fun Burst(trigger: Any?, modifier: Modifier = Modifier, colors: List<Color> = burstColors(), count: Int = 28) {
    if (trigger == null) return
    val progress = remember(trigger) { Animatable(0f) }
    val particles = remember(trigger) {
        val random = Random(trigger.hashCode())
        List(count) {
            Particle(
                angle = random.nextDouble(0.0, 2 * PI),
                speed = 0.55f + random.nextFloat() * 0.45f,
                size = 3f + random.nextFloat() * 4f,
                color = colors[it % colors.size],
                spin = random.nextFloat() * 2 - 1,
            )
        }
    }
    LaunchedEffect(trigger) { progress.animateTo(1f, tween(1100, easing = Motion.Ease)) }
    Canvas(modifier) {
        val p = progress.value
        if (p >= 1f) return@Canvas
        val reach = size.minDimension * 0.55f
        for (particle in particles) {
            val distance = reach * particle.speed * p
            val fall = p * p * size.minDimension * 0.25f
            val center = Offset(
                size.width / 2 + (cos(particle.angle) * distance).toFloat(),
                size.height / 2 + (sin(particle.angle) * distance).toFloat() + fall,
            )
            val s = particle.size * density * (1f - p * 0.5f)
            drawCircle(particle.color.copy(alpha = (1f - p).coerceIn(0f, 1f)), s, center)
        }
    }
}

private data class Particle(val angle: Double, val speed: Float, val size: Float, val color: Color, val spin: Float)

@Composable
private fun burstColors(): List<Color> {
    val c = Schmubble.colors
    return listOf(c.gold, c.primaryInk, c.cellTw, c.cellTl, c.champion, c.tileEdge)
}

/** A number that counts up to its new value. */
@Composable
fun countUp(value: Int, duration: Int = 700): Int {
    val shown by animateIntAsState(value, tween(duration, easing = Motion.Ease), label = "count")
    return shown
}
