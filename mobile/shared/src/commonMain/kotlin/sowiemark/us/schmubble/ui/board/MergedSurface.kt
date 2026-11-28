package sowiemark.us.schmubble.ui.board

import androidx.compose.foundation.Canvas
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.RoundRect
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.drawscope.scale
import androidx.compose.ui.graphics.drawscope.translate
import androidx.compose.ui.graphics.lerp
import sowiemark.us.schmubble.game.Cell
import sowiemark.us.schmubble.ui.kit.Schmubble

/** Corner radius of a tile in board units, as in TileFace. */
internal const val TILE_RADIUS = BoardGeometry.CELL * 0.14f

/** How far merged pieces overlap, so antialiasing leaves no hairline between them. */
private const val MERGE_OVERLAP = 0.5f

/**
 * Played tiles grown together into one surface, in board units. Every cell
 * reaches into the gap towards a neighbour that belongs to the surface, a
 * little past its middle so the pieces overlap without a seam, and keeps a
 * round corner only where neither neighbour beside that corner belongs to it.
 */
internal fun mergedPieces(cells: Set<Cell>, geometry: BoardGeometry): List<RoundRect> {
    val reach = BoardGeometry.GAP / 2 + MERGE_OVERLAP
    fun corner(a: Boolean, b: Boolean) = if (a || b) CornerRadius.Zero else CornerRadius(TILE_RADIUS)
    return cells.map { cell ->
        val (row, column) = cell
        val top = Cell(row - 1, column) in cells
        val right = Cell(row, column + 1) in cells
        val bottom = Cell(row + 1, column) in cells
        val left = Cell(row, column - 1) in cells
        val o = geometry.origin(cell)
        RoundRect(
            left = o.x - if (left) reach else 0f,
            top = o.y - if (top) reach else 0f,
            right = o.x + BoardGeometry.CELL + if (right) reach else 0f,
            bottom = o.y + BoardGeometry.CELL + if (bottom) reach else 0f,
            topLeftCornerRadius = corner(top, left),
            topRightCornerRadius = corner(top, right),
            bottomRightCornerRadius = corner(bottom, right),
            bottomLeftCornerRadius = corner(bottom, left),
        )
    }
}

/**
 * The wood of the merged tiles: a shadow, the edge below and one face on top,
 * drawn like TileFace but without seams. The letters lie on it as bare tiles.
 */
@Composable
internal fun MergedSurface(cells: Set<Cell>, geometry: BoardGeometry, modifier: Modifier = Modifier) {
    if (cells.isEmpty()) return
    val c = Schmubble.colors
    val path = remember(cells, geometry) {
        Path().apply { mergedPieces(cells, geometry).forEach { addRoundRect(it) } }
    }
    Canvas(modifier.fillMaxSize()) {
        val unit = size.width / geometry.width
        val edge = BoardGeometry.CELL * 0.06f
        scale(unit, unit, pivot = Offset.Zero) {
            translate(top = edge * 1.6f) { drawPath(path, c.shadow.copy(alpha = if (c.dark) 0.45f else 0.22f)) }
            translate(top = edge) { drawPath(path, c.tileEdge) }
            drawPath(path, lerp(c.tileTop, c.tile, 0.5f))
        }
    }
}
