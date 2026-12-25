package sowiemark.us.schmubble.account

import kotlin.test.Test
import kotlin.test.assertEquals
import sowiemark.us.schmubble.api.DailyEventDto
import sowiemark.us.schmubble.api.EventNameDto

class EventAwardsTest {
    private fun event(id: String) = DailyEventDto(id, EventNameDto(id), "2026-12-01", "2026-12-24", skin = id)

    @Test
    fun newEventsWaitBehindTheOthers() =
        assertEquals(listOf("a", "b"), EventAwards.waiting(listOf(event("a")), listOf(event("b"))).map { it.id })

    @Test
    fun anEventWaitsOnlyOnce() =
        assertEquals(listOf("a"), EventAwards.waiting(listOf(event("a")), listOf(event("a"))).map { it.id })
}
