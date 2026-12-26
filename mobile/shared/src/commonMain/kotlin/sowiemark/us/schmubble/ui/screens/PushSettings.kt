package sowiemark.us.schmubble.ui.screens

import androidx.compose.foundation.layout.Row
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import sowiemark.us.schmubble.ui.PushViewModel
import sowiemark.us.schmubble.ui.i18n.LocalTexts
import sowiemark.us.schmubble.ui.kit.IconButton
import sowiemark.us.schmubble.ui.kit.Icons
import sowiemark.us.schmubble.ui.kit.ListRow
import sowiemark.us.schmubble.ui.kit.Schmubble
import sowiemark.us.schmubble.ui.kit.Switch
import sowiemark.us.schmubble.ui.kit.Text

/** What the player is notified about while the app is closed. Empty when the server or the device can not do that. */
@Composable
fun PushSettings(viewModel: PushViewModel) {
    val t = LocalTexts.current
    val state by viewModel.state.collectAsStateWithLifecycle()
    val settings = state.settings ?: return
    Toasts(state.message)
    SettingsCard(t.notifications) {
        SwitchRow(t.pushThisDevice, t.pushHint, state.enabled, viewModel::setEnabled, enabled = !state.busy)
        if (state.enabled) {
            SwitchRow(t.pushTurns, t.pushTurnsHint, settings.turns, viewModel::setTurns)
            settings.invites?.let { SwitchRow(t.pushInvites, t.pushInvitesHint, it, viewModel::setInvites) }
            SwitchRow(t.pushDaily, t.pushDailyHint, settings.daily, viewModel::setDaily)
            if (settings.daily) ListRow(
                title = t.pushDailyTime,
                trailing = {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        IconButton(Icons.ChevronLeft, { viewModel.moveDailyTime(-1) }, size = 40.dp)
                        Text(settings.dailyTime, style = Schmubble.type.bodyStrong)
                        IconButton(Icons.ChevronRight, { viewModel.moveDailyTime(1) }, size = 40.dp)
                    }
                },
            )
        }
    }
}

@Composable
private fun SwitchRow(title: String, hint: String, on: Boolean, onChange: (Boolean) -> Unit, enabled: Boolean = true) {
    ListRow(
        title = title,
        subtitle = hint,
        trailing = { Switch(on, onChange, label = title, enabled = enabled) },
    )
}
