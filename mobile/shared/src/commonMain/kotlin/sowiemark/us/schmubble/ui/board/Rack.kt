package sowiemark.us.schmubble.ui.board

import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.animateDpAsState
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.spring
import androidx.compose.foundation.border
import androidx.compose.foundation.gestures.awaitEachGesture
import androidx.compose.foundation.gestures.awaitFirstDown
import androidx.compose.foundation.gestures.awaitTouchSlopOrCancellation
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.Stable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.input.pointer.PointerType
import androidx.compose.ui.input.pointer.changedToUpIgnoreConsumed
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.layout.LayoutCoordinates
import androidx.compose.ui.layout.onGloballyPositioned
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.min
import sowiemark.us.schmubble.game.MoveBuilder
import sowiemark.us.schmubble.ui.kit.Motion
import sowiemark.us.schmubble.ui.kit.Schmubble
import sowiemark.us.schmubble.ui.kit.TileFace
import kotlinx.coroutines.delay
import kotlin.math.floor

/** Where the rack lies, to find the gap a dragged tile would drop into. */
@Stable
class RackState {
    internal var coordinates: LayoutCoordinates? = null
    internal var step = 0f
    internal var tile = 0f
    internal var width = 0f
    internal var count = 0

    /** The tile size on screen, for the dragged tile. */
    var tileSize: Dp = 48.dp
        internal set

    /** The position among the free tiles under a point of the window, null when it is not over the rack. */
    fun positionAt(window: Offset): Int? {
        val coordinates = coordinates?.takeIf { it.isAttached } ?: return null
        val local = coordinates.windowToLocal(window)
        val height = coordinates.size.height
        if (local.y < -tile * 0.9f || local.y > height + tile * 0.6f || local.x < 0 || local.x > width) return null
        // Measured as if the gap were open already, so it does not jump.
        val slots = count + 1
        val start = (width - (slots * step - (step - tile))) / 2
        return floor((local.x - start) / step).toInt().coerceIn(0, count)
    }
}

/**
 * The rack: tap a tile to select it, drag it onto the board or to another
 * place in the rack. Tiles move aside for a dragged tile and slide to their
 * new places after a shuffle.
 */
@Composable
fun Rack(
    builder: MoveBuilder,
    state: RackState,
    drag: DragController,
    modifier: Modifier = Modifier,
    enabled: Boolean = true,
    onTap: (Int) -> Unit = {},
) {
    val density = LocalDensity.current
    BoxWithConstraints(modifier.fillMaxWidth()) {
        val gap = 6.dp
        val tile = min(54.dp, (maxWidth - gap * 6) / 7)
        val dragged = (drag.item?.source as? DragSource.Rack)?.index
        val shown = builder.free.filter { it != dragged }
        val opening = (drag.target as? DropTarget.Rack)?.position
        val slots = shown.size + if (opening != null) 1 else 0
        val total = tile * slots + gap * (slots - 1).coerceAtLeast(0)
        val start = (maxWidth - total) / 2
        state.step = with(density) { (tile + gap).toPx() }
        state.tile = with(density) { tile.toPx() }
        state.width = with(density) { maxWidth.toPx() }
        state.count = shown.size
        state.tileSize = tile

        // Drawn tiles rise once: one put on the board and taken back pops in
        // like any other.
        val rose = remember { mutableSetOf<Int>() }
        val drawnOrder = builder.free.map { builder.ids[it] }.filter { it in builder.drawn }
        Box(
            Modifier
                .fillMaxWidth()
                .height(tile + 12.dp)
                .onGloballyPositioned { state.coordinates = it },
        ) {
            // The dragged tile stays composed, hidden, so its gesture goes on.
            for (index in builder.free) {
                val position = shown.indexOf(index)
                val slot = position + if (opening != null && position >= opening) 1 else 0
                val id = builder.ids[index]
                key(id) {
                    val rise = remember { if (id in builder.drawn && rose.add(id)) drawnOrder.indexOf(id) else -1 }
                    RackTile(
                        builder = builder,
                        index = index,
                        rise = rise,
                        x = if (position < 0) null else start + (tile + gap) * slot,
                        size = tile,
                        selected = builder.selected == index,
                        enabled = enabled,
                        drag = drag,
                        onTap = onTap,
                    )
                }
            }
        }
    }
}

