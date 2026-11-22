package sowiemark.us.schmubble.game

import sowiemark.us.schmubble.core.Placement
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertTrue

class BoardTest {
    @Test
    fun decodesLayouts() {
        val layout = BoardLayout("4..\n.S#\n123")
        assertEquals(3, layout.rows)
        assertEquals(3, layout.columns)
        assertEquals(Premium.TripleWord, layout.premium(0, 0))
        assertEquals(Premium.Start, layout.premium(1, 1))
        assertEquals(Premium.Hole, layout.premium(1, 2))
        assertEquals(Premium.DoubleWord, layout.premium(2, 2))
        assertEquals(Premium.Hole, layout.premium(5, 5))
    }

    @Test
    fun decodesTilesAndPlacements() {
        assertEquals(listOf(Tile("N", 1), Tile.Joker, Tile("Ä", 6)), Encoding.tiles("N_1|*_0_*|Ä_6"))
        assertTrue(Encoding.tiles("*_0_*").single().isBlankJoker)
        val placed = Encoding.placements("M_3@7_6|T_0_*@6_5")
        assertEquals(Tile("M", 3), placed[Cell(7, 6)])
        assertEquals(Tile("T", 0, isJoker = true), placed[Cell(6, 5)])
    }

    @Test
    fun buildsDrafts() {
        val draft = Draft()
            .place(0, Cell(7, 7), Tile("A", 1))
            .place(1, Cell(7, 8), Tile("B", 0, isJoker = true))
            // Moving tile 0 to another cell frees its old cell.
            .place(0, Cell(7, 6), Tile("A", 1))
        assertEquals(null, draft.at(Cell(7, 7)))
        assertTrue(draft.uses(0) && draft.uses(1))
        assertEquals(
            setOf(Placement(7, 6, "A"), Placement(7, 8, "B", isJoker = true)),
            draft.toPlacements().toSet(),
        )
        assertTrue(draft.remove(Cell(7, 6)).remove(Cell(7, 8)).isEmpty)
    }
}
