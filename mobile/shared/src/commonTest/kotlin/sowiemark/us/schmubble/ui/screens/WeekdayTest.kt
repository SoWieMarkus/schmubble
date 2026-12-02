package sowiemark.us.schmubble.ui.screens

import kotlin.test.Test
import kotlin.test.assertEquals

class WeekdayTest {
    @Test
    fun mondayIsZero() {
        assertEquals(0, weekdayIndex("2026-11-30"))
        assertEquals(2, weekdayIndex("2026-12-02"))
        assertEquals(6, weekdayIndex("2026-12-06"))
        // January and February count to the year before.
        assertEquals(4, weekdayIndex("2027-01-01"))
        assertEquals(3, weekdayIndex("2024-02-29"))
    }
}
