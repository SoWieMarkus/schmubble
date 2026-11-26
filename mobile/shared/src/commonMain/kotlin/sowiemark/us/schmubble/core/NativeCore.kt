package sowiemark.us.schmubble.core

/**
 * The Go core of package mobile/core, as gomobile binds it: every structured
 * value is a JSON string. Each platform implements it by delegating to its
 * binding (the .aar on Android). Use [GameCore] for typed access.
 */
interface NativeCore {
    fun coreVersion(): Long

    /** The board presets as a JSON array of {name, layout}. */
    fun boardPresets(): String

    /** Loads a language from its letters file and dictionary, returns the dictionary id. */
    fun loadLanguage(meta: ByteArray, dictionary: ByteArray): String

    fun isLoaded(dictionaryId: String): Boolean

    fun unloadLanguage(dictionaryId: String)

    fun preview(dictionaryId: String, request: String): String

    fun solve(dictionaryId: String, request: String): String

    fun newGame(dictionaryId: String, request: String): String

    fun play(dictionaryId: String, state: String, move: String): String

    fun previewMove(dictionaryId: String, state: String, placements: String): String

    /** The move of the bot on turn, an empty string when no bot is on turn. */
    fun botMove(dictionaryId: String, state: String, seed: Long): String

    /** The help for the player on turn in an offline game, see [AssistResult]. */
    fun assist(dictionaryId: String, state: String): String
}
