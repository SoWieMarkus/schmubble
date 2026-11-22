package sowiemark.us.schmubble.android

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.activity.viewModels
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import sowiemark.us.schmubble.ui.App
import sowiemark.us.schmubble.ui.DiagnosticsViewModel

class MainActivity : ComponentActivity() {
    private val diagnostics: DiagnosticsViewModel by viewModels {
        viewModelFactory { initializer { DiagnosticsViewModel((application as SchmubbleApplication).graph) } }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        enableEdgeToEdge()
        super.onCreate(savedInstanceState)
        setContent { App(diagnostics) }
    }
}
