package sowiemark.us.schmubble.ui.board

import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertTrue

class LandingFrameTest {
    private val tolerance = 0.001f

    @Test
    fun startsInvisibleRaisedAndLarger() {
        val f = landingFrame(0f)
        assertEquals(0f, f.alpha, tolerance)
        assertEquals(-0.4f, f.drop, tolerance)
        assertEquals(1.3f, f.scale, tolerance)
        assertTrue(f.showBack)
    }

    @Test
    fun restsSkinUpAfterTheDrop() {
        val f = landingFrame(0.4f)
        assertEquals(1f, f.alpha, tolerance)
        assertEquals(0f, f.drop, tolerance)
        assertEquals(1f, f.scale, tolerance)
        assertEquals(180f, f.rotation, tolerance)
        assertTrue(f.showBack)
    }

    @Test
    fun isLargestHalfwayThroughTheTurn() {
        val f = landingFrame(LANDING_EDGE)
        assertEquals(90f, f.rotation, 0.01f)
        assertEquals(1.12f, f.scale, tolerance)
    }

    @Test
    fun turnsWithoutStoppingOnTheEdge() {
        val before = landingFrame(LANDING_EDGE - 0.02f).rotation
        val after = landingFrame(LANDING_EDGE + 0.02f).rotation
        // Symmetric and fastest on the edge: as many degrees before as after.
        assertEquals(before - 90f, 90f - after, 0.01f)
        assertTrue(before - after > 10f)
    }

    @Test
    fun keepsTurningUntilTheEnd() {
        val steps = (55..100).map { landingFrame(it / 100f).rotation }
        assertTrue(steps.zipWithNext().all { (a, b) -> b < a })
    }

    @Test
    fun endsOnTheLetterAtRest() {
        val f = landingFrame(1f)
        assertEquals(0f, f.drop, tolerance)
        assertEquals(1f, f.scale, tolerance)
        assertEquals(0f, f.rotation, tolerance)
        assertEquals(1f, f.alpha, tolerance)
        assertFalse(f.showBack)
    }
}
