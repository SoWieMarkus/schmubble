package sowiemark.us.schmubble.android

import android.Manifest
import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.os.Build
import com.google.android.gms.tasks.Task
import com.google.firebase.FirebaseApp
import com.google.firebase.installations.FirebaseInstallations
import com.google.firebase.messaging.FirebaseMessaging
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.suspendCancellableCoroutine
import sowiemark.us.schmubble.online.PushPlatform
import kotlin.coroutines.resume
import kotlin.coroutines.resumeWithException

/** Notifications through Firebase Cloud Messaging. */
class FirebasePush(private val context: Context) : PushPlatform {
    private val manager = context.getSystemService(NotificationManager::class.java)

    /** Shows the permission dialog of the system, set by the activity. */
    var askPermission: ((String) -> Unit)? = null
    private var answer: CompletableDeferred<Unit>? = null

    // Firebase starts itself when the build had a google-services.json.
    override val available: Boolean get() = FirebaseApp.getApps(context).isNotEmpty()

    override val permitted: Boolean get() = manager.areNotificationsEnabled()

    override suspend fun requestPermission(): Boolean {
        val ask = askPermission
        // Before Android 13 only the system settings can turn them back on.
        if (permitted || ask == null || Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU) return permitted
        val waiting = CompletableDeferred<Unit>()
        answer = waiting
        ask(Manifest.permission.POST_NOTIFICATIONS)
        waiting.await()
        return permitted
    }

    fun onPermissionAnswer() {
        answer?.complete(Unit)
        answer = null
    }

    override suspend fun register(): String {
        FirebaseMessaging.getInstance().register().await()
        return FirebaseInstallations.getInstance().id.await()
    }

    override suspend fun unregister() {
        FirebaseMessaging.getInstance().unregister().await()
    }

    override fun cancel(tag: String) = manager.cancel(tag, ID)

    /** Shows a message of the server, see Message in internal/push. */
    fun show(data: Map<String, String>) {
        val title = data["title"] ?: return
        val tag = data["tag"].orEmpty()
        val (channel, name) = when (data["topic"]) {
            "daily" -> "daily" to R.string.channel_daily
            "invite" -> "invite" to R.string.channel_invite
            else -> "turn" to R.string.channel_turn
        }
        manager.createNotificationChannel(
            NotificationChannel(
                channel,
                context.getString(name),
                NotificationManager.IMPORTANCE_DEFAULT,
            ),
        )
        val open = Intent(context, MainActivity::class.java)
            .putExtra(EXTRA_PATH, data["path"])
            .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
        // The request code keeps the intents of different notifications apart.
        val tap = PendingIntent.getActivity(context, tag.hashCode(), open, PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE)
        val notification = Notification.Builder(context, channel)
            .setSmallIcon(R.drawable.ic_notification)
            .setColor(context.getColor(R.color.ic_launcher_background))
            .setContentTitle(title)
            .setContentText(data["body"])
            .setStyle(Notification.BigTextStyle().bigText(data["body"]))
            .setContentIntent(tap)
            .setAutoCancel(true)
            .build()
        manager.notify(tag, ID, notification)
    }

    companion object {
        /** The page a tapped notification opens. */
        const val EXTRA_PATH = "path"

        /** Notifications differ by their tag. */
        private const val ID = 1
    }
}

private suspend fun <T> Task<T>.await(): T = suspendCancellableCoroutine { continuation ->
    addOnCompleteListener { task ->
        val problem = task.exception
        when {
            problem != null -> continuation.resumeWithException(problem)
            task.isCanceled -> continuation.cancel()
            else -> continuation.resume(task.result)
        }
    }
}
