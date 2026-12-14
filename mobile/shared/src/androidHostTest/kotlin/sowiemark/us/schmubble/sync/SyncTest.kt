package sowiemark.us.schmubble.sync

import app.cash.sqldelight.driver.jdbc.sqlite.JdbcSqliteDriver
import io.ktor.client.HttpClient
import io.ktor.client.engine.mock.MockEngine
import io.ktor.client.engine.mock.MockRequestHandleScope
import io.ktor.client.engine.mock.respond
import io.ktor.client.request.HttpRequestData
import io.ktor.client.request.HttpResponseData
import io.ktor.http.HttpHeaders
import io.ktor.http.HttpStatusCode
import io.ktor.http.content.TextContent
import io.ktor.http.headersOf
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.cancelAndJoin
import kotlinx.coroutines.launch
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.runTest
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.int
import kotlinx.serialization.json.jsonArray
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import okio.Path.Companion.toPath
import okio.fakefilesystem.FakeFileSystem
import sowiemark.us.schmubble.account.Account
import sowiemark.us.schmubble.account.AccountState
import sowiemark.us.schmubble.account.SecretStore
import sowiemark.us.schmubble.content.ContentRegistry
import sowiemark.us.schmubble.content.ContentStore
import sowiemark.us.schmubble.db.SchmubbleDatabase
import sowiemark.us.schmubble.game.LevelSync
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertIs
import kotlin.test.assertNull
import kotlin.test.assertTrue

class SyncTest {
    private class MemorySecrets : SecretStore {
        val values = mutableMapOf<String, String>()
        override fun read(key: String) = values[key]
        override fun write(key: String, value: String?) {
            if (value == null) values.remove(key) else values[key] = value
        }
    }

    private val database = SchmubbleDatabase(JdbcSqliteDriver(JdbcSqliteDriver.IN_MEMORY).also { SchmubbleDatabase.Schema.create(it) })
    private val play = database.playQueries
    private val secrets = MemorySecrets()
    private val requests = mutableListOf<HttpRequestData>()
    private var handler: MockRequestHandleScope.(HttpRequestData) -> HttpResponseData = { error("unexpected ${it.url}") }
    private val client = HttpClient(MockEngine { request ->
        requests += request
        handler(request)
    })
    private val account = Account(database, secrets, client, "http://server")
    private val levelSync = LevelSync(database)

    private fun MockRequestHandleScope.json(body: String, status: HttpStatusCode = HttpStatusCode.OK) =
        respond(body, status, headersOf(HttpHeaders.ContentType, "application/json"))

    private fun best(score: Int, at: String, attempts: Int = 1, positionId: String = "") =
        """{"score":$score,"medal":"gold","attempts":$attempts,"placements":[{"row":7,"column":7,"letter":"Q","score":10,"isJoker":false}],"achievedAt":"$at","positionId":"$positionId"}"""

    private fun attempt(id: String, level: Long, score: Long, playedAt: Long) {
        val placements = """[{"row":7,"column":7,"letter":"A"}]"""
        play.recordAttempt(id, "de", level, "pos$level", "dict1", placements, score, playedAt)
        play.ensureBest("de", level, score, placements, playedAt, "pos$level")
        play.updateBest(score, playedAt, placements, "de", level)
    }

    private suspend fun login(id: Long = 1) {
        handler = { json("""{"token":"secret-token","expiresAt":"2026-12-01T00:00:00Z","user":{"id":$id,"username":"u$id","displayName":"User $id"}}""") }
        account.login("u$id", "password")
    }

    @Test
    fun pushesAttemptsAndMergesBestsByMaximum() = runTest {
        login()
        // Level 1: 20 points here, the server knows 30 from another device.
        attempt("a1", level = 1, score = 20, playedAt = 1_000)
        // Level 3: this attempt played with a dictionary the server dropped.
        attempt("a2", level = 3, score = 12, playedAt = 2_000)
        requests.clear()
        handler = { request ->
            when (request.url.encodedPath) {
                "/api/v1/levels/sync" -> json(
                    """{"items":[{"id":"a1","status":"accepted","score":20,"xpEarned":40,"best":${best(30, "2026-01-01T00:00:00Z", attempts = 4)}},""" +
                        """{"id":"a2","status":"rejected","code":"dictionary_expired"}]}""",
                )
                "/api/v1/levels/scores" -> if (request.url.parameters["since"] == null) {
                    json("""{"items":[{"language":"de","level":2,"best":${best(50, "2026-02-01T00:00:00Z")},"changedAt":"2026-02-01T00:00:00Z"}],"cursor":"c1","more":true}""")
                } else {
                    json("""{"items":[],"cursor":"c1","more":false}""")
                }
                else -> error("unexpected ${request.url}")
            }
        }

        val report = levelSync.sync(account.api())

        assertEquals(1, report.sent)
        assertEquals(mapOf("dictionary_expired" to 1), report.rejected)
        assertEquals(1, report.received)
        assertEquals(40, report.xp)
        assertEquals(0, levelSync.pendingAttempts())

        val sent = requests.first { it.url.encodedPath == "/api/v1/levels/sync" }
        assertEquals("Bearer secret-token", sent.headers[HttpHeaders.Authorization])
        val body = Json.parseToJsonElement((sent.body as TextContent).text).jsonObject
        val first = body.getValue("attempts").jsonArray[0].jsonObject
        assertEquals("pos1", first.getValue("positionId").jsonPrimitive.content)
        assertEquals("dict1", first.getValue("dictionaryId").jsonPrimitive.content)
        assertEquals("1970-01-01T00:00:01Z", first.getValue("playedAt").jsonPrimitive.content)
        assertEquals(7, first.getValue("placements").jsonArray[0].jsonObject.getValue("row").jsonPrimitive.int)

        val level1 = play.best("de", 1).executeAsOne()
        assertEquals(30, level1.score)
        assertEquals(4, level1.attempts)
        assertTrue("\"Q\"" in level1.placements)
        assertEquals(50, play.best("de", 2).executeAsOne().score)
        // A rejected move keeps its local best: nothing earned gets lost.
        assertEquals(12, play.best("de", 3).executeAsOne().score)

        // The next sync asks only for changes after the cursor.
        requests.clear()
        levelSync.sync(account.api())
        assertEquals("c1", requests.single().url.parameters["since"])
    }

