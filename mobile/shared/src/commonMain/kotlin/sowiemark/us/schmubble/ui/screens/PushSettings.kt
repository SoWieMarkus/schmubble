package sowiemark.us.schmubble.ui.screens

import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.expandVertically
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.shrinkVertically
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.padding
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import sowiemark.us.schmubble.ui.PushViewModel
import sowiemark.us.schmubble.ui.i18n.LocalTexts
import sowiemark.us.schmubble.ui.kit.Card
import sowiemark.us.schmubble.ui.kit.Divider
import sowiemark.us.schmubble.ui.kit.IconButton
import sowiemark.us.schmubble.ui.kit.Icons
import sowiemark.us.schmubble.ui.kit.ListRow
import sowiemark.us.schmubble.ui.kit.Motion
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
    Divider()
    Card {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Text(t.notifications, Modifier.weight(1f), style = Schmubble.type.title.copy(fontSize = 20.sp))
            Switch(state.enabled, viewModel::setEnabled, label = t.notifications, enabled = !state.busy)
        }
        AnimatedVisibility(state.enabled, enter = expandVertically(Motion.tween()) + fadeIn(), exit = shrinkVertically(Motion.tween()) + fadeOut()) {
            Column(Modifier.padding(top = 8.dp)) {
                SwitchRow(t.pushTurns, settings.turns, viewModel::setTurns)
                settings.invites?.let { SwitchRow(t.pushInvites, it, viewModel::setInvites) }
                SwitchRow(t.pushDaily, settings.daily, viewModel::setDaily)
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
}

@Composable
private fun SwitchRow(title: String, on: Boolean, onChange: (Boolean) -> Unit) {
    ListRow(title, trailing = { Switch(on, onChange, label = title) })
}
