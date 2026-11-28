package sowiemark.us.schmubble.ui

import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertNull
import kotlin.time.Duration.Companion.hours
import kotlin.time.Instant

class ForfeitWarningTest {
    private val now = Instant.parse("2026-11-28T12:00:00Z")

    @Test
    fun noDeadlineNoWarning() {
        assertNull(forfeitWarning(null, now))
        assertNull(forfeitWarning("not a date", now))
    }

    @Test
    fun warnsOnlyInTheLastDay() {
        assertNull(forfeitWarning("2026-11-30T12:00:00Z", now))
        assertEquals(5.hours, forfeitWarning("2026-11-28T17:00:00Z", now))
    }

    @Test
    fun overdueGamesShowNoTimeLeft() {
        assertEquals(0.hours, forfeitWarning("2026-11-28T11:00:00Z", now))
    }
}
