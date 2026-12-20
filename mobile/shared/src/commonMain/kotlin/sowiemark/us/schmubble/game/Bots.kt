package sowiemark.us.schmubble.game

import kotlinx.datetime.LocalDate
import kotlinx.datetime.TimeZone
import kotlinx.datetime.todayIn
import kotlinx.serialization.Serializable
import kotlinx.serialization.builtins.ListSerializer
import kotlinx.serialization.json.Json
import sowiemark.us.schmubble.content.ContentKind
import sowiemark.us.schmubble.content.ContentRegistry
import kotlin.time.Clock

/** A yearly window in which a bot can be invited, "MM-DD" both inclusive. It may wrap the new year. */
@Serializable
data class Season(val from: String, val to: String) {
    fun contains(date: LocalDate): Boolean {
        val day = date.toString().substring(5)
        return if (from <= to) day in from..to else day >= from || day <= to
    }
}

/** How a bot appears in games of one language; an empty [avatar] keeps the bot's own. */
@Serializable
data class Persona(val name: String, val avatar: String = "")

/** A computer opponent of the roster (assets/bots/bots.json). */
@Serializable
data class Bot(
    val id: String,
    val name: String,
    val level: String,
    val avatar: String = "",
    val skin: String = "",
    val season: Season? = null,
    val retired: Boolean = false,
    /** Personas by game language; games in other languages show the bot as it is. */
    val personas: Map<String, Persona> = emptyMap(),
) {
    fun availableOn(date: LocalDate): Boolean = !retired && (season?.contains(date) ?: true)

    /** The bot as it appears in games of [language]: with the name and avatar of its persona for it, if it has one. */
    fun forLanguage(language: String?): Bot {
        val p = personas[language] ?: return this
        return copy(name = p.name, avatar = p.avatar.ifEmpty { avatar })
    }
}

/** The roster of bots of the active content. */
class Bots(private val registry: ContentRegistry, private val clock: Clock = Clock.System) {
    private val json = Json { ignoreUnknownKeys = true }

    suspend fun all(): List<Bot> {
        val file = registry.active(ContentKind.BOTS) ?: return emptyList()
        return json.decodeFromString(ListSerializer(Bot.serializer()), registry.read(file).decodeToString())
    }

    /** Bots that can be invited today. */
    suspend fun available(): List<Bot> {
        val today = clock.todayIn(TimeZone.currentSystemDefault())
        return all().filter { it.availableOn(today) }
    }

    suspend fun byId(): Map<String, Bot> = all().associateBy { it.id }
}
