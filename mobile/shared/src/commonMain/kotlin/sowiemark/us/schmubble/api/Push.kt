package sowiemark.us.schmubble.api

import io.ktor.http.HttpMethod
import kotlinx.serialization.Serializable

// Notifications while the app is closed, see the swagger docs of internal/push.

@Serializable
data class PushSettingsDto(
    /** Notify when it is my turn in a game with other people. */
    val turns: Boolean,
    /** Remind of the daily challenge when I have not played it yet. */
    val daily: Boolean,
    /** Local time of the daily reminder, HH:MM. */
    val dailyTime: String,
    val timeZone: String,
    /** Notify when a friend invites me to a game. Null from older servers, which do not do that. */
    val invites: Boolean? = null,
)

@Serializable
data class PushStatusDto(
    val settings: PushSettingsDto,
    /** Whether this device gets notifications. */
    val subscribed: Boolean = false,
    /** Whether the server can reach the app. */
    val fcm: Boolean = false,
)

@Serializable
data class PushSubscriptionBody(val kind: String, val endpoint: String, val timeZone: String)

suspend fun SchmubbleApi.pushStatus(): PushStatusDto = get("/push", PushStatusDto.serializer())

suspend fun SchmubbleApi.savePushSettings(settings: PushSettingsDto) =
    send(HttpMethod.Put, "/push/settings", settings, PushSettingsDto.serializer())

/** Sends notifications to this app, [token] is its installation id at Firebase. */
suspend fun SchmubbleApi.subscribePush(token: String, timeZone: String) =
    send(HttpMethod.Put, "/push/subscription", PushSubscriptionBody("fcm", token, timeZone), PushSubscriptionBody.serializer())

suspend fun SchmubbleApi.unsubscribePush() = send<Unit>(HttpMethod.Delete, "/push/subscription")
