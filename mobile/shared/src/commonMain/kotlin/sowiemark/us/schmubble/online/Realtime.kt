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
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.delay
import kotlinx.coroutines.channels.ProducerScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharedFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.channelFlow
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.shareIn
import kotlinx.coroutines.flow.transformLatest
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
 * keep it) and the app is in the [foreground], and reconnects with a growing
 * pause when it drops. The server sends notifications to players without a
 * connection, so it must not outlive the visible app.
 */
class Realtime(private val account: Account, httpClient: HttpClient, scope: CoroutineScope) {
    private val client = httpClient.config {
        install(WebSockets) { pingIntervalMillis = 30.seconds.inWholeMilliseconds }
    }
    private val json = Json { ignoreUnknownKeys = true }

    /** Whether the player sees the app, set by the UI. */
    val foreground = MutableStateFlow(false)

    @OptIn(ExperimentalCoroutinesApi::class)
    val events: SharedFlow<RealtimeEvent> = channelFlow {
        foreground
            // Rotating the device or a glance at another app keeps the connection.
            .transformLatest { visible ->
                if (!visible) delay(BACKGROUND_GRACE)
                emit(visible)
            }
            .distinctUntilChanged()
            .collectLatest { visible -> if (visible) receive() }
    }.shareIn(scope, SharingStarted.WhileSubscribed(5_000))

    private suspend fun ProducerScope<RealtimeEvent>.receive() {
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
    }

    private fun websocketUrl(api: String) = when {
        api.startsWith("https://") -> "wss://" + api.removePrefix("https://")
        api.startsWith("http://") -> "ws://" + api.removePrefix("http://")
        else -> api
    } + "/ws"

    private companion object {
        val BACKGROUND_GRACE = 5.seconds
    }
}
