package sowiemark.us.schmubble.ui

import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.CancellationException
import sowiemark.us.schmubble.AppGraph
import sowiemark.us.schmubble.api.ApiException
import sowiemark.us.schmubble.api.avatarUrl
import sowiemark.us.schmubble.api.botAvatarUrl
import sowiemark.us.schmubble.ui.kit.Schmubble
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
fun Avatar(graph: AppGraph, name: String, initial: String, size: Dp = 40.dp, modifier: Modifier = Modifier, online: Boolean = false) {
    sowiemark.us.schmubble.ui.kit.Avatar(graph.account.api().avatarUrl(name), initial, size, modifier, online = online)
}

/** The avatar of a bot, tinted by its level like on the website. */
@Composable
fun BotAvatar(graph: AppGraph, id: String, name: String, level: String?, size: Dp = 40.dp, modifier: Modifier = Modifier) {
    val c = Schmubble.colors
    val tint = when (level) {
        "easy" -> c.primarySoft
        "hard" -> c.fgSubtle
        else -> c.surface3
    }
    sowiemark.us.schmubble.ui.kit.Avatar(graph.account.api().botAvatarUrl(id), name, size, modifier, tint = tint)
}
