package sowiemark.us.schmubble.ui.screens

import sowiemark.us.schmubble.ui.i18n.EnglishTexts
import sowiemark.us.schmubble.ui.i18n.GermanTexts
import sowiemark.us.schmubble.ui.longDate
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertTrue

class DailyCalendarTest {
    @Test
    fun weeksStartOnMonday() {
        // 1 December 2026 is a Tuesday.
        val december = monthWeeks("2026-12")
        assertEquals(listOf(null, "2026-12-01", "2026-12-02"), december.first().take(3))
        assertEquals(5, december.size)
        assertTrue(december.all { it.size == 7 })
        assertEquals(31, december.flatten().filterNotNull().size)
        // 1 November 2026 is a Sunday, 1 June 2026 a Monday.
        assertEquals(6, monthWeeks("2026-11").first().count { it == null })
        assertEquals("2026-06-01", monthWeeks("2026-06").first().first())
    }

    @Test
    fun leapYears() {
        assertEquals("2028-02-29", monthWeeks("2028-02").flatten().filterNotNull().last())
        assertEquals("2027-02-28", monthWeeks("2027-02").flatten().filterNotNull().last())
    }

    @Test
    fun months() {
        assertEquals("2027-01", shiftMonth("2026-12", 1))
        assertEquals("2026-12", shiftMonth("2027-01", -1))
        assertEquals("December 2026", monthTitle(EnglishTexts, "2026-12"))
        assertEquals("März 2027", monthTitle(GermanTexts, "2027-03"))
    }

    @Test
    fun longDates() {
        assertEquals("1. Januar 2027", longDate(GermanTexts, "2027-01-01"))
        assertEquals("24 December 2026", longDate(EnglishTexts, "2026-12-24"))
        assertEquals("1. Januar", longDate(GermanTexts, "2027-01-01", year = false))
        assertEquals("22. November 2026", longDate(GermanTexts, "2026-11-22T23:30:00Z"))
        for (odd in listOf("", "soon", "2026-13-01")) assertEquals(odd, longDate(EnglishTexts, odd))
    }
}
