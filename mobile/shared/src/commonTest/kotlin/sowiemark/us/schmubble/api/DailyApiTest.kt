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
import sowiemark.us.schmubble.ui.screens.calendarDayLabel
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
                "/api/v1/daily/calendar" -> respond(
                    """{"month":"${request.url.parameters["month"]}","first":"2026-11-28","days":[
                    {"language":"de","date":"2026-12-01","available":true,"best":{"score":64,"attempts":1,"placements":[],"achievedAt":""},"solutionScore":64,"xpEarned":50},
                    {"language":"de","date":"2026-12-02","available":true,"best":{"score":38,"attempts":1,"placements":[],"achievedAt":""},"solutionScore":64},
                    {"language":"de","date":"2026-12-03","available":true,"solutionScore":64},
                    {"language":"de","date":"2026-12-04","available":true,"best":{"score":41,"attempts":1,"placements":[],"achievedAt":""}}]}""",
                    HttpStatusCode.OK,
                    json,
                )
                "/api/v1/daily/de/2026-12-02" -> respond(
                    """{"language":"de","date":"2026-12-02","board":{"width":2,"height":1,"layout":["S."],"tiles":[{"row":0,"column":0,"letter":"A","score":1,"isJoker":false}]},
                    "rack":[{"letter":"B","score":3,"isJoker":false}],"revealed":false,"players":0}""",
                    HttpStatusCode.OK,
                    json,
                )
                "/api/v1/daily/de/2026-12-01", "/api/v1/daily/en/2026-12-01" -> respond(
                    // The German one comes from an older server.
                    """{"language":"de","date":"2026-12-01","board":{"width":1,"height":1,"layout":["S"]},"rack":[],"revealed":true,"players":8,
                    "result":{"rank":1,"betterThan":0${if ("/en/" in request.url.encodedPath) ",\"foundBest\":12" else ""}}}""",
                    HttpStatusCode.OK,
                    json,
                )
                "/api/v1/daily/de/2026-12-01/friends" -> respond(
                    """{"items":[
                    {"rank":1,"user":{"id":2,"username":"anna","displayName":"Anna"},"score":45,"achievedAt":"","me":false,"words":["ZAREN","AB"],
                    "placements":[{"row":7,"column":8,"letter":"Z","score":3,"isJoker":false}]},
                    {"rank":2,"user":{"id":1,"username":"me","displayName":"Me"},"score":38,"achievedAt":"","me":true}]}""",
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
        assertEquals("1. Dezember 2026", challengeTitle(GermanTexts, "2026-12-01", null))
    }

    @Test
    fun calendar() = runTest {
        val c = api.dailyCalendar("2026-12")
        assertEquals("2026-12", c.month)
        assertEquals("2026-11-28", c.first)
        // The best move of today is a secret, so it is never found yet.
        assertEquals(listOf(true, false, false, false), c.days.map { it.foundBest })
        assertEquals(
            listOf(
                "1 December 2026: 64 / 64 pts · Best move found!",
                "2 December 2026: 38 / 64 pts",
                "3 December 2026: Not played",
                "4 December 2026: Your best: 41 pts",
            ),
            c.days.map { calendarDayLabel(EnglishTexts, it) },
        )
    }

    @Test
    fun howManyFoundTheBestMove() = runTest {
        assertEquals(12, api.dailyChallenge("en", "2026-12-01").result?.foundBest)
        assertNull(api.dailyChallenge("de", "2026-12-01").result?.foundBest)
    }

    @Test
    fun friendsWithTheirWords() = runTest {
        val (anna, me) = api.dailyFriends("de", "2026-12-01")
        assertEquals(listOf("ZAREN", "AB"), anna.words)
        assertEquals(8, anna.placements.single().column)
        // Servers before the words only send the score.
        assertTrue(me.me)
        assertEquals(emptyList(), me.words)
        assertEquals(emptyList(), me.placements)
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
