package sowiemark.us.schmubble.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import coil3.compose.AsyncImage
import kotlinx.coroutines.CancellationException
import sowiemark.us.schmubble.AppGraph
import sowiemark.us.schmubble.api.ApiException
import sowiemark.us.schmubble.api.avatarUrl
import sowiemark.us.schmubble.api.botAvatarUrl
import sowiemark.us.schmubble.api.flagUrl
import sowiemark.us.schmubble.ui.kit.Schmubble
import sowiemark.us.schmubble.ui.kit.Text
import sowiemark.us.schmubble.ui.i18n.LocalTexts
import sowiemark.us.schmubble.ui.i18n.Message
import sowiemark.us.schmubble.ui.i18n.Texts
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
        onError(problemMessage(e))
    } catch (e: Exception) {
        onError(problemMessage(e))
    }
}

/** How far the settings of the server are loaded. */
enum class LoadState {
    Loading,
    Ready,

    /** The server could not be reached: what is known stays, but can not be changed. */
    Offline,

    /** The server does not offer this. */
    Unsupported,
}

/** Like [call], and tells whether the server was there to answer. */
internal suspend fun AppGraph.reach(onError: (Message) -> Unit = {}, block: suspend () -> Unit): Boolean {
    var reached = true
    call(onError) {
        try {
            block()
        } catch (e: CancellationException) {
            throw e
        } catch (e: ApiException) {
            // 502 to 504 come from the proxy in front of a server that is down.
            reached = e.status !in 502..504
            throw e
        } catch (e: Exception) {
            reached = false
            throw e
        }
    }
    return reached
}

internal fun problemMessage(e: Exception): Message =
    if (e is ApiException) ({ error(e.code, e.message) }) else ({ network })

/** Minutes since an RFC 3339 time of the server, null when it cannot be read. */
internal fun minutesSince(time: String): Long? =
    runCatching { (Clock.System.now() - Instant.parse(time)).inWholeMinutes }.getOrNull()

/** "24 December 2026" in the UI language, for a YYYY-MM-DD date or an RFC 3339 time. Anything else stays as it is. */
internal fun longDate(t: Texts, date: String, year: Boolean = true): String {
    val parts = date.take(10).split("-")
    if (parts.size != 3) return date
    val month = parts[1].toIntOrNull()?.let { t.months.getOrNull(it - 1) } ?: return date
    val day = parts[2].toIntOrNull() ?: return date
    return t.dayMonth(day, month) + if (year) " ${parts[0]}" else ""
}

/** The avatar of a player, loaded from the server; the initial while it loads. */
@Composable
fun Avatar(graph: AppGraph, name: String, initial: String, size: Dp = 40.dp, modifier: Modifier = Modifier, online: Boolean? = null) {
    val t = LocalTexts.current
    val status = online?.let { if (it) t.online else t.offline }
    sowiemark.us.schmubble.ui.kit.Avatar(graph.account.api().avatarUrl(name), initial, size, modifier, online = online, status = status)
}

/** The avatar of a bot, tinted by its level like on the website. [badge] marks it as a bot where humans show their online dot. */
@Composable
fun BotAvatar(
    graph: AppGraph,
    id: String,
    name: String,
    level: String?,
    size: Dp = 40.dp,
    modifier: Modifier = Modifier,
    badge: Boolean = false,
    /** The language of the game: the bot may have a persona for it. */
    language: String? = null,
) {
    val c = Schmubble.colors
    val tint = when (level) {
        "easy" -> c.primarySoft
        "hard" -> c.fgSubtle
        "expert" -> c.fgMuted
        else -> c.surface3
    }
    val status = if (badge) LocalTexts.current.botBadge else null
    sowiemark.us.schmubble.ui.kit.Avatar(graph.account.api().botAvatarUrl(id, language), name, size, modifier, tint = tint, bot = badge, status = status)
}

/** The flag of a game language, like on the website; the language code while it loads or without a connection. */
@Composable
fun LanguageFlag(graph: AppGraph, language: String, modifier: Modifier = Modifier) {
    val c = Schmubble.colors
    val shape = RoundedCornerShape(2.dp)
    Box(modifier.size(width = 20.dp, height = 14.dp).clip(shape).background(c.surface2), contentAlignment = Alignment.Center) {
        Text(
            language.uppercase(),
            style = Schmubble.type.caption.copy(fontSize = 8.sp, lineHeight = 8.sp, fontWeight = FontWeight.SemiBold),
            color = c.fgMuted,
            maxLines = 1,
        )
        AsyncImage(graph.account.api().flagUrl(language), contentDescription = language, contentScale = ContentScale.Crop, modifier = Modifier.fillMaxSize())
    }
}
