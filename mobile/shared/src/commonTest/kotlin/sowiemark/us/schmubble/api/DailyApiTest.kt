package sowiemark.us.schmubble.api

import io.ktor.client.HttpClient
import io.ktor.client.engine.mock.MockEngine
import io.ktor.client.engine.mock.respond
import io.ktor.http.HttpHeaders
import io.ktor.http.HttpStatusCode
import io.ktor.http.headersOf
import kotlinx.coroutines.test.runTest
import sowiemark.us.schmubble.ui.i18n.EnglishTexts
import sowiemark.us.schmubble.ui.i18n.GermanTexts
import sowiemark.us.schmubble.ui.screens.challengeTitle
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertNull
import kotlin.test.assertTrue

class DailyApiTest {
    private val api = SchmubbleApi(
        HttpClient(MockEngine { request ->
            val json = headersOf(HttpHeaders.ContentType, "application/json")
            when (request.url.encodedPath) {
                "/api/v1/daily" -> respond(
                    """{"today":"2026-12-02","nextAt":"2026-12-03T00:00:00Z",
                    "challenges":[{"language":"de","date":"2026-12-02","available":true,"event":{"id":"advent-2026","name":{"en":"Advent","de":"Advent"},"day":2,"days":24},"best":{"score":31,"attempts":2,"placements":[],"achievedAt":""}}],
                    "yesterday":[{"language":"de","date":"2026-12-01","available":true,"solutionScore":64}],
                    "streak":{"current":3,"longest":7,"playedToday":true,"freezeAvailable":true,"days":[{"date":"2026-12-01","state":"frozen"},{"date":"2026-12-02","state":"played","icon":"santa-hat","iconPaths":["M12 2v3","M5 9h3"]}]},
                    "events":[{"id":"advent-2026","name":{"en":"Advent","de":"Advent"},"from":"2026-12-01","to":"2026-12-24","skin":"","status":"active","played":2,"total":24,"missed":0,"awarded":false,"justAwarded":false}]}""",
                    HttpStatusCode.OK,
                    json,
                )
                "/api/v1/daily/de/2026-12-02" -> respond(
                    """{"language":"de","date":"2026-12-02","board":{"width":2,"height":1,"layout":["S."],"tiles":[{"row":0,"column":0,"letter":"A","score":1,"isJoker":false}]},
                    "rack":[{"letter":"B","score":3,"isJoker":false}],"revealed":false,"players":0}""",
                    HttpStatusCode.OK,
                    json,
                )
                else -> error("unexpected ${request.url}")
            }
        }),
        "http://server",
    ) { "token" }

    @Test
    fun overview() = runTest {
        val o = api.daily()
        assertEquals(3, o.streak.current)
        assertEquals(true, o.streak.freezeAvailable)
        assertEquals(listOf(StreakDayStates.FROZEN, StreakDayStates.PLAYED), o.streak.days.map { it.state })
        assertEquals(listOf(null, "santa-hat"), o.streak.days.map { it.icon })
        assertEquals(listOf(emptyList(), listOf("M12 2v3", "M5 9h3")), o.streak.days.map { it.iconPaths })
        assertEquals(31, o.challenges.single().best?.score)
        assertEquals(64, o.yesterday.single().solutionScore)
        assertEquals(EventStates.ACTIVE, o.events.single().status)
        val card = o.challenges.single()
        assertEquals("Advent #2", challengeTitle(EnglishTexts, card.date, card.event))
        assertEquals("Challenge vom 2026-12-01", challengeTitle(GermanTexts, "2026-12-01", null))
    }

    @Test
    fun challengeOfToday() = runTest {
        val c = api.dailyChallenge("de", "2026-12-02")
        assertTrue(!c.revealed)
        assertNull(c.solution)
        assertEquals(listOf("S."), c.board.layout)
        assertEquals("B", c.rack.single().letter)
    }
}
