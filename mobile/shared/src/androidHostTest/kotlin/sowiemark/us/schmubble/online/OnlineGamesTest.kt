package sowiemark.us.schmubble.online

import app.cash.sqldelight.driver.jdbc.sqlite.JdbcSqliteDriver
import io.ktor.client.HttpClient
import io.ktor.client.engine.mock.MockEngine
import io.ktor.client.engine.mock.respond
import io.ktor.http.HttpHeaders
import io.ktor.http.HttpStatusCode
import io.ktor.http.content.TextContent
import io.ktor.http.headersOf
import kotlinx.coroutines.test.runTest
import kotlinx.serialization.json.Json
import okio.Path.Companion.toPath
import okio.fakefilesystem.FakeFileSystem
import sowiemark.us.schmubble.account.Account
import sowiemark.us.schmubble.account.SecretStore
import sowiemark.us.schmubble.api.BoardDto
import sowiemark.us.schmubble.api.BoardTileDto
import sowiemark.us.schmubble.api.GameDto
import sowiemark.us.schmubble.api.PlayerDto
import sowiemark.us.schmubble.api.TileDto
import sowiemark.us.schmubble.content.ContentRegistry
import sowiemark.us.schmubble.content.ContentStore
import sowiemark.us.schmubble.content.Languages
import sowiemark.us.schmubble.core.GameCore
import sowiemark.us.schmubble.core.NativeCore
import sowiemark.us.schmubble.core.Placement
import sowiemark.us.schmubble.db.SchmubbleDatabase
import sowiemark.us.schmubble.game.Tile
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertIs
import kotlin.test.assertTrue

class OnlineGamesTest {
    private class NoNative : NativeCore {
        override fun coreVersion() = 1L
        override fun boardPresets() = "[]"
        override fun loadLanguage(meta: ByteArray, dictionary: ByteArray) = error("not used")
        override fun isLoaded(dictionaryId: String) = false
        override fun unloadLanguage(dictionaryId: String) {}
        override fun preview(dictionaryId: String, request: String) = error("no local dictionary")
        override fun solve(dictionaryId: String, request: String) = error("not used")
        override fun newGame(dictionaryId: String, request: String) = error("not used")
        override fun play(dictionaryId: String, state: String, move: String) = error("not used")
        override fun previewMove(dictionaryId: String, state: String, placements: String) = error("not used")
        override fun botMove(dictionaryId: String, state: String, seed: Long) = ""
        override fun assist(dictionaryId: String, state: String) = """{"hasMove":false,"bestScore":0}"""
    }

    private val database = SchmubbleDatabase(JdbcSqliteDriver(JdbcSqliteDriver.IN_MEMORY).also { SchmubbleDatabase.Schema.create(it) })
    private val bodies = mutableListOf<Pair<String, String>>()
    private val client = HttpClient(MockEngine { request ->
        bodies += request.url.encodedPath to ((request.body as? TextContent)?.text ?: "")
        val json = headersOf(HttpHeaders.ContentType, "application/json")
        when (request.url.encodedPath) {
            "/api/v1/games/7/emote" -> respond("", HttpStatusCode.NoContent)
            "/api/v1/games/7/preview" -> respond("""{"valid":true,"score":12,"words":[{"word":"QI","score":12}]}""", HttpStatusCode.OK, json)
            "/api/v1/games/7/moves" -> respond(
                """{"status":422,"code":"invalid_word","detail":"word QX is not in the dictionary"}""",
                HttpStatusCode.UnprocessableEntity,
                json,
            )
            else -> error("unexpected ${request.url}")
        }
    })
    private val secrets = object : SecretStore {
        override fun read(key: String) = "token"
        override fun write(key: String, value: String?) {}
    }
    private val core = GameCore(NoNative())
    private val registry = ContentRegistry(database, ContentStore(FakeFileSystem(), "/c".toPath()), { error("no bundle") }, 1)
    private val games = OnlineGames(Account(database, secrets, client, "http://server"), Languages(registry, core), core)

    private val game = GameDto(
        id = 7,
        language = "en",
        dictionaryId = "unknown",
        state = "in_progress",
        version = 3,
        players = emptyList(),
        currentPlayerId = 1,
        myPlayerId = 1,
        board = BoardDto(3, 2, listOf("..S", "#.."), listOf(BoardTileDto(0, 2, "Q", 10), BoardTileDto(1, 2, "E", 0, isJoker = true))),
        rack = listOf(TileDto("I", 1), TileDto("", 0, isJoker = true)),
    )

