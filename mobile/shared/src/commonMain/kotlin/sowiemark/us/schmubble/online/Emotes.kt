package sowiemark.us.schmubble.online

import kotlin.time.Duration.Companion.seconds

/**
 * The reactions players send each other in running online games, in picker
 * order, keyed as the server knows them (POST /games/{id}/emote). Emotes are
 * only pushed live, nothing is stored.
 */
object Emotes {
    val all: List<Pair<String, String>> = listOf(
        "clown" to "🤡",
        "skull" to "💀",
        "party" to "🎉",
        "smirk" to "😏",
        "fire" to "🔥",
        "hourglass" to "⏳",
        "mindblown" to "🤯",
        "muscle" to "💪",
        "hearteyes" to "😍",
    )

    /** How long a bubble stays, and how long the picker rests after sending, as on the server. */
    val shown = 3.seconds

    /** The emoji of a key, null for keys this version does not know. */
    fun emoji(key: String): String? = all.firstOrNull { it.first == key }?.second
}

/** An emote on the avatar of a player. [id] changes with every emote, so the bubble pops again. */
data class ShownEmote(val emoji: String, val id: Int)
