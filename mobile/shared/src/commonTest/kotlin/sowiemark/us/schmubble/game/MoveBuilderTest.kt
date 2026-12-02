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
    fun laysOutPlacementsWithTheTilesOfTheRack() {
        val placements = listOf(
            sowiemark.us.schmubble.core.Placement(7, 7, "h"),
            sowiemark.us.schmubble.core.Placement(7, 8, "E", isJoker = true),
        )
        val b = MoveBuilder(rack).withPlacements(placements)!!
        assertEquals(Tile("H", 2), b.draft.at(Cell(7, 7))?.tile)
        assertEquals(Tile("E", 0, isJoker = true), b.draft.at(Cell(7, 8))?.tile)
        assertEquals(listOf(1), b.free)
        assertNull(MoveBuilder(rack).withPlacements(listOf(sowiemark.us.schmubble.core.Placement(7, 7, "Z"))))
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

    private val five = listOf(Tile("A", 1), Tile("B", 3), Tile("C", 3), Tile("D", 2), Tile("E", 1))

    private fun MoveBuilder.letters() = rack.joinToString("") { it.letter }

    private fun MoveBuilder.freeLetters() = free.joinToString("") { rack[it].letter }

    @Test
    fun dropsTilesOnCellsAndReplacesDraftTiles() {
        val b = MoveBuilder(five).placeAt(1, Cell(7, 7), occupied = false)
        assertEquals("B", b.draft.at(Cell(7, 7))?.tile?.letter)
        assertEquals(b, b.placeAt(2, Cell(3, 3), occupied = true))
        // Dropping another tile on the draft tile sends the first one back.
        val replaced = b.placeAt(2, Cell(7, 7), occupied = false)
        assertEquals("C", replaced.draft.at(Cell(7, 7))?.tile?.letter)
        assertEquals(1, replaced.draft.tiles.size)
        assertTrue(1 in replaced.free)
    }

    @Test
    fun dropsAJokerAndAsksForItsLetter() {
        val b = MoveBuilder(rack).placeAt(2, Cell(7, 7), occupied = false)
        assertEquals(MoveBuilder.PendingJoker(2, Cell(7, 7)), b.pendingJoker)
        assertEquals("E", b.chooseJoker("E").draft.at(Cell(7, 7))?.tile?.letter)
    }

    @Test
    fun movesDraftTilesAndSwapsThem() {
        val b = MoveBuilder(five).placeAt(0, Cell(7, 7), false).placeAt(1, Cell(7, 8), false)
        val moved = b.moveDraft(Cell(7, 7), Cell(8, 7), occupied = false)
        assertNull(moved.draft.at(Cell(7, 7)))
        assertEquals("A", moved.draft.at(Cell(8, 7))?.tile?.letter)
        assertEquals(b, b.moveDraft(Cell(7, 7), Cell(0, 0), occupied = true))
        val swapped = b.moveDraft(Cell(7, 7), Cell(7, 8), occupied = false)
        assertEquals("B", swapped.draft.at(Cell(7, 7))?.tile?.letter)
        assertEquals("A", swapped.draft.at(Cell(7, 8))?.tile?.letter)
    }

    @Test
    fun returnsDraftTilesToAPlaceInTheRack() {
        val b = MoveBuilder(five).placeAt(4, Cell(7, 7), false)
        assertEquals("ABCD", b.freeLetters())
        assertEquals("ABCDE", b.returnToRack(Cell(7, 7)).freeLetters())
        val first = b.returnToRack(Cell(7, 7), at = 0)
        assertEquals("EABCD", first.freeLetters())
        assertTrue(first.draft.isEmpty)
        assertEquals("ABECD", b.returnToRack(Cell(7, 7), at = 2).freeLetters())
    }

    @Test
    fun reordersTheRackAndKeepsTheDraftOnItsTiles() {
        val b = MoveBuilder(five).placeAt(2, Cell(7, 7), false)
        // Move A behind D, counted among the free tiles A B D E.
        val moved = b.moveTo(0, 2)
        assertEquals("BDAE", moved.freeLetters())
        assertEquals("C", moved.draft.at(Cell(7, 7))?.let { moved.rack[it.rackIndex].letter })
        assertEquals("BDAE", b.moveTo(0, 2).freeLetters())
        assertEquals("ABDE", b.moveTo(4, 9).moveTo(4, 9).freeLetters())
        assertEquals("EABD", b.moveTo(4, 0).freeLetters())
        val reordered = MoveBuilder(five).reorder(4, 0)
        assertEquals("EABCD", reordered.letters())
        assertEquals(listOf(4, 0, 1, 2, 3), reordered.ids)
    }

    @Test
    fun recallKeepsTheRackOrder() {
        val b = MoveBuilder(five).moveTo(0, 4).placeAt(1, Cell(7, 7), false).placeAt(3, Cell(7, 8), false)
        assertEquals("BCDEA", b.recall().letters())
        assertTrue(b.recall().draft.isEmpty)
    }

    @Test
    fun refillKeepsTheTilesThatStayedAndAddsDrawnOnes() {
        // ABCDE arranged as EABCD; B and D go on the board.
        val b = MoveBuilder(five).reorder(4, 0).placeAt(2, Cell(7, 7), false).placeAt(4, Cell(7, 8), false)
        // The server sends its own order, with F and another A drawn.
        val next = b.refill(listOf(Tile("A", 1), Tile("C", 3), Tile("A", 1), Tile("E", 1), Tile("F", 4)))
        assertEquals("EACAF", next.letters())
        assertEquals(listOf(4, 0, 2, 5, 6), next.ids)
        assertEquals(setOf(5, 6), next.drawn)
        assertTrue(next.draft.isEmpty)
    }

    @Test
    fun refillWithTheSameRackDrawsNothing() {
        val b = MoveBuilder(five).reorder(4, 0)
        val next = b.refill(five)
        assertEquals("EABCD", next.letters())
        assertEquals(b.ids, next.ids)
        assertTrue(next.drawn.isEmpty())
    }
}
