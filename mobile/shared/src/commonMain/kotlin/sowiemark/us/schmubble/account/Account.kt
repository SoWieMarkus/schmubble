package sowiemark.us.schmubble.account

import io.ktor.client.HttpClient
import io.ktor.http.encodeURLParameter
import io.ktor.http.parseQueryString
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.IO
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.withContext
import kotlinx.serialization.json.Json
import okio.ByteString.Companion.encodeUtf8
import sowiemark.us.schmubble.api.ApiException
import sowiemark.us.schmubble.api.AuthConfig
import sowiemark.us.schmubble.api.Credentials
import sowiemark.us.schmubble.api.Registration
import sowiemark.us.schmubble.api.SSOToken
import sowiemark.us.schmubble.api.SchmubbleApi
import sowiemark.us.schmubble.api.TokenResponse
import sowiemark.us.schmubble.api.User
import sowiemark.us.schmubble.api.UpdateProfileBody
import sowiemark.us.schmubble.api.linkSSO
import sowiemark.us.schmubble.api.updateProfile
import sowiemark.us.schmubble.db.SchmubbleDatabase
import kotlin.uuid.ExperimentalUuidApi
import kotlin.uuid.Uuid

/** What came out of the way through the login provider. */
sealed interface SSOResult {
    data class LoggedIn(val user: User) : SSOResult

    /** The player was logged in already, the account is linked with the provider now. */
    data object Linked : SSOResult
}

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

    /** What the server said about the settings of the account last. */
    val settingsCache = SettingsCache(database)

    private val _state = MutableStateFlow(loadState())
    val state: StateFlow<AccountState> = _state

    val user: User? get() = (state.value as? AccountState.LoggedIn)?.user

    private val languageLock = Mutex()
    private val _language = MutableStateFlow(settings.get(UI_LANGUAGE).executeAsOneOrNull())

    /** The language the player chose for the app, null for the one of the system. */
    val language: StateFlow<String?> = _language

    fun setLanguage(code: String?) {
        if (code == null) settings.remove(UI_LANGUAGE) else settings.put(UI_LANGUAGE, code)
        // The account does not know the language of the system, only a chosen one.
        if (code == null || user == null) settings.remove(UNSENT_LANGUAGE) else settings.put(UNSENT_LANGUAGE, code)
        _language.value = code
    }

    /**
     * Tells the account the language chosen in the app, the website and the
     * notifications use it. Without a connection it stays for the next time.
     */
    suspend fun sendLanguage(): Unit = languageLock.withLock {
        val code = settings.get(UNSENT_LANGUAGE).executeAsOneOrNull() ?: return
        val user = user ?: return
        if (code != user.locale) updated(api().updateProfile(UpdateProfileBody(user.displayName, user.avatar, code)))
        // Another one may have been chosen meanwhile.
        if (settings.get(UNSENT_LANGUAGE).executeAsOneOrNull() == code) settings.remove(UNSENT_LANGUAGE)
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
        // A login that still waits in the browser belongs to the old server.
        secrets.write(SSO_VERIFIER, null)
        if (trimmed.isEmpty() || trimmed == defaultServerUrl) settings.remove(SERVER_URL) else settings.put(SERVER_URL, trimmed)
    }

    /** The API of [serverUrl], with the session token while logged in. */
    fun api(): SchmubbleApi = SchmubbleApi(httpClient, serverUrl) { secrets.read(TOKEN) }

    /** How the server at [url] lets players in, also before it is the chosen one. */
    suspend fun authConfig(url: String = serverUrl): AuthConfig = SchmubbleApi(httpClient, url.trim()).authConfig()

    suspend fun login(username: String, password: String): User =
        store(api().login(Credentials(username.trim(), password)))

    suspend fun register(username: String, password: String, displayName: String?): User =
        store(api().register(Registration(username.trim(), password, displayName?.trim()?.takeIf { it.isNotEmpty() })))

    /**
     * Starts a login through the login provider, or links the account while
     * logged in, and returns the page to open in the browser. It comes back
     * with a link for [finishSSO]. The verifier is stored, the system may end
     * the app while the browser is open.
     */
    @OptIn(ExperimentalUuidApi::class)
    suspend fun startSSO(locale: String): String = withContext(Dispatchers.IO) {
        // Uuid.random is cryptographically secure on every platform.
        val verifier = Uuid.random().toHexString() + Uuid.random().toHexString()
        secrets.write(SSO_VERIFIER, verifier)
        val challenge = verifier.encodeUtf8().sha256().base64Url().trimEnd('=')
        "$serverUrl/api/v1/auth/sso/app?challenge=$challenge&locale=${locale.encodeURLParameter()}"
    }

    /**
     * Logs in, or links the account, with the link the browser opened the app
     * with. Null for links nobody waits for: any app or page could open them.
     */
    suspend fun finishSSO(link: String): SSOResult? {
        if (!link.startsWith(SSO_LINK)) return null
        val verifier = withContext(Dispatchers.IO) {
            secrets.read(SSO_VERIFIER)?.also { secrets.write(SSO_VERIFIER, null) }
        } ?: return null
        val query = parseQueryString(link.removePrefix(SSO_LINK))
        val code = query["code"] ?: throw ApiException(400, query["error"] ?: "sso_failed", "the login did not work")
        val token = SSOToken(code, verifier)
        if (user == null) return SSOResult.LoggedIn(store(api().loginSSO(token)))
        api().linkSSO(token)
        return SSOResult.Linked
    }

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
        secrets.write(SSO_VERIFIER, null)
        settings.put(USER, json.encodeToString(User.serializer(), response.user))
        _state.value = AccountState.LoggedIn(response.user)
        response.user
    }

    private suspend fun forget(expired: Boolean) = withContext(Dispatchers.IO) {
        secrets.write(TOKEN, null)
        // The account to link is gone, the link must not log in instead.
        secrets.write(SSO_VERIFIER, null)
        settings.remove(USER)
        settings.remove(UNSENT_LANGUAGE)
        settingsCache.clear()
        _state.value = AccountState.LoggedOut(expired)
    }

    private fun loadState(): AccountState {
        val user = settings.get(USER).executeAsOneOrNull()?.let { runCatching { json.decodeFromString(User.serializer(), it) }.getOrNull() }
        // A token lost with a restored backup or a reset keystore logs out.
        return if (user != null && secrets.read(TOKEN) != null) AccountState.LoggedIn(user) else AccountState.LoggedOut()
    }

    private companion object {
        /** The server sends the browser here, see internal/auth/sso_app.go. */
        const val SSO_LINK = "sowiemark.us.schmubble:/sso?"
        const val SSO_VERIFIER = "sso_verifier"
        const val TOKEN = "session_token"
        const val USER = "account_user"
        const val SERVER_URL = "server_url"
        const val UI_LANGUAGE = "ui_language"
        const val UNSENT_LANGUAGE = "ui_language_unsent"
        const val UI_THEME = "ui_theme"
    }
}
