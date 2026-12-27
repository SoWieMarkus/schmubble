package sowiemark.us.schmubble.ui

import app.cash.sqldelight.driver.jdbc.sqlite.JdbcSqliteDriver
import io.ktor.client.HttpClient
import io.ktor.client.engine.mock.MockEngine
import io.ktor.client.engine.mock.respond
import io.ktor.http.HttpHeaders
import io.ktor.http.HttpStatusCode
import io.ktor.http.content.TextContent
import io.ktor.http.headersOf
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.setMain
import kotlinx.coroutines.withTimeout
import okio.FileSystem
import okio.Path.Companion.toPath
import sowiemark.us.schmubble.AppGraph
import sowiemark.us.schmubble.account.SecretStore
import sowiemark.us.schmubble.core.NativeCore
import sowiemark.us.schmubble.db.SchmubbleDatabase
import sowiemark.us.schmubble.online.PushPlatform
import kotlin.test.AfterTest
import kotlin.test.BeforeTest
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertNotNull
import kotlin.test.assertNull
import kotlin.test.assertTrue
import kotlin.time.Duration.Companion.seconds

@OptIn(ExperimentalCoroutinesApi::class)
class SettingsTest {
    /** The settings never touch the core. */
    private object NoCore : NativeCore {
        override fun coreVersion() = 1L
        override fun boardPresets() = "[]"
        override fun loadLanguage(meta: ByteArray, dictionary: ByteArray) = error("unused")
        override fun isLoaded(dictionaryId: String) = false
        override fun unloadLanguage(dictionaryId: String) = Unit
        override fun preview(dictionaryId: String, request: String) = error("unused")
        override fun solve(dictionaryId: String, request: String) = error("unused")
        override fun newGame(dictionaryId: String, request: String) = error("unused")
        override fun play(dictionaryId: String, state: String, move: String) = error("unused")
        override fun previewMove(dictionaryId: String, state: String, placements: String) = error("unused")
        override fun botMove(dictionaryId: String, state: String, seed: Long) = error("unused")
        override fun assist(dictionaryId: String, state: String) = error("unused")
    }

    private val secrets = object : SecretStore {
        val values = mutableMapOf<String, String>()
        override fun read(key: String) = values[key]
        override fun write(key: String, value: String?) {
            if (value == null) values.remove(key) else values[key] = value
        }
    }
    private val platform = object : PushPlatform {
        override val available = true
        override val permitted = true
        override suspend fun requestPermission() = true
        override suspend fun register() = "device"
        override suspend fun unregister() = Unit
        override fun cancel(tag: String) = Unit
    }
    private val driver = JdbcSqliteDriver(JdbcSqliteDriver.IN_MEMORY).also { SchmubbleDatabase.Schema.create(it) }

    @Volatile private var offline = false

    @Volatile private var fcm = true
    private val profiles = mutableListOf<String>()
    private val client = HttpClient(MockEngine { request ->
        if (offline) throw java.io.IOException("no network")
        val anna = """{"id":1,"username":"anna","displayName":"Anna","locale":"en"}"""
        val body = when (request.url.encodedPath.removePrefix("/api/v1")) {
            "/auth/token" -> """{"token":"secret","expiresAt":"2027-12-01T00:00:00Z","user":$anna}"""
            "/push" -> """{"settings":{"turns":true,"invites":true,"daily":true,"dailyTime":"19:00","timeZone":"UTC"},"subscribed":true,"fcm":$fcm}"""
            "/account/sessions" -> """{"items":[{"id":1,"current":true},{"id":2}]}"""
            "/account/sign-in-methods" -> """{"password":true,"sso":true}"""
            "/auth/config" -> """{"passwordRegistrationEnabled":true,"passwordLoginEnabled":true,"ssoName":"Pocket ID"}"""
            "/account/profile" -> anna.replace("\"en\"", "\"de\"").also { profiles += (request.body as TextContent).text }
            else -> "{}"
        }
        respond(body, HttpStatusCode.OK, headersOf(HttpHeaders.ContentType, "application/json"))
    })

    /** A second one is the app after a restart. */
    private fun graph() = AppGraph(
        NoCore, driver, FileSystem.SYSTEM, "unused".toPath(), { error("unused") }, client, secrets, "http://server", platform,
    )

