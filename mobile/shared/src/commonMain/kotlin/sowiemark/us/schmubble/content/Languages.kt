package sowiemark.us.schmubble.content

import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.serialization.Serializable
import sowiemark.us.schmubble.core.GameCore
import sowiemark.us.schmubble.core.Position

/**
 * Loads the dictionaries of the content registry into the Go core. A
 * dictionary is named by its content id everywhere, so a game started with
 * an older dictionary keeps using it after an update.
 */
class Languages(private val registry: ContentRegistry, private val core: GameCore) {
    private val mutex = Mutex()

    /** Codes of the languages with an active dictionary. */
    fun available(): List<String> =
        registry.allActive().filter { it.kind == ContentKind.DICTIONARY }.map { it.language }.sorted()

    /** Loads the active dictionary of [language] and returns its id. */
    suspend fun current(language: String): String {
        val dictionary = registry.active(ContentKind.DICTIONARY, language)
            ?: throw IllegalStateException("no dictionary for $language installed")
        return load(language, dictionary)
    }

    /**
     * Loads the dictionary [dictionaryId] of [language], also a replaced one
     * that is still installed. Returns null when it is no longer installed.
     */
    suspend fun withDictionary(language: String, dictionaryId: String): String? {
        val dictionary = registry.installed(ContentKind.DICTIONARY, language, dictionaryId) ?: return null
        return load(language, dictionary)
    }

    /** The letters of [language] in display order, the choices of a joker. */
    suspend fun alphabet(language: String): List<String> {
        val meta = registry.active(ContentKind.META, language) ?: return emptyList()
        val parsed = ContentJson.decodeFromString(LanguageMeta.serializer(), registry.read(meta).decodeToString())
        return parsed.alphabet.map { it.toString() }
    }

    private suspend fun load(language: String, dictionary: InstalledFile): String = mutex.withLock {
        if (core.isLoaded(dictionary.id)) return dictionary.id
        val meta = registry.active(ContentKind.META, language)
            ?: throw IllegalStateException("no letters for $language installed")
        val id = core.loadLanguage(registry.read(meta), registry.read(dictionary))
        check(id == dictionary.id) { "dictionary ${dictionary.id} of $language loaded as $id" }
        id
    }
}

/** The part of a letters file (language.Meta) the app needs. */
@Serializable
private data class LanguageMeta(val code: String, val alphabet: String)

@Serializable
data class Thresholds(val bronze: Int, val silver: Int, val gold: Int, val champion: Int)

/** A single player level, see pkg/level.Level. */
@Serializable
data class Level(
    val number: Int,
    val preset: String,
    val board: String,
    val tiles: String,
    val rack: String,
    val thresholds: Thresholds,
    val moves: Int,
    val positionId: String,
    val dictionaryId: String,
    val legacy: Boolean = false,
) {
    val position: Position get() = Position(board, tiles, rack)
}

@Serializable
data class LevelFile(val language: String, val levels: List<Level>)

/** The levels of the active levels file of each language. */
class Levels(private val registry: ContentRegistry) {
    private val mutex = Mutex()
    private val cache = mutableMapOf<String, Pair<String, LevelFile>>()

    /** The levels of [language], empty when it has none. */
    suspend fun list(language: String): List<Level> = mutex.withLock {
        val file = registry.active(ContentKind.LEVELS, language) ?: return emptyList()
        cache[language]?.takeIf { it.first == file.id }?.let { return it.second.levels }
        val parsed = ContentJson.decodeFromString(LevelFile.serializer(), registry.read(file).decodeToString())
        cache[language] = file.id to parsed
        parsed.levels
    }
}
