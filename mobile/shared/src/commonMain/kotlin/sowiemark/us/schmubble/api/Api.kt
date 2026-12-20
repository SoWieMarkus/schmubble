package sowiemark.us.schmubble.api

import io.ktor.client.HttpClient
import io.ktor.client.request.HttpRequestBuilder
import io.ktor.client.request.get
import io.ktor.client.request.header
import io.ktor.client.request.parameter
import io.ktor.client.request.post
import io.ktor.client.request.put
import io.ktor.client.request.request
import io.ktor.client.request.setBody
import io.ktor.client.statement.HttpResponse
import io.ktor.client.statement.bodyAsText
import io.ktor.http.ContentType
import io.ktor.http.HttpHeaders
import io.ktor.http.HttpMethod
import io.ktor.http.contentType
import io.ktor.http.isSuccess
import kotlinx.serialization.KSerializer
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json

// The account and sync routes of the server (/api/v1), see the swagger docs
// of internal/auth and internal/level. Only the fields the app uses are
// declared; unknown fields of responses are ignored.

@Serializable
data class User(
    val id: Long,
    val username: String,
    val displayName: String,
    val avatar: String = "default",
    val skin: String = "default",
    val locale: String = "en",
    /** Experience points, earned with medals in levels and completed games. */
    val xp: Int = 0,
    /** Level computed from [xp], see GET /progress. */
    val level: Int = 1,
)

@Serializable
data class TokenResponse(val token: String, val expiresAt: String, val user: User)

@Serializable
data class Credentials(val username: String, val password: String)

@Serializable
data class Registration(
    val username: String,
    val password: String,
    val displayName: String? = null,
    val locale: String? = null,
)

/** How the server lets players in. The defaults are the ones of servers without a login provider. */
@Serializable
data class AuthConfig(
    val passwordRegistrationEnabled: Boolean = true,
    val passwordLoginEnabled: Boolean = true,
    /** Name of the login provider for the button, empty without one. */
    val ssoName: String = "",
)

/** The code of a login through the provider, see [sowiemark.us.schmubble.account.Account.startSSO]. */
@Serializable
data class SSOToken(val code: String, val verifier: String)

/** The error body of the server (RFC 9457). */
@Serializable
data class Problem(val status: Int = 0, val title: String = "", val detail: String = "", val code: String = "")

@Serializable
data class PlacementBody(val row: Int, val column: Int, val letter: String, val isJoker: Boolean)

/** A level move played offline, see POST /levels/sync. */
@Serializable
data class SyncAttempt(
    val id: String,
    val language: String,
    val level: Int,
    val positionId: String,
    val dictionaryId: String,
    val placements: List<PlacementBody>,
    /** RFC 3339. */
    val playedAt: String,
)

@Serializable
data class SyncBody(val attempts: List<SyncAttempt>)

@Serializable
data class RemoteTile(val row: Int, val column: Int, val letter: String, val score: Int = 0, val isJoker: Boolean = false)

/** The best move of the player in a level as the server knows it. */
@Serializable
data class RemoteBest(
    val score: Int,
    val medal: String,
    val attempts: Int,
    val placements: List<RemoteTile>,
    val achievedAt: String,
    /** positionId of the level the move was played on, empty from servers that did not send it. */
    val positionId: String = "",
)

object SyncStatusCodes {
    const val ACCEPTED = "accepted"
    const val DUPLICATE = "duplicate"
    const val REJECTED = "rejected"
}

@Serializable
data class SyncResult(
    val id: String,
    val status: String,
    val code: String? = null,
    val word: String? = null,
    val score: Int = 0,
    val best: RemoteBest? = null,
    /** XP paid out because the best move reached a better medal. */
    val xpEarned: Int = 0,
)

@Serializable
data class ItemList<T>(val items: List<T>)

@Serializable
data class ScoreChange(val language: String, val level: Int, val best: RemoteBest, val changedAt: String)

@Serializable
data class ScoreChanges(val items: List<ScoreChange>, val cursor: String, val more: Boolean)

/** The server answered with an error. [code] is the code of the problem, like "invalid_credentials". */
class ApiException(val status: Int, val code: String, message: String) : Exception(message) {
    val unauthorized: Boolean get() = status == 401
}

