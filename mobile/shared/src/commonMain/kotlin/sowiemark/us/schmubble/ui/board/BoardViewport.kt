package sowiemark.us.schmubble.ui.board

import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.VectorConverter
import androidx.compose.animation.core.exponentialDecay
import androidx.compose.runtime.Stable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.unit.Velocity
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.launch
import sowiemark.us.schmubble.game.Cell
import sowiemark.us.schmubble.ui.kit.Motion
import kotlin.math.abs
import kotlin.math.floor
import kotlin.math.min

/**
 * The geometry of a board in board units, the same as on the website
 * (website/src/game/geometry.ts): cells of 44 with gaps of 2 and a padding
 * of 4 around them. One unit is one dp before zooming.
 */
data class BoardGeometry(val rows: Int, val columns: Int) {
    val width: Float get() = PADDING * 2 + columns * CELL + (columns - 1) * GAP
    val height: Float get() = PADDING * 2 + rows * CELL + (rows - 1) * GAP

    /** The top left corner of a cell. */
    fun origin(cell: Cell): Offset = Offset(PADDING + cell.column * STEP, PADDING + cell.row * STEP)

    fun center(cell: Cell): Offset = origin(cell) + Offset(CELL / 2, CELL / 2)

    /** The cell under a point, the gaps count to the nearest cell; null outside the board. */
    fun cellAt(point: Offset): Cell? {
        val column = floor((point.x - PADDING + GAP / 2) / STEP).toInt()
        val row = floor((point.y - PADDING + GAP / 2) / STEP).toInt()
        if (row !in 0 until rows || column !in 0 until columns) return null
        return Cell(row, column)
    }

    companion object {
        const val CELL = 44f
        const val GAP = 2f
        const val PADDING = 4f
        const val STEP = CELL + GAP
    }
}

/**
 * Zoom and pan of the board. The board (in pixels at zoom 1, [content])
 * is scaled by [scale] and moved by [offset] inside the viewport ([size]).
 * There are two zoom levels, like on the website: the whole board ([fit])
 * and [zoomed], where a cell has the same size on every board. Pinch, double tap and placing a tile switch
 * between them; panning stops at the edges.
 */
@Stable
class BoardViewport {
    var size by mutableStateOf(Size.Zero)
        private set
    var content by mutableStateOf(Size.Zero)
        private set
    var scale by mutableFloatStateOf(1f)
        private set
    var offset by mutableStateOf(Offset.Zero)
        private set

    private var fitted = false

    val fit: Float
        get() = if (size.width <= 0f || content.width <= 0f) 1f else min(size.width / content.width, size.height / content.height)

    val zoomedIn: Boolean get() = scale > fit * 1.08f

    /**
     * The zoomed in scale: a cell is [ZOOMED_CELL] dp wide, however large the
     * board is (one board unit is one dp at scale 1). A board that already
     * shows its cells about that large still zooms in a little.
     */
    val zoomed: Float get() = maxOf(ZOOMED_CELL / BoardGeometry.CELL, fit * 1.25f)

    /** Called with the size of the viewport and the board; the first time shows the whole board. */
    fun layout(viewport: Size, board: Size) {
        if (viewport == size && board == content) return
        val relative = if (fitted && fit > 0f) scale / fit else 1f
        size = viewport
        content = board
        if (viewport.width <= 0f || board.width <= 0f) return
        if (!fitted) {
            fitted = true
            set(fit, Offset.Zero)
        } else {
            set(fit * relative, offset)
        }
    }

    /** A point of the viewport in board pixels. */
    fun toBoard(point: Offset): Offset = (point - offset) / scale

    /** A point of the board in viewport pixels. */
    fun toViewport(point: Offset): Offset = point * scale + offset

    /** Keeps the board in view: centered while it is smaller than the viewport, edge to edge otherwise. */
    fun clamp(scale: Float, offset: Offset): Offset {
        val w = content.width * scale
        val h = content.height * scale
        val x = if (w <= size.width) (size.width - w) / 2 else offset.x.coerceIn(size.width - w, 0f)
        val y = if (h <= size.height) (size.height - h) / 2 else offset.y.coerceIn(size.height - h, 0f)
        return Offset(x, y)
    }

    private fun set(scale: Float, offset: Offset) {
        this.scale = scale
        this.offset = clamp(scale, offset)
    }

    /**
     * Moves the board with a finger; it stops at its edges, without springing
     * back. The whole board already lies in view, so it stays put then.
     */
    fun pan(delta: Offset) {
        if (!zoomedIn) return
        offset = clamp(scale, offset + delta)
    }

    /** Flings on after a pan with [velocity], stopping at the edges. */
    suspend fun settle(velocity: Velocity = Velocity.Zero) = coroutineScope {
        if (abs(velocity.x) + abs(velocity.y) > 300f && zoomedIn) {
            val animatable = Animatable(offset, Offset.VectorConverter)
            animatable.animateDecay(Offset(velocity.x, velocity.y), exponentialDecay(frictionMultiplier = 1.6f)) {
                val clamped = clamp(scale, value)
                offset = clamped
                // Against an edge on both axes nothing moves any more.
                if (abs(value.x - clamped.x) > 1f && abs(value.y - clamped.y) > 1f) launch { animatable.stop() }
            }
        }
        if (offset != clamp(scale, offset)) animateTo(scale, offset, focus = null)
    }

    /** Animates to [target] zoom so that the board point [focus] lands in the middle, or keeps the view at [offset]. */
    suspend fun animateTo(target: Float, offset: Offset, focus: Offset?) {
        val endOffset = if (focus != null) Offset(size.width / 2, size.height / 2) - focus * target else offset
        val startScale = scale
        val startOffset = this.offset
        val endClamped = clamp(target, endOffset)
        val progress = Animatable(0f)
        progress.animateTo(1f, Motion.tween(Motion.Normal)) {
            this@BoardViewport.scale = startScale + (target - startScale) * value
            this@BoardViewport.offset = startOffset + (endClamped - startOffset) * value
        }
    }

    /** Double tap: zooms in at [point] of the viewport, or back out to the whole board. */
    suspend fun toggleZoom(point: Offset) {
        if (zoomedIn) {
            animateTo(fit, Offset.Zero, focus = null)
        } else {
            val target = zoomed
            val board = toBoard(point)
            animateTo(target, point - board * target, focus = null)
        }
    }

    /** Zooms in on a board point, like after dropping a tile on the whole board. */
    suspend fun focus(point: Offset) {
        if (!zoomedIn) animateTo(zoomed, Offset.Zero, focus = point)
    }

    suspend fun showAll() = animateTo(fit, Offset.Zero, focus = null)

    /** Moves the view by a screen distance, used to scroll while a tile is dragged near the edge. */
    fun nudge(delta: Offset) {
        offset = clamp(scale, offset + delta)
    }

    companion object {
        /** The width of a cell in dp when zoomed in, about the size of the tiles on the rack. */
        const val ZOOMED_CELL = 40f
    }
}
