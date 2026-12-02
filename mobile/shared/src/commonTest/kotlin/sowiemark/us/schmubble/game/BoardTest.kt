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

    @Test
    fun findsTilesThatArrived() {
        val a = Tile("A", 1)
        val b = Tile("B", 3)
        val one = Draft().place(0, Cell(7, 7), a)
        assertEquals(setOf(Cell(7, 7)), one.arrivalsSince(Draft()))
        val two = one.place(1, Cell(7, 8), b)
        assertEquals(setOf(Cell(7, 8)), two.arrivalsSince(one))
        // Moving or swapping is no arrival.
        val moved = Draft(listOf(DraftTile(0, Cell(8, 7), a), DraftTile(1, Cell(7, 8), b)))
        assertEquals(emptySet(), moved.arrivalsSince(two))
        val swapped = Draft(listOf(DraftTile(0, Cell(7, 8), a), DraftTile(1, Cell(7, 7), b)))
        assertEquals(emptySet(), swapped.arrivalsSince(two))
        // Taking one back leaves the other quiet.
        assertEquals(emptySet(), two.remove(Cell(7, 7)).arrivalsSince(two))
        // A second tile with the same letter is new.
        val twin = two.place(2, Cell(7, 9), a)
        assertEquals(setOf(Cell(7, 9)), twin.arrivalsSince(two))
        // A joker with its letter chosen arrives.
        val joker = two.place(3, Cell(6, 7), Tile("Q", 0, isJoker = true))
        assertEquals(setOf(Cell(6, 7)), joker.arrivalsSince(two))
    }

    @Test
    fun swapsAreFoundBothWays() {
        val a = Tile("A", 1)
        val b = Tile("B", 3)
        val two = Draft().place(0, Cell(7, 7), a).place(1, Cell(7, 8), b)
        val swapped = two.moveDraftSwap(Cell(7, 7), Cell(7, 8))
        assertEquals(mapOf(Cell(7, 8) to Cell(7, 7), Cell(7, 7) to Cell(7, 8)), swapped.swapsSince(two))
        // A move to an empty cell is no swap.
        val moved = Draft(listOf(DraftTile(0, Cell(8, 7), a), DraftTile(1, Cell(7, 8), b)))
        assertEquals(emptyMap(), moved.swapsSince(two))
        assertEquals(emptyMap(), two.swapsSince(two))
    }

    private fun Draft.moveDraftSwap(from: Cell, to: Cell): Draft =
        Draft(tiles.map { if (it.cell == from) it.copy(cell = to) else if (it.cell == to) it.copy(cell = from) else it })
}