/**
 * The HTTP API of the server. [baseUrl] is the server without /api/v1. The
 * session token comes from [token] on every request, so a login or logout
 * takes effect without a new client.
 */
class SchmubbleApi(
    internal val client: HttpClient,
    baseUrl: String,
    internal val token: () -> String? = { null },
) {
    internal val api = baseUrl.trimEnd('/') + "/api/v1"

    suspend fun authConfig(): AuthConfig = get("/auth/config", AuthConfig.serializer())

    suspend fun login(credentials: Credentials): TokenResponse =
        post("/auth/token", credentials, Credentials.serializer(), TokenResponse.serializer())

    suspend fun register(registration: Registration): TokenResponse =
        post("/auth/token/register", registration, Registration.serializer(), TokenResponse.serializer())

    suspend fun loginSSO(token: SSOToken): TokenResponse =
        post("/auth/token/sso", token, SSOToken.serializer(), TokenResponse.serializer())

    /** Ends the session of the token. */
    suspend fun logout() {
        check(client.post("$api/auth/logout") { authorize() })
    }

    suspend fun me(): User = get("/account", User.serializer())

    suspend fun syncLevels(attempts: List<SyncAttempt>): List<SyncResult> =
        post("/levels/sync", SyncBody(attempts), SyncBody.serializer(), ItemList.serializer(SyncResult.serializer())).items

    /** Best moves that changed after [since] (a cursor of an earlier answer), all of them for null. */
    suspend fun scores(since: String?): ScoreChanges =
        get("/levels/scores", ScoreChanges.serializer()) { since?.let { parameter("since", it) } }

    internal suspend fun <T> get(path: String, serializer: KSerializer<T>, block: HttpRequestBuilder.() -> Unit = {}): T {
        val response = client.get(api + path) {
            authorize()
            block()
        }
        return json.decodeFromString(serializer, check(response).bodyAsText())
    }

    /** POST without a body. */
    internal suspend fun <T> post(path: String, serializer: KSerializer<T>): T {
        val response = client.post(api + path) { authorize() }
        return json.decodeFromString(serializer, check(response).bodyAsText())
    }

    internal suspend fun <B, T> post(path: String, body: B, bodySerializer: KSerializer<B>, serializer: KSerializer<T>): T {
        val response = client.post(api + path) {
            authorize()
            contentType(ContentType.Application.Json)
            setBody(json.encodeToString(bodySerializer, body))
        }
        return json.decodeFromString(serializer, check(response).bodyAsText())
    }

    /** A request whose answer has no body (204), with an optional JSON body. */
    internal suspend fun <B> send(method: HttpMethod, path: String, body: B? = null, bodySerializer: KSerializer<B>? = null) {
        val response = client.request(api + path) {
            this.method = method
            authorize()
            if (body != null && bodySerializer != null) {
                contentType(ContentType.Application.Json)
                setBody(json.encodeToString(bodySerializer, body))
            }
        }
        check(response)
    }

    internal suspend fun <B, T> put(path: String, body: B, bodySerializer: KSerializer<B>, serializer: KSerializer<T>): T {
        val response = client.put(api + path) {
            authorize()
            contentType(ContentType.Application.Json)
            setBody(json.encodeToString(bodySerializer, body))
        }
        return json.decodeFromString(serializer, check(response).bodyAsText())
    }

    internal fun HttpRequestBuilder.authorize() {
        token()?.let { header(HttpHeaders.Authorization, "Bearer $it") }
    }

    private suspend fun check(response: HttpResponse): HttpResponse {
        if (response.status.isSuccess()) return response
        val problem = runCatching { json.decodeFromString(Problem.serializer(), response.bodyAsText()) }.getOrNull()
        throw ApiException(
            status = response.status.value,
            code = problem?.code.orEmpty(),
            message = problem?.detail?.takeIf { it.isNotEmpty() } ?: "HTTP ${response.status.value}",
        )
    }

    internal companion object {
        val json = Json {
            ignoreUnknownKeys = true
            // Optional fields are left out instead of sent as null.
            explicitNulls = false
        }
    }
}
