package sowiemark.us.schmubble.online

import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.launch
import kotlinx.datetime.TimeZone
import sowiemark.us.schmubble.account.Account
import sowiemark.us.schmubble.account.AccountState
import sowiemark.us.schmubble.api.subscribePush
import sowiemark.us.schmubble.api.unsubscribePush
import sowiemark.us.schmubble.db.SchmubbleDatabase

/** The notifications of the platform. */
interface PushPlatform {
    /** False without a push service, for example without Google Play services. */
    val available: Boolean

    /** Whether the player allows the app to show notifications. */
    val permitted: Boolean

    /** Asks for the permission, returns whether it is given. */
    suspend fun requestPermission(): Boolean

    /** Registers this app at the push service, returns its address there. */
    suspend fun register(): String

    suspend fun unregister()

    /** Removes a shown notification, see Tag in internal/push. */
    fun cancel(tag: String)
}

/**
 * Notifications while the app is closed. Turning them on is a choice for the
 * device: it stays when another player logs in here. The server forgets the
 * device with its session, so every login announces it again.
 */
class PushNotifications(
    private val account: Account,
    private val platform: PushPlatform?,
    database: SchmubbleDatabase,
    private val scope: CoroutineScope,
) {
    private val settings = database.settingsQueries

    val available: Boolean get() = platform?.available == true

    /** Whether the player turned notifications on and the system shows them. */
    val enabled: Boolean get() = wanted && platform?.permitted == true

    private val wanted: Boolean get() = settings.get(ENABLED).executeAsOneOrNull() != null

    /** Announces the device after every start and login: its address or time zone may have changed. */
    fun start() {
        if (!available) return
        scope.launch {
            account.state.map { (it as? AccountState.LoggedIn)?.user?.id }.distinctUntilChanged().collect { if (it != null) renew() }
        }
    }

    /**
     * The push service registered the app, maybe with a new address. It says so
     * after every registration, so this must not register again.
     */
    fun registered(address: String) {
        scope.launch { renew(address) }
    }

    private suspend fun renew(address: String? = null) {
        if (!enabled || account.user == null) return
        try {
            subscribe(address)
        } catch (e: CancellationException) {
            throw e
        } catch (_: Exception) {
            // Offline or an older server: the next start tries again.
        }
    }

    /** Returns false when the player did not allow notifications. */
    suspend fun enable(): Boolean {
        val platform = platform ?: return false
        if (!platform.requestPermission()) return false
        subscribe()
        settings.put(ENABLED, "1")
        return true
    }

    suspend fun disable() {
        account.api().unsubscribePush()
        settings.remove(ENABLED)
        // The server does not use the address anymore, it may stay when this fails.
        try {
            platform?.unregister()
        } catch (e: CancellationException) {
            throw e
        } catch (_: Exception) {
        }
    }

    /** The player looks at what the notification is about. */
    fun cancel(tag: String) {
        platform?.cancel(tag)
    }

    private suspend fun subscribe(known: String? = null) {
        val address = known ?: checkNotNull(platform).register()
        account.api().subscribePush(address, TimeZone.currentSystemDefault().id)
    }

    companion object {
        private const val ENABLED = "push_enabled"
        const val DAILY_TAG = "daily"

        fun gameTag(id: Long) = "game-$id"
    }
}
