package sowiemark.us.schmubble.ui.board

import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import kotlin.test.Test
import kotlin.test.assertEquals

class BadgePositionTest {
    private val badge = Size(20f, 20f)
    private val viewport = Size(300f, 300f)

    @Test
    fun sitsOnTheTopRightCorner() {
        assertEquals(Offset(130f, 90f), badgePosition(Offset(100f, 100f), Offset(140f, 140f), badge, viewport, 4f))
    }

    @Test
    fun movesLeftAtTheRightEdge() {
        assertEquals(Offset(250f, 90f), badgePosition(Offset(260f, 100f), Offset(300f, 140f), badge, viewport, 4f))
    }

    @Test
    fun movesDownAtTheTopEdge() {
        assertEquals(Offset(130f, 30f), badgePosition(Offset(100f, 0f), Offset(140f, 40f), badge, viewport, 4f))
    }

    @Test
    fun staysInsideWhenTheTileIsOffScreen() {
        assertEquals(Offset(276f, 4f), badgePosition(Offset(400f, -100f), Offset(440f, -60f), badge, viewport, 4f))
    }
}
