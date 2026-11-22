package sowiemark.us.schmubble.game

import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertNull
import kotlin.test.assertTrue

class MoveBuilderTest {
    private val rack = listOf(Tile("H", 2), Tile("A", 1), Tile.Joker)

    @Test
    fun placesSelectedTilesAndMovesTheSelectionOn() {
        val b = MoveBuilder(rack).selectRack(0).tapCell(Cell(7, 7), occupied = false)
        assertEquals(Tile("H", 2), b.draft.at(Cell(7, 7))?.tile)
        assertEquals(1, b.selected)
        val again = b.tapCell(Cell(7, 8), occupied = false)
        assertEquals(Tile("A", 1), again.draft.at(Cell(7, 8))?.tile)
    }

    @Test
    fun ignoresOccupiedCellsAndTakesDraftTilesBack() {
        val b = MoveBuilder(rack).selectRack(0)
        assertEquals(b, b.tapCell(Cell(7, 7), occupied = true))
        val placed = b.tapCell(Cell(7, 7), occupied = false)
        assertTrue(placed.tapCell(Cell(7, 7), occupied = false).draft.isEmpty)
    }

    @Test
    fun asksForTheLetterOfAJoker() {
        val b = MoveBuilder(rack).selectRack(2).tapCell(Cell(7, 7), occupied = false)
        assertEquals(MoveBuilder.PendingJoker(2, Cell(7, 7)), b.pendingJoker)
        assertTrue(b.draft.isEmpty)
        val chosen = b.chooseJoker("E")
        assertNull(chosen.pendingJoker)
        assertEquals(Tile("E", 0, isJoker = true), chosen.draft.at(Cell(7, 7))?.tile)
        assertTrue(b.cancelJoker().draft.isEmpty)
    }

    @Test
    fun recallAndShuffleClearTheDraft() {
        val b = MoveBuilder(rack).selectRack(0).tapCell(Cell(7, 7), occupied = false)
        assertTrue(b.recall().draft.isEmpty)
        val shuffled = b.shuffle(kotlin.random.Random(1))
        assertTrue(shuffled.draft.isEmpty)
        assertEquals(rack.toSet(), shuffled.rack.toSet())
    }
}
