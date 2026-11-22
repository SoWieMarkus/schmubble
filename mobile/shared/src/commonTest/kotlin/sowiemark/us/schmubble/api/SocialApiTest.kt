package sowiemark.us.schmubble.api

import io.ktor.client.HttpClient
import io.ktor.client.engine.mock.MockEngine
import io.ktor.client.engine.mock.respond
import io.ktor.client.request.HttpRequestData
import io.ktor.http.HttpHeaders
import io.ktor.http.HttpMethod
import io.ktor.http.HttpStatusCode
import io.ktor.http.content.TextContent
import io.ktor.http.headersOf
import kotlinx.coroutines.test.runTest
import sowiemark.us.schmubble.ui.i18n.EnglishTexts
import sowiemark.us.schmubble.ui.i18n.GermanTexts
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFailsWith

class SocialApiTest {
    private val requests = mutableListOf<HttpRequestData>()
    private val api = SchmubbleApi(
        HttpClient(MockEngine { request ->
            requests += request
            val json = headersOf(HttpHeaders.ContentType, "application/json")
            when (request.url.encodedPath) {
                "/api/v1/friends/requests" -> respond("""{"relation":"friends"}""", HttpStatusCode.OK, json)
                "/api/v1/friends/5" -> respond("", HttpStatusCode.NoContent)
                "/api/v1/account/profile" -> respond("""{"id":1,"username":"anna","displayName":"Anna B","avatar":"chester","locale":"de"}""", HttpStatusCode.OK, json)
                "/api/v1/account/delete" -> respond("""{"status":403,"code":"wrong_password","detail":"the password is wrong"}""", HttpStatusCode.Forbidden, json)
                "/api/v1/users" -> respond(
                    """{"items":[{"id":2,"username":"bob","displayName":"Bob","relation":"incoming","stats":{"gamesWon":3}}]}""",
                    HttpStatusCode.OK,
                    json,
                )
                else -> error("unexpected ${request.url}")
            }
        }),
        "http://server",
    ) { "token" }

    private fun body(i: Int = 0) = (requests[i].body as TextContent).text

    @Test
    fun friendRequestsAndRemoval() = runTest {
        assertEquals(Relations.FRIENDS, api.sendFriendRequest("bob"))
        assertEquals("""{"username":"bob"}""", body())
        api.removeFriend(5)
        assertEquals(HttpMethod.Delete, requests[1].method)
        assertEquals("Bearer token", requests[1].headers[HttpHeaders.Authorization])
    }

    @Test
    fun searchReadsProfiles() = runTest {
        val bob = api.searchUsers("bo").single()
        assertEquals("bo", requests.single().url.parameters["q"])
        assertEquals(Relations.INCOMING, bob.relation)
        assertEquals(3, bob.stats.gamesWon)
    }

    @Test
    fun profileUpdateReturnsTheAccount() = runTest {
        val user = api.updateProfile(UpdateProfileBody("Anna B", "chester", "de"))
        assertEquals(HttpMethod.Put, requests.single().method)
        assertEquals("""{"displayName":"Anna B","avatar":"chester","locale":"de"}""", body())
        assertEquals("Anna B", user.displayName)
    }

    @Test
    fun errorsAreTranslatedByCode() = runTest {
        val e = assertFailsWith<ApiException> { api.deleteAccount("wrong") }
        assertEquals("wrong_password", e.code)
        assertEquals("Das Passwort ist falsch.", GermanTexts.error(e.code, e.message))
        assertEquals("The password is wrong.", EnglishTexts.error(e.code, e.message))
        // Unknown codes fall back to the text of the server.
        assertEquals("the password is wrong", EnglishTexts.error("something_new", e.message))
    }
}