@Composable
private fun RackTile(
    builder: MoveBuilder,
    index: Int,
    /** Its place among the tiles just drawn from the bag, -1 for any other tile. */
    rise: Int,
    /** Null while the tile is dragged. */
    x: Dp?,
    size: Dp,
    selected: Boolean,
    enabled: Boolean,
    drag: DragController,
    onTap: (Int) -> Unit,
) {
    val c = Schmubble.colors
    val tile = builder.rack[index]
    val currentIndex by rememberUpdatedState(index)
    val currentTile by rememberUpdatedState(tile)
    val currentEnabled by rememberUpdatedState(enabled)
    val lastX = remember { mutableStateOf(x ?: 0.dp) }
    if (x != null) lastX.value = x
    // A dropped tile is already where the finger left it, so it starts at its
    // new place instead of sliding there from where it was picked up.
    val track = remember { DropTrack() }
    if (x == null) track.hidden = true else if (track.hidden) {
        track.hidden = false
        track.drops++
    }
    val animatedX = key(track.drops) { animateDpAsState(lastX.value, Motion.bouncy(), label = "rackX").value }
    val lift by animateFloatAsState(if (selected) 1f else 0f, Motion.bouncy(), label = "lift")
    // A tile drawn from the bag rises from below one after another; any
    // other tile that appears pops in.
    val appear = remember { Animatable(if (rise >= 0) 1f else 0.6f) }
    val risen = remember { Animatable(if (rise >= 0) 0f else 1f) }
    LaunchedEffect(Unit) {
        if (rise >= 0) {
            delay(DRAW_DELAY_MS + DRAW_STAGGER_MS * rise)
            risen.animateTo(1f, spring(dampingRatio = 0.55f, stiffness = Spring.StiffnessLow))
        } else {
            appear.animateTo(1f, Motion.bouncy())
        }
    }
    val place = remember { arrayOfNulls<LayoutCoordinates>(1) }

    Box(
        Modifier
            .offset(x = animatedX, y = 6.dp)
            .size(size)
            .graphicsLayer {
                alpha = if (x == null) 0f else 1f
                val r = risen.value
                translationY = -lift * size.toPx() * 0.18f + (1f - r) * size.toPx() * 0.8f
                rotationZ = (1f - r) * -8f
                val scale = appear.value * (0.7f + 0.3f * r)
                scaleX = scale
                scaleY = scale
                if (x != null) alpha = (r * 2f).coerceIn(0f, 1f)
            }
            .onGloballyPositioned { place[0] = it }
            .pointerInput(Unit) {
                awaitEachGesture {
                    val down = awaitFirstDown()
                    if (!currentEnabled) return@awaitEachGesture
                    val start = awaitTouchSlopOrCancellation(down.id) { change, _ -> change.consume() }
                    val layout = place[0]
                    if (start == null) {
                        if (currentEvent.changes.any { it.changedToUpIgnoreConsumed() }) onTap(currentIndex)
                        return@awaitEachGesture
                    }
                    if (layout == null || !layout.isAttached) return@awaitEachGesture
                    val center = layout.localToWindow(Offset(layout.size.width / 2f, layout.size.height / 2f))
                    val source = DragSource.Rack(currentIndex)
                    drag.start(
                        DragItem(currentTile, source, touch = down.type == PointerType.Touch),
                        layout.localToWindow(start.position),
                        center,
                    )
                    var released = false
                    try {
                        while (true) {
                            val event = awaitPointerEvent()
                            if (event.changes.count { it.pressed } > 1) {
                                released = true
                                drag.cancel()
                                return@awaitEachGesture
                            }
                            val change = event.changes.firstOrNull { it.id == start.id } ?: break
                            if (!change.pressed) break
                            change.consume()
                            if (layout.isAttached) drag.move(layout.localToWindow(change.position))
                        }
                        released = true
                        drag.end()
                    } finally {
                        // The tile left the rack mid-drag (its composable is gone): it must not stay in the air.
                        if (!released && drag.isDragged(source)) drag.abort()
                    }
                }
            },
    ) {
        TileFace(tile.letter, tile.score, size, joker = tile.isJoker)
        if (selected) Box(Modifier.fillMaxSize().border(2.5.dp, c.primaryInk, RoundedCornerShape(size * 0.14f)))
    }
}

/** Milliseconds before the first drawn tile rises, after the move landed. */
private const val DRAW_DELAY_MS = 150L

/** Milliseconds between drawn tiles. */
private const val DRAW_STAGGER_MS = 80L

/** Whether a rack tile was in the air, and how often it was dropped since. */
private class DropTrack {
    var hidden = false
    var drops = 0
}
