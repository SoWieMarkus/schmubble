package sowiemark.us.schmubble.core

import kotlinx.coroutines.test.runTest
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertNull
import kotlin.test.assertTrue

private const val STATE = """{"language":"de","layout":"S","bag":"","state":"in_progress","current":0,""" +
    """"players":[{"id":1,"rack":"A_1","score":0,"turnOrder":0,"active":true,"won":false,"finalAdjustment":0},""" +
    """{"id":2,"bot":"easy","rack":"B_3","score":0,"turnOrder":1,"active":true,"won":false,"finalAdjustment":0}],""" +
    """"moves":[],"futureField":42}"""

class GameCoreTest {
    /** Answers like the Go core does and records what it got. */
    private class FakeNative : NativeCore {
        var lastMove = ""
        var lastState = ""

        override fun coreVersion() = 1L
        override fun boardPresets() = """[{"name":"default","layout":"S"}]"""
        override fun loadLanguage(meta: ByteArray, dictionary: ByteArray) = "dict"
        override fun isLoaded(dictionaryId: String) = true
        override fun unloadLanguage(dictionaryId: String) {}
        override fun preview(dictionaryId: String, request: String) =
            """{"valid":false,"score":0,"words":[],"error":{"code":"invalid_word","word":"XQ"}}"""
        override fun solve(dictionaryId: String, request: String) =
            """[{"placements":[{"row":7,"column":7,"letter":"A","score":1,"isJoker":false}],"score":12,"words":[{"word":"AB","score":12}]}]"""
        override fun newGame(dictionaryId: String, request: String) = STATE
        override fun play(dictionaryId: String, state: String, move: String): String {
            lastState = state
            lastMove = move
            return """{"state":$STATE,"move":{"turn":0,"playerId":1,"type":"pass","payload":"","score":0,"words":[]}}"""
        }
        override fun previewMove(dictionaryId: String, state: String, placements: String) = preview(dictionaryId, placements)
        override fun botMove(dictionaryId: String, state: String, seed: Long) = ""
        override fun assist(dictionaryId: String, state: String) = """{"hasMove":true,"bestScore":42}"""
    }

    private val native = FakeNative()
    private val core = GameCore(native)

    @Test
    fun decodesResults() = runTest {
        assertEquals(1, core.version)
        val preview = core.preview("dict", PreviewRequest(Position("b", "", "r"), emptyList()))
        assertEquals(MoveError("invalid_word", "XQ"), preview.error)
        val moves = core.solve("dict", SolveRequest(Position("b", "", "r")))
        assertEquals(12, moves.single().score)
        assertEquals("AB", moves.single().words.single().word)
    }

    @Test
    fun passesTheStateBackUntouched() = runTest {
        val state = core.newGame("dict", NewGameRequest(seats = listOf(Seat(), Seat(BotLevels.EASY)), seed = 1))
        assertEquals(1L, state.view.currentPlayer?.id)
        assertTrue(state.view.inProgress)

        val result = core.play("dict", state, MoveRequest(playerId = 1, type = MoveRequest.PASS))
        // Fields the app does not model (futureField) must survive the round trip.
        assertEquals(STATE, native.lastState)
        assertTrue("futureField" in result.state.json)
        assertEquals("pass", result.move?.type)
        assertNull(result.error)
        assertEquals("""{"playerId":1,"type":"pass"}""", native.lastMove)
    }

    @Test
    fun decodesTheAssist() = runTest {
        assertEquals(AssistResult(hasMove = true, bestScore = 42), core.assist("dict", GameState(STATE)))
    }

    @Test
    fun noBotMoveWhenAHumanIsOnTurn() = runTest {
        assertNull(core.botMove("dict", GameState(STATE), seed = 1))
    }
}
