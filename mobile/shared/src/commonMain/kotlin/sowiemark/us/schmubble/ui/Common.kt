package sowiemark.us.schmubble.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import coil3.compose.AsyncImage
import kotlinx.coroutines.CancellationException
import sowiemark.us.schmubble.AppGraph
import sowiemark.us.schmubble.api.ApiException
import sowiemark.us.schmubble.api.avatarUrl
import sowiemark.us.schmubble.ui.i18n.Message
import kotlin.time.Clock
import kotlin.time.Instant

/** Runs a server call; a 401 ends the session, other failures become a message. */
internal suspend fun AppGraph.call(onError: (Message) -> Unit, block: suspend () -> Unit) {
    try {
        block()
    } catch (e: CancellationException) {
        throw e
    } catch (e: ApiException) {
        if (e.unauthorized) account.expire()
        onError { error(e.code, e.message) }
    } catch (e: Exception) {
        onError { network }
    }
}

/** Minutes since an RFC 3339 time of the server, null when it cannot be read. */
internal fun minutesSince(time: String): Long? =
    runCatching { (Clock.System.now() - Instant.parse(time)).inWholeMinutes }.getOrNull()

/** The day of an RFC 3339 time, like 22.11.2026 in German and 2026-11-22 otherwise. */
internal fun day(time: String, language: String): String {
    val date = time.take(10)
    if (date.length != 10) return time
    val (year, month, dayOfMonth) = date.split("-")
    return if (language == "de") "${dayOfMonth.trimStart('0')}.${month.trimStart('0')}.$year" else date
}

/** The avatar of a player, loaded from the server; the initial while it loads. */
@Composable
fun Avatar(graph: AppGraph, name: String, initial: String, size: Dp = 40.dp, modifier: Modifier = Modifier) {
    Box(
        modifier.size(size).clip(CircleShape).background(MaterialTheme.colorScheme.surfaceVariant),
        contentAlignment = Alignment.Center,
    ) {
        Text(initial.take(1).uppercase(), style = MaterialTheme.typography.titleMedium)
        AsyncImage(
            model = graph.account.api().avatarUrl(name),
            contentDescription = null,
            contentScale = ContentScale.Crop,
            modifier = Modifier.size(size),
        )
    }
}
