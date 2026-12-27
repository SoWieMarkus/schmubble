package sowiemark.us.schmubble.core

import kotlinx.serialization.json.Json
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertNull

class GameModesTest {
    private val boards = listOf(
        BoardPreset("default", "S"),
        BoardPreset("diamond", "S"),
        BoardPreset("blitz", "S", GameModes.BLITZ),
        BoardPreset("marathon", "S", GameModes.MARATHON),
    )

    @Test
    fun classicGamesKeepTheChosenBoard() {
        assertEquals("diamond", boards.boardOf(GameModes.CLASSIC, "diamond")?.name)
        assertEquals("blitz", boards.boardOf(GameModes.BLITZ, "diamond")?.name)
        assertEquals("marathon", boards.boardOf(GameModes.MARATHON, "diamond")?.name)
        assertNull(boards.take(2).boardOf(GameModes.BLITZ, "diamond"))
    }

    @Test
    fun theBoardDecidesTheMode() {
        for (board in boards) assertEquals(board.mode, GameModes.of(board.name))
    }

    @Test
    fun boardsWithoutAModeAreClassic() {
        assertEquals(GameModes.CLASSIC, Json.decodeFromString<BoardPreset>("""{"name":"duel","layout":"S"}""").mode)
    }
}
