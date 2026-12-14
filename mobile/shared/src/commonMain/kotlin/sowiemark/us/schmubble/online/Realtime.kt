package sowiemark.us.schmubble.online

import io.ktor.client.HttpClient
import io.ktor.client.plugins.websocket.WebSockets
import io.ktor.client.plugins.websocket.webSocket
import io.ktor.client.request.header
import io.ktor.http.HttpHeaders
import io.ktor.websocket.Frame
import io.ktor.websocket.readText
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.SharedFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.channelFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.shareIn
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.booleanOrNull
import kotlinx.serialization.json.contentOrNull
import kotlinx.serialization.json.jsonPrimitive
import kotlinx.serialization.json.longOrNull
import sowiemark.us.schmubble.account.Account
import sowiemark.us.schmubble.account.AccountState
import kotlin.time.Duration.Companion.seconds

/**
 * An event of GET /ws. Events only tell what changed, the app refetches the
 * data. [CONNECTED] is not sent by the server: the app emits it after every
 * (re)connect, since events may have been missed meanwhile.
 */
@Serializable
data class RealtimeEvent(val type: String, val data: JsonObject? = null) {
    val gameId: Long? get() = data?.get("gameId")?.jsonPrimitive?.longOrNull
    val version: Long? get() = data?.get("version")?.jsonPrimitive?.longOrNull
    val isGame: Boolean get() = type.startsWith("game.")
    /** The user of a [PRESENCE] event. */
    val userId: Long? get() = data?.get("userId")?.jsonPrimitive?.longOrNull
    /** Whether the user of a [PRESENCE] event went online. */
    val online: Boolean? get() = data?.get("online")?.jsonPrimitive?.booleanOrNull
    /** The player who sent an [EMOTE]. */
    val playerId: Long? get() = data?.get("playerId")?.jsonPrimitive?.longOrNull
    /** The key of an [EMOTE], see [Emotes]. */
    val emote: String? get() = data?.get("emote")?.jsonPrimitive?.contentOrNull

    companion object {
        const val CONNECTED = "connected"
        const val PRESENCE = "presence"
        /** A reaction in a game. No game event: nothing changed, nothing to refetch. */
        const val EMOTE = "emote"
    }
}

/**
 * The live events of the logged in player. The websocket is open while
 * somebody collects [events] (and a few seconds longer, so screen changes
 * keep it), and reconnects with a growing pause when it drops.
 */
class Realtime(private val account: Account, httpClient: HttpClient, scope: CoroutineScope) {
    private val client = httpClient.config {
        install(WebSockets) { pingIntervalMillis = 30.seconds.inWholeMilliseconds }
    }
    private val json = Json { ignoreUnknownKeys = true }

    val events: SharedFlow<RealtimeEvent> = channelFlow {
        val out = this
        var pause = 1.seconds
        while (true) {
            if (account.user == null) account.state.first { it is AccountState.LoggedIn }
            val api = account.api()
            val token = api.token()
            if (token != null) try {
                client.webSocket(urlString = websocketUrl(api.api), request = { header(HttpHeaders.Authorization, "Bearer $token") }) {
                    pause = 1.seconds
                    out.send(RealtimeEvent(RealtimeEvent.CONNECTED))
                    for (frame in incoming) {
                        if (frame !is Frame.Text) continue
                        runCatching { json.decodeFromString(RealtimeEvent.serializer(), frame.readText()) }.getOrNull()?.let { out.send(it) }
                    }
                }
            } catch (e: CancellationException) {
                throw e
            } catch (_: Exception) {
                // No network or the server went away: try again later.
            }
            delay(pause)
            pause = minOf(pause * 2, 30.seconds)
        }
    }.shareIn(scope, SharingStarted.WhileSubscribed(5_000))

    private fun websocketUrl(api: String) = when {
        api.startsWith("https://") -> "wss://" + api.removePrefix("https://")
        api.startsWith("http://") -> "ws://" + api.removePrefix("http://")
        else -> api
    } + "/ws"
}
