package sowiemark.us.schmubble.ui.board

import androidx.compose.ui.geometry.CornerRadius
import sowiemark.us.schmubble.game.Cell
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertTrue

class MergedSurfaceTest {
    private val geometry = BoardGeometry(15, 15)
    private val round = CornerRadius(TILE_RADIUS)
    private val square = CornerRadius.Zero

    @Test
    fun keepsALoneTileRound() {
        val piece = mergedPieces(setOf(Cell(2, 3)), geometry).single()
        val o = geometry.origin(Cell(2, 3))
        assertEquals(o.x, piece.left)
        assertEquals(o.y, piece.top)
        assertEquals(BoardGeometry.CELL, piece.width)
        assertEquals(listOf(round, round, round, round), corners(piece))
    }

    @Test
    fun bridgesTheGapBetweenNeighbours() {
        val pieces = mergedPieces(setOf(Cell(0, 0), Cell(0, 1)), geometry).associateBy { it.left < 20f }
        val left = pieces.getValue(true)
        val right = pieces.getValue(false)
        assertEquals(listOf(round, square, square, round), corners(left))
        assertEquals(listOf(square, round, round, square), corners(right))
        assertTrue(left.right > right.left, "the pieces overlap across the gap")
    }

    @Test
    fun squaresTheInnerCornerOfAnL() {
        val cells = listOf(Cell(0, 0), Cell(0, 1), Cell(1, 0))
        val pieces = mergedPieces(cells.toSet(), geometry)
        assertEquals(listOf(square, round, round, square), corners(pieces[1]))
        assertEquals(listOf(square, square, round, round), corners(pieces[2]))
    }

    private fun corners(r: androidx.compose.ui.geometry.RoundRect) =
        listOf(r.topLeftCornerRadius, r.topRightCornerRadius, r.bottomRightCornerRadius, r.bottomLeftCornerRadius)
}
