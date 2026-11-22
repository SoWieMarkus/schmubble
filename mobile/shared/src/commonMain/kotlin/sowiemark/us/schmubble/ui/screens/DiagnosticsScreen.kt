package sowiemark.us.schmubble.ui.screens

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import sowiemark.us.schmubble.ui.DiagnosticsViewModel
import sowiemark.us.schmubble.ui.i18n.LocalTexts
import sowiemark.us.schmubble.ui.kit.Button
import sowiemark.us.schmubble.ui.kit.ButtonSize
import sowiemark.us.schmubble.ui.kit.ButtonVariant
import sowiemark.us.schmubble.ui.kit.Card
import sowiemark.us.schmubble.ui.kit.ProgressBar
import sowiemark.us.schmubble.ui.kit.Schmubble
import sowiemark.us.schmubble.ui.kit.Text
import sowiemark.us.schmubble.ui.kit.TextField
import sowiemark.us.schmubble.ui.shell.Page

@Composable
fun DiagnosticsScreen(viewModel: DiagnosticsViewModel, onBack: () -> Unit) {
    val t = LocalTexts.current
    val state by viewModel.state.collectAsStateWithLifecycle()
    val mono = Schmubble.type.caption.copy(fontFamily = FontFamily.Monospace)
    Page(t.diagnostics, subtitle = "Go core version ${state.coreVersion}", onBack = onBack, tabbed = false) {
        for (language in state.languages) {
            Card {
                Text(t.languageName(language.code), style = Schmubble.type.heading)
                Text("Dictionary ${language.dictionaryId}", style = mono, color = Schmubble.colors.fgMuted)
                Text("${language.levels} levels", style = Schmubble.type.small)
            }
        }
        TextField(state.serverUrl, viewModel::setServerUrl, label = t.server)
        FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Button("Sync content", viewModel::sync, size = ButtonSize.Sm, variant = ButtonVariant.Secondary, enabled = !state.busy)
            Button("Solve level 1", viewModel::solveFirstLevels, size = ButtonSize.Sm, variant = ButtonVariant.Secondary, enabled = !state.busy)
            Button("Two jokers", viewModel::benchmarkJokers, size = ButtonSize.Sm, variant = ButtonVariant.Secondary, enabled = !state.busy)
            Button("Bot game", viewModel::playBotGame, size = ButtonSize.Sm, variant = ButtonVariant.Secondary, enabled = !state.busy)
        }
        if (state.busy) ProgressBar(0.6f)
        for (line in state.log) Text(line, style = mono)
    }
}