    @Test
    fun equalScoresKeepTheEarlierMove() = runTest {
        login()
        attempt("a1", level = 1, score = 30, playedAt = 1_000)
        handler = { request ->
            when (request.url.encodedPath) {
                "/api/v1/levels/sync" -> json("""{"items":[{"id":"a1","status":"duplicate","score":30}]}""")
                // The same score, but played later on another device.
                else -> json("""{"items":[{"language":"de","level":1,"best":${best(30, "2026-01-01T00:00:00Z", attempts = 2)},"changedAt":"2026-01-01T00:00:00Z"}],"cursor":"c","more":false}""")
            }
        }
        levelSync.sync(account.api())
        val best = play.best("de", 1).executeAsOne()
        assertEquals(1_000, best.played_at)
        assertTrue("\"A\"" in best.placements)
        assertEquals(2, best.attempts)
    }

    @Test
    fun aServerBestOfANewPositionReplacesTheLocalOne() = runTest {
        login()
        // 40 points on the old position of level 1, synced long ago.
        attempt("a1", level = 1, score = 40, playedAt = 1_000)
        play.markSynced(1, "a1")
        handler = {
            json("""{"items":[{"language":"de","level":1,"best":${best(15, "2026-01-01T00:00:00Z", positionId = "pos1-new")},"changedAt":"2026-01-01T00:00:00Z"}],"cursor":"c","more":false}""")
        }
        levelSync.sync(account.api())
        val best = play.best("de", 1).executeAsOne()
        assertEquals(15, best.score)
        assertEquals("pos1-new", best.position_id)
    }

    @Test
    fun progressBelongsToOneAccount() = runTest {
        // Played before the first login: becomes the account's.
        attempt("a1", level = 1, score = 20, playedAt = 1_000)
        levelSync.adopt(1)
        assertEquals(1, levelSync.pendingAttempts())
        levelSync.adopt(1)
        assertEquals(1, levelSync.pendingAttempts())

        // Another account on the same device starts empty.
        levelSync.adopt(2)
        assertEquals(0, levelSync.pendingAttempts())
        assertNull(play.best("de", 1).executeAsOneOrNull())
    }

    @Test
    fun anEndedSessionLogsOut() = runTest {
        login()
        val registry = ContentRegistry(database, ContentStore(FakeFileSystem(), "/c".toPath()), { error("no bundle") }, 1)
        val syncer = Syncer(account, registry, levelSync, client, CoroutineScope(coroutineContext))
        handler = { request ->
            when (request.url.encodedPath) {
                "/api/v1/content/manifest" -> respond("", HttpStatusCode.NotModified)
                else -> json("""{"status":401,"code":"unauthenticated","detail":"you need to log in first"}""", HttpStatusCode.Unauthorized)
            }
        }
        val status = syncer.syncNow()
        assertEquals(SyncProblem.SessionExpired, status.problem)
        assertEquals(AccountState.LoggedOut(expired = true), account.state.value)
        assertNull(secrets.values["session_token"])
    }

    @Test
    fun anUnreachableServerIsOffline() = runTest {
        val registry = ContentRegistry(database, ContentStore(FakeFileSystem(), "/c".toPath()), { error("no bundle") }, 1)
        val syncer = Syncer(account, registry, levelSync, client, CoroutineScope(coroutineContext))
        handler = { throw java.io.IOException("no route to host") }
        val status = syncer.syncNow()
        assertEquals(SyncProblem.Offline, status.problem)
        assertIs<AccountState.LoggedOut>(account.state.value)
    }

    @Test
    fun aCancelledSyncIsNotRunningAnymore() = runTest {
        val registry = ContentRegistry(database, ContentStore(FakeFileSystem(), "/c".toPath()), { error("no bundle") }, 1)
        // The server does not answer until the sync is cancelled.
        val answered = CompletableDeferred<Unit>()
        val stalled = HttpClient(MockEngine {
            answered.await()
            respond("", HttpStatusCode.NotModified)
        })
        val syncer = Syncer(account, registry, levelSync, stalled, CoroutineScope(coroutineContext))
        val job = launch { syncer.syncNow() }
        runCurrent()
        assertTrue(syncer.status.value.running)

        job.cancelAndJoin()
        assertFalse(syncer.status.value.running)

        // The next sync is not blocked by the cancelled one.
        answered.complete(Unit)
        val status = syncer.syncNow()
        assertFalse(status.running)
        assertNull(status.problem)
    }
}