    private suspend fun <T> StateFlow<T>.await(condition: (T) -> Boolean): T = withTimeout(5.seconds) { first(condition) }

    @BeforeTest
    fun main() = Dispatchers.setMain(Dispatchers.Unconfined)

    @AfterTest
    fun reset() = Dispatchers.resetMain()

    @Test
    fun showsTheLastKnownSettingsLockedWithoutAConnection() = runBlocking<Unit> {
        graph().run {
            account.login("anna", "password")
            push.enable()
            PushViewModel(this).apply { refresh() }.state.await { it.load == LoadState.Ready }
            SettingsViewModel(this).apply { refresh() }.state.await { it.load == LoadState.Ready }
        }

        offline = true
        val graph = graph()
        val push = PushViewModel(graph).apply { refresh() }
        val settings = SettingsViewModel(graph).apply { refresh() }
        push.state.await { it.load == LoadState.Offline }.let {
            assertTrue(it.enabled)
            assertFalse(it.editable)
            assertEquals("19:00", it.settings?.dailyTime)
        }
        // Locked means locked.
        push.setTurns(false)
        assertEquals(true, push.state.value.settings?.turns)
        settings.state.await { it.load == LoadState.Offline }.let {
            assertFalse(it.editable)
            assertEquals(listOf(1L, 2L), it.sessions?.map { s -> s.id })
            assertEquals("Pocket ID", it.ssoName)
            assertTrue(it.ssoLinked)
        }

        offline = false
        push.refresh()
        settings.refresh()
        assertTrue(push.state.await { it.load == LoadState.Ready }.editable)
        assertTrue(settings.state.await { it.load == LoadState.Ready }.editable)
    }

    @Test
    fun saysSoWhenNothingIsKnownYet() = runBlocking<Unit> {
        val graph = graph()
        graph.account.login("anna", "password")
        offline = true
        assertNull(PushViewModel(graph).apply { refresh() }.state.await { it.load == LoadState.Offline }.settings)
        assertNull(SettingsViewModel(graph).apply { refresh() }.state.await { it.load == LoadState.Offline }.sessions)
    }

    @Test
    fun knowsServersWithoutNotifications() = runBlocking<Unit> {
        fcm = false
        val graph = graph()
        graph.account.login("anna", "password")
        PushViewModel(graph).apply { refresh() }.state.await { it.load == LoadState.Unsupported }
    }

    @Test
    fun goesBackToTheServerStateWhenSavingFails() = runBlocking<Unit> {
        val graph = graph()
        graph.account.login("anna", "password")
        graph.push.enable()
        val push = PushViewModel(graph).apply { refresh() }
        push.state.await { it.load == LoadState.Ready }
        offline = true
        push.setTurns(false)
        assertEquals(false, push.state.value.settings?.turns)
        val state = push.state.await { it.load == LoadState.Offline }
        assertEquals(true, state.settings?.turns)
        assertNotNull(state.message)
    }

    @Test
    fun forgetsTheSettingsWithTheAccount() = runBlocking<Unit> {
        val graph = graph()
        graph.account.login("anna", "password")
        PushViewModel(graph).apply { refresh() }.state.await { it.load == LoadState.Ready }
        SettingsViewModel(graph).apply { refresh() }.state.await { it.load == LoadState.Ready }
        assertNotNull(graph.account.settingsCache.push)
        graph.account.logout()
        assertNull(graph.account.settingsCache.push)
        assertNull(graph.account.settingsCache.signIn)
        assertNull(graph.account.settingsCache.sessions)
    }

    @Test
    fun sendsTheLanguageOnceTheServerIsBack() = runBlocking<Unit> {
        val graph = graph()
        graph.account.login("anna", "password")
        offline = true
        graph.account.setLanguage("de")
        runCatching { graph.account.sendLanguage() }
        assertEquals("de", graph.account.language.value)
        assertEquals("en", graph.account.user?.locale)

        offline = false
        // Also after a restart.
        graph().account.run {
            sendLanguage()
            assertEquals("de", user?.locale)
            sendLanguage()
        }
        assertEquals(listOf("""{"displayName":"Anna","avatar":"default","locale":"de"}"""), profiles)
    }
}