    @Test
    fun encodesThePositionForTheCore() {
        val position = OnlineGames.position(game)
        assertEquals("..S\n#..", position.board)
        assertEquals("Q_10@0_2|E_0_*@1_2", position.tiles)
        assertEquals("I_1|*_0_*", position.rack)
        assertEquals(listOf(Tile("I", 1), Tile.Joker), OnlineGames.rack(game.rack))
    }

    @Test
    fun previewsOnTheServerWithoutTheDictionaryOfTheGame() = runTest {
        val preview = games.preview(game, listOf(Placement(0, 1, "I")))
        assertEquals(12, preview.score)
        assertTrue(preview.valid)
        val body = Json.parseToJsonElement(bodies.single().second).toString()
        assertEquals("""{"placements":[{"row":0,"column":1,"letter":"I","isJoker":false}]}""", body)
    }

    @Test
    fun rejectedMovesCarryTheCode() = runTest {
        val result = assertIs<OnlineMoveResult.Rejected>(games.place(game, listOf(Placement(0, 1, "X"))))
        assertEquals("invalid_word", result.error.code)
        assertEquals("""{"type":"place","placements":[{"row":0,"column":1,"letter":"X","isJoker":false}]}""", bodies.single().second)
    }

    @Test
    fun parsesRealtimeEvents() {
        val event = Json.decodeFromString(RealtimeEvent.serializer(), """{"type":"game.move","data":{"gameId":7,"version":4,"actorPlayerId":2}}""")
        assertTrue(event.isGame)
        assertEquals(7, event.gameId)
        assertEquals(4, event.version)
        val presence = Json.decodeFromString(RealtimeEvent.serializer(), """{"type":"presence","data":{"userId":3,"online":true}}""")
        assertEquals(false, presence.isGame)
        assertEquals(null, presence.gameId)
        assertEquals(RealtimeEvent.PRESENCE, presence.type)
        assertEquals(3, presence.userId)
        assertEquals(true, presence.online)
    }

    @Test
    fun emotes() = runTest {
        val event = Json.decodeFromString(RealtimeEvent.serializer(), """{"type":"emote","data":{"gameId":7,"playerId":2,"emote":"fire"}}""")
        assertEquals(RealtimeEvent.EMOTE, event.type)
        // Emotes change nothing in the game, it must not be loaded again.
        assertEquals(false, event.isGame)
        assertEquals(7, event.gameId)
        assertEquals(2, event.playerId)
        assertEquals("🔥", Emotes.emoji(event.emote!!))
        assertEquals(null, Emotes.emoji("banana"))
        assertEquals(
            listOf("clown", "skull", "party", "smirk", "fire", "hourglass", "mindblown", "muscle", "hearteyes"),
            Emotes.all.map { it.first },
        )

        games.emote(7, "party")
        assertEquals("/api/v1/games/7/emote" to """{"emote":"party"}""", bodies.single())
    }

    @Test
    fun presenceOfPlayers() {
        val players = Json { ignoreUnknownKeys = true }.decodeFromString<List<PlayerDto>>(
            """[{"id":1,"seat":0,"user":{"id":2,"username":"me","displayName":"Me"},"online":true},
               {"id":2,"seat":1,"user":{"id":3,"username":"anna","displayName":"Anna"},"online":false},
               {"id":3,"seat":2,"bot":"easy","botId":"pip"},
               {"id":4,"seat":3,"user":{"id":4,"username":"ben","displayName":"Ben"},"inviteStatus":"declined"}]""",
        )
        assertEquals(null, players[2].online)
        val g = game.copy(players = players, myPlayerId = 1)
        assertEquals(listOf(false, true, true, false), players.map { g.showsPresence(it) })
        assertEquals(false, g.copy(state = "completed").showsPresence(players[1]))

        val patched = g.withPresence(3, true)
        assertEquals(true, patched.players[1].online)
        assertEquals(players[2], patched.players[2])
        assertTrue(g.withPresence(3, false) === g)
        assertTrue(g.withPresence(99, true) === g)
    }
}
