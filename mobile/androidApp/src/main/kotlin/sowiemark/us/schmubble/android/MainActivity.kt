package sowiemark.us.schmubble.android

import android.content.Intent
import android.graphics.Color
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.SystemBarStyle
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.activity.result.contract.ActivityResultContracts
import sowiemark.us.schmubble.ui.App

class MainActivity : ComponentActivity() {
    private val graph get() = (application as SchmubbleApplication).graph
    private val push get() = (application as SchmubbleApplication).push
    private val askPermission = registerForActivityResult(ActivityResultContracts.RequestPermission()) { push.onPermissionAnswer() }

    override fun onCreate(savedInstanceState: Bundle?) {
        enableEdgeToEdge()
        super.onCreate(savedInstanceState)
        push.askPermission = askPermission::launch
        // A recreated activity still has its old intent.
        if (savedInstanceState == null) openLink(intent)
        setContent {
            // The app can have another theme than the system, the bars follow the app.
            App(graph, onDarkTheme = { dark ->
                val style = if (dark) SystemBarStyle.dark(Color.TRANSPARENT) else SystemBarStyle.light(Color.TRANSPARENT, Color.TRANSPARENT)
                enableEdgeToEdge(statusBarStyle = style, navigationBarStyle = style)
            })
        }
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        openLink(intent)
    }

    override fun onDestroy() {
        // A recreated activity has set its own by now or does so next.
        if (isFinishing) push.askPermission = null
        super.onDestroy()
    }

    private fun openLink(intent: Intent) {
        intent.getStringExtra(FirebasePush.EXTRA_PATH)?.let { graph.openedPath.value = it }
        intent.dataString?.let { graph.openLink(it) }
    }
}
