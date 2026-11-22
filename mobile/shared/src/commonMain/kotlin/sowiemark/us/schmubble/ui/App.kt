package sowiemark.us.schmubble.ui

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle

/** Entry point of the shared UI. For now it is the diagnostics screen of the app skeleton. */
@Composable
fun App(viewModel: DiagnosticsViewModel) {
    MaterialTheme {
        Surface(modifier = Modifier.fillMaxSize()) {
            DiagnosticsScreen(viewModel)
        }
    }
}

@Composable
private fun DiagnosticsScreen(viewModel: DiagnosticsViewModel) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    Column(
        modifier = Modifier.fillMaxSize().safeDrawingPadding().padding(16.dp),
        verticalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        Text("schmubble", style = MaterialTheme.typography.headlineMedium)
        Text("Go core version ${state.coreVersion}", style = MaterialTheme.typography.bodyMedium)

        for (language in state.languages) {
            Card(modifier = Modifier.fillMaxWidth()) {
                Column(modifier = Modifier.padding(12.dp)) {
                    Text(language.code.uppercase(), style = MaterialTheme.typography.titleMedium)
                    Text("Dictionary ${language.dictionaryId}", fontFamily = FontFamily.Monospace)
                    Text("${language.levels} levels")
                }
            }
        }

        OutlinedTextField(
            value = state.serverUrl,
            onValueChange = viewModel::setServerUrl,
            label = { Text("Server") },
            singleLine = true,
            modifier = Modifier.fillMaxWidth(),
        )
        FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Button(onClick = viewModel::sync, enabled = !state.busy) { Text("Sync content") }
            Button(onClick = viewModel::solveFirstLevels, enabled = !state.busy) { Text("Solve level 1") }
            Button(onClick = viewModel::benchmarkJokers, enabled = !state.busy) { Text("Two jokers") }
            Button(onClick = viewModel::playBotGame, enabled = !state.busy) { Text("Bot game") }
        }
        if (state.busy) LinearProgressIndicator(modifier = Modifier.fillMaxWidth())

        LazyColumn(verticalArrangement = Arrangement.spacedBy(6.dp)) {
            items(state.log) { line ->
                Text(line, style = MaterialTheme.typography.bodySmall, fontFamily = FontFamily.Monospace)
            }
        }
    }
}
