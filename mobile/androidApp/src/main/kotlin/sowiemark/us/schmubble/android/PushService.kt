package sowiemark.us.schmubble.android

import com.google.firebase.messaging.FirebaseMessagingService
import com.google.firebase.messaging.RemoteMessage

/** Receives the messages of the server, also while the app is closed. */
class PushService : FirebaseMessagingService() {
    private val app get() = application as SchmubbleApplication

    override fun onMessageReceived(message: RemoteMessage) {
        // Sent just before the player opened the app or logged out.
        if (app.graph.realtime.foreground.value || app.graph.account.user == null) return
        app.push.show(message.data)
    }

    /** After every registration, and when Firebase gave the app a new id. */
    override fun onRegistered(installationId: String) = app.graph.push.registered(installationId)
}
