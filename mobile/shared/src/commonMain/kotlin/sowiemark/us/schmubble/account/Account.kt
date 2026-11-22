package sowiemark.us.schmubble.account

import io.ktor.client.HttpClient
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.IO
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.withContext
import kotlinx.serialization.json.Json
import sowiemark.us.schmubble.api.Credentials
import sowiemark.us.schmubble.api.Registration
import sowiemark.us.schmubble.api.SchmubbleApi
import sowiemark.us.schmubble.api.TokenResponse
import sowiemark.us.schmubble.api.User
import sowiemark.us.schmubble.db.SchmubbleDatabase

/** Keeps secrets like the session token out of the database, encrypted by the platform. */
interface SecretStore {
    fun read(key: String): String?

    /** Stores [value], or deletes the secret for null. */
    fun write(key: String, value: String?)
}

sealed interface AccountState {
    /** Nobody is logged in. [expired] tells that the server ended the session. */
    data class LoggedOut(val expired: Boolean = false) : AccountState

    data class LoggedIn(val user: User) : AccountState
}

/**
 * The account of the player on the server. Everything offline works without
 * one; an account carries the level progress to other devices and the web.
 * The session token stays in the [SecretStore], the user in the database.
 */
class Account(
    database: SchmubbleDatabase,
    private val secrets: SecretStore,
    private val httpClient: HttpClient,
    private val defaultServerUrl: String,
) {
    private val settings = database.settingsQueries
    private val json = Json { ignoreUnknownKeys = true }

    private val _state = MutableStateFlow(loadState())
    val state: StateFlow<AccountState> = _state

    val user: User? get() = (state.value as? AccountState.LoggedIn)?.user

    private val _language = MutableStateFlow(settings.get(UI_LANGUAGE).executeAsOneOrNull())

    /** The language the player chose for the app, null for the one of the system. */
    val language: StateFlow<String?> = _language

    fun setLanguage(code: String?) {
        if (code == null) settings.remove(UI_LANGUAGE) else settings.put(UI_LANGUAGE, code)
        _language.value = code
    }

    private val _theme = MutableStateFlow(settings.get(UI_THEME).executeAsOneOrNull())

    /** The theme the player chose, "light" or "dark"; null follows the system. */
    val theme: StateFlow<String?> = _theme

    fun setTheme(theme: String?) {
        if (theme == null) settings.remove(UI_THEME) else settings.put(UI_THEME, theme)
        _theme.value = theme
    }

    /** The server without /api/v1, like https://schmubble.example. */
    val serverUrl: String get() = settings.get(SERVER_URL).executeAsOneOrNull() ?: defaultServerUrl

    /** Changes the server. Only allowed while logged out, the token belongs to one server. */
    fun setServerUrl(url: String) {
        check(user == null) { "log out before changing the server" }
        val trimmed = url.trim().trimEnd('/')
        if (trimmed.isEmpty() || trimmed == defaultServerUrl) settings.remove(SERVER_URL) else settings.put(SERVER_URL, trimmed)
    }

    /** The API of [serverUrl], with the session token while logged in. */
    fun api(): SchmubbleApi = SchmubbleApi(httpClient, serverUrl) { secrets.read(TOKEN) }

    suspend fun registrationEnabled(): Boolean = api().authConfig().registrationEnabled

    suspend fun login(username: String, password: String): User =
        store(api().login(Credentials(username.trim(), password)))

    suspend fun register(username: String, password: String, displayName: String?): User =
        store(api().register(Registration(username.trim(), password, displayName?.trim()?.takeIf { it.isNotEmpty() })))

    /** Ends the session on the server when it can be reached, and forgets it here anyway. */
    suspend fun logout() {
        runCatching { api().logout() }
        forget(expired = false)
    }

    /** Keeps the account after the player changed it, for example the profile or the skin. */
    suspend fun updated(user: User) = withContext(Dispatchers.IO) {
        if (this@Account.user == null) return@withContext
        settings.put(USER, json.encodeToString(User.serializer(), user))
        _state.value = AccountState.LoggedIn(user)
    }

    /** The account was deleted on the server. */
    suspend fun deleted() = forget(expired = false)

    /** The server rejected the token: the session ended, for example on another device. */
    suspend fun expire() = forget(expired = true)

    private suspend fun store(response: TokenResponse): User = withContext(Dispatchers.IO) {
        secrets.write(TOKEN, response.token)
        settings.put(USER, json.encodeToString(User.serializer(), response.user))
        _state.value = AccountState.LoggedIn(response.user)
        response.user
    }

    private suspend fun forget(expired: Boolean) = withContext(Dispatchers.IO) {
        secrets.write(TOKEN, null)
        settings.remove(USER)
        _state.value = AccountState.LoggedOut(expired)
    }

    private fun loadState(): AccountState {
        val user = settings.get(USER).executeAsOneOrNull()?.let { runCatching { json.decodeFromString(User.serializer(), it) }.getOrNull() }
        // A token lost with a restored backup or a reset keystore logs out.
        return if (user != null && secrets.read(TOKEN) != null) AccountState.LoggedIn(user) else AccountState.LoggedOut()
    }

    private companion object {
        const val TOKEN = "session_token"
        const val USER = "account_user"
        const val SERVER_URL = "server_url"
        const val UI_LANGUAGE = "ui_language"
        const val UI_THEME = "ui_theme"
    }
}
