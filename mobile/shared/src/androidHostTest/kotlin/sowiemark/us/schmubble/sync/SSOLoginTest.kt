package sowiemark.us.schmubble.sync

import app.cash.sqldelight.driver.jdbc.sqlite.JdbcSqliteDriver
import io.ktor.client.HttpClient
import io.ktor.client.engine.mock.MockEngine
import io.ktor.client.engine.mock.respond
import io.ktor.client.request.HttpRequestData
import io.ktor.http.HttpHeaders
import io.ktor.http.HttpStatusCode
import io.ktor.http.Url
import io.ktor.http.content.TextContent
import io.ktor.http.headersOf
import kotlinx.coroutines.test.runTest
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import okio.ByteString.Companion.encodeUtf8
import sowiemark.us.schmubble.account.Account
import sowiemark.us.schmubble.account.AccountState
import sowiemark.us.schmubble.account.SSOResult
import sowiemark.us.schmubble.account.SecretStore
import sowiemark.us.schmubble.api.ApiException
import sowiemark.us.schmubble.db.SchmubbleDatabase
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFailsWith
import kotlin.test.assertIs
import kotlin.test.assertNotEquals
import kotlin.test.assertNull

class SSOLoginTest {
    private val secrets = object : SecretStore {
        val values = mutableMapOf<String, String>()
        override fun read(key: String) = values[key]
        override fun write(key: String, value: String?) {
            if (value == null) values.remove(key) else values[key] = value
        }
    }
    private val database = SchmubbleDatabase(JdbcSqliteDriver(JdbcSqliteDriver.IN_MEMORY).also { SchmubbleDatabase.Schema.create(it) })
    private val requests = mutableListOf<HttpRequestData>()
    private val client = HttpClient(MockEngine { request ->
        requests += request
        respond(
            """{"token":"secret-token","expiresAt":"2026-12-01T00:00:00Z","user":{"id":1,"username":"anna","displayName":"Anna"}}""",
            HttpStatusCode.OK,
            headersOf(HttpHeaders.ContentType, "application/json"),
        )
    })

    /** A second one is the app after the system ended it. */
    private fun account() = Account(database, secrets, client, "http://server")

    @Test
    fun logsInWithTheLinkOfTheBrowser() = runTest {
        val page = Url(account().startSSO("de"))
        assertEquals("/api/v1/auth/sso/app", page.encodedPath)
        assertEquals("de", page.parameters["locale"])

        val account = account()
        val result = account.finishSSO("sowiemark.us.schmubble:/sso?code=abc")
        assertEquals("anna", assertIs<SSOResult.LoggedIn>(result).user.username)

        val request = requests.single()
        assertEquals("/api/v1/auth/token/sso", request.url.encodedPath)
        val body = Json.parseToJsonElement((request.body as TextContent).text).jsonObject
        assertEquals("abc", body.getValue("code").jsonPrimitive.content)
        // The server compares the hash of the verifier with the challenge.
        val verifier = body.getValue("verifier").jsonPrimitive.content
        assertEquals(page.parameters["challenge"], verifier.encodeUtf8().sha256().base64Url().trimEnd('='))
        assertEquals(43, page.parameters["challenge"]?.length)
        assertIs<AccountState.LoggedIn>(account.state.value)
        // The link works once.
        assertNull(account.finishSSO("sowiemark.us.schmubble:/sso?code=abc"))
    }

    @Test
    fun linksTheAccountWhileLoggedIn() = runTest {
        account().login("anna", "correct horse")
        requests.clear()
        account().startSSO("en")

        assertEquals(SSOResult.Linked, account().finishSSO("sowiemark.us.schmubble:/sso?code=abc"))
        val request = requests.single()
        assertEquals("/api/v1/account/sso/app", request.url.encodedPath)
        assertEquals("Bearer secret-token", request.headers[HttpHeaders.Authorization])
    }

    @Test
    fun neverLogsInWithALinkForALoggedOutAccount() = runTest {
        val account = account()
        account.login("anna", "correct horse")
        account.startSSO("en")
        account.expire()
        requests.clear()

        assertNull(account.finishSSO("sowiemark.us.schmubble:/sso?code=abc"))
        assertEquals(0, requests.size)
        assertIs<AccountState.LoggedOut>(account.state.value)
    }

    @Test
    fun ignoresLinksNobodyWaitsFor() = runTest {
        val account = account()
        assertNull(account.finishSSO("sowiemark.us.schmubble:/sso?code=foreign"))
        account.startSSO("en")
        assertNull(account.finishSSO("https://evil.example/sso?code=foreign"))
        // Another server was picked meanwhile.
        account.setServerUrl("http://other")
        assertNull(account.finishSSO("sowiemark.us.schmubble:/sso?code=old"))
        assertEquals(0, requests.size)
        assertIs<AccountState.LoggedOut>(account.state.value)
    }

    @Test
    fun reportsWhyTheLoginFailed() = runTest {
        val account = account()
        val first = account.startSSO("en")
        val e = assertFailsWith<ApiException> { account.finishSSO("sowiemark.us.schmubble:/sso?error=sso_denied") }
        assertEquals("sso_denied", e.code)
        assertEquals(0, requests.size)
        assertNotEquals(first, account.startSSO("en"))
    }
}
