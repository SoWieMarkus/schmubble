package sowiemark.us.schmubble.ui.board

import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.VectorConverter
import androidx.compose.runtime.Stable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.geometry.Offset
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Job
import kotlinx.coroutines.launch
import sowiemark.us.schmubble.game.Cell
import sowiemark.us.schmubble.game.Tile
import sowiemark.us.schmubble.ui.kit.Motion

/** Where a dragged tile comes from. */
sealed interface DragSource {
    data class Rack(val index: Int) : DragSource
    data class Board(val cell: Cell) : DragSource
}

/** Where a dragged tile would land. */
sealed interface DropTarget {
    data class Board(val cell: Cell) : DropTarget

    /** A position among the free rack tiles. */
    data class Rack(val position: Int) : DropTarget
}

data class DragItem(val tile: Tile, val source: DragSource, val touch: Boolean)

/**
 * The tile being dragged, shared by the board, the rack and the layer that
 * draws it above both. Positions are in window coordinates.
 */
@Stable
class DragController(private val scope: CoroutineScope) {
    var item by mutableStateOf<DragItem?>(null)
        private set
    var target by mutableStateOf<DropTarget?>(null)
        private set

    /** Where the ghost is drawn; follows the finger, flies back when a drop fails. */
    val position = Animatable(Offset.Zero, Offset.VectorConverter)

    /** Finds the target under a point; set by the game layout. */
    var hitTest: (Offset) -> DropTarget? = { null }

    /** Whether a tile may land there. */
    var accepts: (DragItem, DropTarget) -> Boolean = { _, _ -> true }

    /** Applies a drop; set by the game layout. */
    var onDrop: (DragItem, DropTarget?) -> Boolean = { _, _ -> false }

    /** How far a tile floats above a finger, in pixels; it lands where it is seen. */
    var lift = 0f

    /** Called while dragging, to scroll the board near its edges. */
    var onMove: (Offset) -> Unit = {}

    private var origin = Offset.Zero
    private var flying = false
    private var flight: Job? = null

    val dragging: Boolean get() = item != null

    /** Whether the tile of [source] is in the air; its place stays empty meanwhile. */
    fun isDragged(source: DragSource) = item?.source == source

    fun start(item: DragItem, at: Offset, from: Offset) {
        if (flying) return
        this.item = item
        origin = from
        scope.launch { position.snapTo(at) }
        update(at)
    }

    fun move(to: Offset) {
        if (item == null || flying) return
        scope.launch { position.snapTo(to) }
        update(to)
        onMove(to)
    }

    private fun update(at: Offset) {
        val item = item ?: return
        val hit = hitTest(if (item.touch) at - Offset(0f, lift) else at)
        target = hit?.takeIf { accepts(item, it) }
    }

    /** Ends the drag: drops on the target, or flies back where the tile came from. */
    fun end() {
        val item = item ?: return
        if (flying) return
        val dropped = onDrop(item, target)
        target = null
        if (dropped) {
            this.item = null
            return
        }
        flying = true
        flight = scope.launch {
            position.animateTo(origin, Motion.tween(Motion.Normal))
            this@DragController.item = null
            flying = false
        }
    }

    /**
     * Drops the tile at once, without a drop or a flight back: its source is
     * gone, like when a move of another player sends the draft back to the rack.
     */
    fun abort() {
        flight?.cancel()
        flight = null
        item = null
        target = null
        flying = false
    }

    /** Stops without a drop, like when a second finger starts a pinch. */
    fun cancel() {
        if (item == null || flying) return
        target = null
        flying = true
        flight = scope.launch {
            position.animateTo(origin, Motion.tween(Motion.Fast))
            item = null
            flying = false
        }
    }
}
