package sowiemark.us.schmubble.online

import app.cash.sqldelight.driver.jdbc.sqlite.JdbcSqliteDriver
import io.ktor.client.HttpClient
import io.ktor.client.engine.mock.MockEngine
import io.ktor.client.engine.mock.respond
import io.ktor.http.HttpHeaders
import io.ktor.http.HttpStatusCode
import io.ktor.http.content.TextContent
import io.ktor.http.headersOf
import kotlinx.coroutines.job
import kotlinx.coroutines.test.runTest
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import sowiemark.us.schmubble.account.Account
import sowiemark.us.schmubble.account.SecretStore
import sowiemark.us.schmubble.db.SchmubbleDatabase
import sowiemark.us.schmubble.ui.moveTime
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertTrue

class PushNotificationsTest {
    private val secrets = object : SecretStore {
        val values = mutableMapOf<String, String>()
        override fun read(key: String) = values[key]
        override fun write(key: String, value: String?) {
            if (value == null) values.remove(key) else values[key] = value
        }
    }
    private val platform = object : PushPlatform {
        var allow = true
        override val available = true
        override var permitted = false
        override suspend fun requestPermission(): Boolean {
            permitted = allow
            return allow
        }
        var registrations = 0
        override suspend fun register(): String {
            registrations++
            return "device"
        }
        override suspend fun unregister() = Unit
        override fun cancel(tag: String) = Unit
    }
    private val database = SchmubbleDatabase(JdbcSqliteDriver(JdbcSqliteDriver.IN_MEMORY).also { SchmubbleDatabase.Schema.create(it) })
    private val requests = mutableListOf<String>()
    private val client = HttpClient(MockEngine { request ->
        val path = request.url.encodedPath.removePrefix("/api/v1")
        val body = (request.body as? TextContent)?.text
        val token = if (path == "/push/subscription" && body != null) " " + Json.parseToJsonElement(body).jsonObject.getValue("endpoint").jsonPrimitive.content else ""
        requests += "${request.method.value} $path$token"
        if (path == "/auth/token") respond(
            """{"token":"secret","expiresAt":"2027-12-01T00:00:00Z","user":{"id":1,"username":"anna","displayName":"Anna"}}""",
            HttpStatusCode.OK,
            headersOf(HttpHeaders.ContentType, "application/json"),
        ) else respond("", HttpStatusCode.NoContent)
    })
    private val account = Account(database, secrets, client, "http://server")

    @Test
    fun turnsOnAndOff() = runTest {
        val push = PushNotifications(account, platform, database, backgroundScope)
        platform.allow = false
        assertFalse(push.enable())
        assertFalse(push.enabled)
        assertEquals(emptyList(), requests)

        platform.allow = true
        assertTrue(push.enable())
        assertTrue(push.enabled)
        assertEquals("PUT /push/subscription device", requests.last())

        // Taking the permission away in the system turns it off too.
        platform.permitted = false
        assertFalse(push.enabled)
        platform.permitted = true

        push.disable()
        assertFalse(push.enabled)
        assertEquals("DELETE /push/subscription", requests.last())
    }

    @Test
    fun announcesANewAddressWithoutRegisteringAgain() = runTest {
        account.login("anna", "password")
        val push = PushNotifications(account, platform, database, this)
        push.enable()
        push.registered("new-device")
        // The requests run outside of the virtual time of the test.
        coroutineContext.job.children.forEach { it.join() }
        assertEquals("PUT /push/subscription new-device", requests.last())
        // Registering reports back, so doing it here would never end.
        assertEquals(1, platform.registrations)
    }

    @Test
    fun movesTheTimeByHalfHours() {
        assertEquals("19:30", moveTime("19:00", 1))
        assertEquals("18:30", moveTime("19:00", -1))
        assertEquals("19:30", moveTime("19:10", 1))
        assertEquals("19:00", moveTime("19:10", -1))
        assertEquals("00:00", moveTime("23:30", 1))
        assertEquals("23:30", moveTime("00:00", -1))
    }
}
