package sowiemark.us.schmubble.ui.kit

import androidx.compose.animation.core.Animatable
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicText
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import coil3.compose.AsyncImage
import kotlinx.coroutines.delay

/**
 * A letter tile like on the website: a light wooden face with a darker
 * edge below, the letter in Fraunces and the score in the corner. A joker
 * shows its letter in italics without a score, a blank joker shows nothing.
 */
@Composable
fun TileFace(
    letter: String,
    score: Int,
    size: Dp,
    modifier: Modifier = Modifier,
    joker: Boolean = false,
) {
    val c = Schmubble.colors
    val type = Schmubble.type
    val density = LocalDensity.current
    val radius = size * 0.14f
    val shape = RoundedCornerShape(radius)
    val wood = Modifier
        .drawBehind {
            val r = CornerRadius(radius.toPx())
            val edge = size.toPx() * 0.06f
            // A soft shadow, then the wooden edge, below the face.
            drawRoundRect(c.shadow.copy(alpha = if (c.dark) 0.45f else 0.22f), Offset(0f, edge * 1.6f), this.size, r)
            drawRoundRect(c.tileEdge, Offset(0f, edge), this.size, r)
        }
        .clip(shape)
        .background(Brush.verticalGradient(listOf(c.tileTop, c.tile)))
    Box(
        modifier.size(size).then(wood),
        contentAlignment = Alignment.Center,
    ) {
        if (letter.isNotEmpty() && letter != "*") {
            val fontSize = with(density) { (size * if (joker) 0.52f else 0.58f).toSp() }
            BasicText(
                letter.uppercase(),
                style = TextStyle(
                    fontFamily = if (joker) type.tileItalic else type.tile,
                    fontWeight = if (joker) FontWeight.Medium else FontWeight.SemiBold,
                    fontSize = fontSize,
                    lineHeight = fontSize,
                    color = c.tileInk.copy(alpha = if (joker) 0.7f else 1f),
                    textAlign = TextAlign.Center,
                ),
                modifier = Modifier.graphicsLayer { translationY = -size.toPx() * 0.02f },
            )
        }
        if (!joker && score > 0) {
            val fontSize = with(density) { (size * 0.22f).toSp() }
            BasicText(
                score.toString(),
                style = TextStyle(fontFamily = type.sans, fontWeight = FontWeight.SemiBold, fontSize = fontSize, lineHeight = fontSize, color = c.tileInk),
                modifier = Modifier.align(Alignment.BottomEnd).padding(end = size * 0.09f, bottom = size * 0.06f),
            )
        }
    }
}

/** The back of a tile: the green default or the image of a skin. */
@Composable
fun TileBack(size: Dp, modifier: Modifier = Modifier, skinUrl: String? = null) {
    val c = Schmubble.colors
    val radius = size * 0.14f
    val shape = RoundedCornerShape(radius)
    Box(
        modifier
            .size(size)
            .drawBehind {
                drawRoundRect(c.tileBackEdge, Offset(0f, size.toPx() * 0.06f), this.size, CornerRadius(radius.toPx()))
            }
            .clip(shape)
            .background(c.tileBack),
    ) {
        if (skinUrl != null) {
            AsyncImage(skinUrl, contentDescription = null, contentScale = ContentScale.Crop, modifier = Modifier.fillMaxSize())
        } else {
            Box(Modifier.fillMaxSize().padding(size * 0.14f).border(1.dp, Color.White.copy(alpha = 0.2f), RoundedCornerShape(radius * 0.6f)))
        }
    }
}

private val logoTiles = listOf("S" to 1, "C" to 3, "H" to 4, "M" to 3, "U" to 1, "B" to 3, "B" to 3, "L" to 1, "E" to 1)
private val logoTilt = listOf(-3f, 2f, -1.5f, 2.5f, -2f, 1.5f, -2.5f, 2f, -1f)

/** Whether the logo dropped in already: it does so once after the app started, not on every visit of the page. */
private var logoDropped = false

/** SCHMUBBLE spelled in tiles; the tiles drop in one after another the first time the app shows it. */
@Composable
fun Logo(modifier: Modifier = Modifier, tile: Dp = 26.dp, animate: Boolean = true) {
    val drops = remember { animate && !logoDropped }
    if (drops) logoDropped = true
    Row(modifier, horizontalArrangement = Arrangement.spacedBy(tile * 0.1f)) {
        logoTiles.forEachIndexed { i, (letter, score) ->
            val drop = remember { Animatable(if (drops) 0f else 1f) }
            LaunchedEffect(Unit) {
                if (drop.value < 1f) {
                    delay(60L * i)
                    drop.animateTo(1f, Motion.bouncy())
                }
            }
            TileFace(
                letter,
                score,
                tile,
                Modifier.graphicsLayer {
                    rotationZ = logoTilt[i]
                    translationY = (1f - drop.value) * -tile.toPx() * 1.2f
                    alpha = drop.value.coerceIn(0f, 1f)
                },
            )
        }
    }
}

/**
 * A round picture of a player or bot; the initial on a tinted circle while it loads.
 * [online] adds a dot in the corner, green when true and grey when false; [bot]
 * puts a robot badge there instead. [status] describes the corner for screen readers.
 */
@Composable
fun Avatar(
    url: String?,
    initial: String,
    size: Dp = 40.dp,
    modifier: Modifier = Modifier,
    online: Boolean? = null,
    tint: Color? = null,
    ring: Boolean = true,
    bot: Boolean = false,
    status: String? = null,
) {
    val c = Schmubble.colors
    Box(modifier.size(size)) {
        // The ring is a disc of its own behind the picture, and the picture sits
        // inside it with padding. A border drawn over the clipped picture would
        // share the clip's edge: there the anti-aliased pixels of the ring let the
        // dark picture and tint show through, a faint fringe around the ring.
        Box(
            Modifier
                .fillMaxSize()
                .then(if (ring) Modifier.background(c.surface, CircleShape).padding(2.dp) else Modifier)
                .clip(CircleShape)
                .background(tint ?: c.surface3),
            contentAlignment = Alignment.Center,
        ) {
            val fontSize = with(LocalDensity.current) { (size * 0.42f).toSp() }
            Text(
                initial.take(1).uppercase(),
                style = Schmubble.type.heading.copy(fontSize = fontSize, lineHeight = fontSize),
                color = c.fgMuted,
            )
            if (url != null) {
                AsyncImage(url, contentDescription = null, contentScale = ContentScale.Crop, modifier = Modifier.fillMaxSize().clip(CircleShape))
            }
        }
        val described = if (status != null) Modifier.semantics { contentDescription = status } else Modifier
        if (bot) {
            Box(
                Modifier
                    .align(Alignment.BottomEnd)
                    .then(described)
                    .size(size * 0.38f)
                    .clip(CircleShape)
                    .background(c.surface)
                    .padding(size * 0.03f)
                    .clip(CircleShape)
                    .background(c.surface3),
                contentAlignment = Alignment.Center,
            ) {
                Icon(Icons.Bot, size = size * 0.24f, color = c.fg)
            }
        } else if (online != null) {
            Box(
                Modifier
                    .align(Alignment.BottomEnd)
                    .then(described)
                    .size(size * 0.28f)
                    .clip(CircleShape)
                    .background(c.surface)
                    .padding(size * 0.04f)
                    .clip(CircleShape)
                    .background(if (online) c.online else c.lineStrong),
            )
        }
    }
}

