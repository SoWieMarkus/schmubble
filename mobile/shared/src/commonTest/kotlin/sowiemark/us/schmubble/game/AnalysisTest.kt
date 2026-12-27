package sowiemark.us.schmubble.game

import sowiemark.us.schmubble.core.GameMove
import sowiemark.us.schmubble.core.GameView
import sowiemark.us.schmubble.core.MoveRequest
import kotlin.test.Test
import kotlin.test.assertEquals

class AnalysisTest {
    private fun view(state: String = "completed") = GameView(
        language = "de",
        layout = "...\n.S.\n...",
        bag = "",
        state = state,
        current = 0,
        players = emptyList(),
        moves = listOf(
            GameMove(0, 1, MoveRequest.PLACE, "A_1@1_1|B_3@1_2", 8, rack = "A_1|B_3|*_0_*"),
            GameMove(1, 2, MoveRequest.EXCHANGE, "Q_10|X_8", rack = "Q_10|X_8"),
            GameMove(2, 1, MoveRequest.PLACE, "C_0_*@2_1", 4, rack = "*_0_*|D_1"),
            GameMove(3, 2, MoveRequest.PASS, rack = ""),
            GameMove(4, 1, MoveRequest.FORFEIT, rack = "D_1"),
        ),
    )

    @Test
    fun positionHoldsOnlyEarlierTiles() {
        assertEquals("", view().positionAt(0).tiles)
        val third = view().positionAt(2)
        assertEquals("A_1@1_1|B_3@1_2", third.tiles)
        assertEquals("*_0_*|D_1", third.rack)
        assertEquals("A_1@1_1|B_3@1_2|C_0_*@2_1", view().positionAt(3).tiles)
    }

    @Test
    fun onlyRecordedMovesOfFinishedGamesAreAnalyzable() {
        assertEquals(listOf(true, true, true, false, false), view().playedMoves().map { it.analyzable })
        assertEquals(listOf(false), view("in_progress").playedMoves().map { it.analyzable }.distinct())
        assertEquals(2, view().playedMoves()[1].exchanged)
    }

    @Test
    fun tilesBeforeLeavesOutTheMoveItself() {
        val moves = view().playedMoves()
        assertEquals(emptyMap(), moves.tilesBefore(0))
        assertEquals(setOf(Cell(1, 1), Cell(1, 2)), moves.tilesBefore(2).keys)
    }

    @Test
    fun summarizesEveryPlayer() {
        fun best(score: Int) = MoveAnalysis(emptyList(), BestMove(score, emptyList(), emptyMap()))
        val analyses = mapOf(0 to best(8), 1 to MoveAnalysis(emptyList(), null), 2 to best(16))
        val (first, second) = view().playedMoves().summarize(analyses)
        assertEquals(PlayerSummary(1, 12, 24, PlayerSummary.Missed(2, 12)), first)
        assertEquals(50, first.percent)
        assertEquals(PlayerSummary(2, 0, 0, null), second)
        assertEquals(null, second.percent)
    }
}
