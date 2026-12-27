package sowiemark.us.schmubble.account

import kotlinx.serialization.KSerializer
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json
import sowiemark.us.schmubble.api.AuthConfig
import sowiemark.us.schmubble.api.PushStatusDto
import sowiemark.us.schmubble.api.SessionDto
import sowiemark.us.schmubble.api.SignInMethodsDto
import sowiemark.us.schmubble.db.SchmubbleDatabase

/** How the player gets into the account. */
@Serializable
data class SignIn(val methods: SignInMethodsDto, val config: AuthConfig)

@Serializable
private data class Sessions(val items: List<SessionDto>)

/**
 * The settings the server sent last, so they can be shown without a
 * connection. They belong to the account and are forgotten with it.
 */
class SettingsCache(database: SchmubbleDatabase) {
    private val settings = database.settingsQueries
    private val json = Json { ignoreUnknownKeys = true }

    var push: PushStatusDto?
        get() = read(PUSH, PushStatusDto.serializer())
        set(value) = write(PUSH, PushStatusDto.serializer(), value)

    var signIn: SignIn?
        get() = read(SIGN_IN, SignIn.serializer())
        set(value) = write(SIGN_IN, SignIn.serializer(), value)

    var sessions: List<SessionDto>?
        get() = read(SESSIONS, Sessions.serializer())?.items
        set(value) = write(SESSIONS, Sessions.serializer(), value?.let(::Sessions))

    fun clear() {
        push = null
        signIn = null
        sessions = null
    }

    /** Null as well when another version of the app wrote something this one does not understand. */
    private fun <T : Any> read(key: String, serializer: KSerializer<T>): T? =
        settings.get(key).executeAsOneOrNull()?.let { runCatching { json.decodeFromString(serializer, it) }.getOrNull() }

    private fun <T : Any> write(key: String, serializer: KSerializer<T>, value: T?) {
        if (value == null) settings.remove(key) else settings.put(key, json.encodeToString(serializer, value))
    }

    private companion object {
        const val PUSH = "settings_push"
        const val SIGN_IN = "settings_sign_in"
        const val SESSIONS = "settings_sessions"
    }
}
