package sowiemark.us.schmubble.android

import sowiemark.us.schmubble.core.Core
import sowiemark.us.schmubble.core.NativeCore

/** [NativeCore] over the gomobile binding of mobile/core in the bundled .aar. */
object GoNativeCore : NativeCore {
    override fun coreVersion(): Long = Core.coreVersion()

    override fun boardPresets(): String = Core.boardPresets()

    override fun loadLanguage(meta: ByteArray, dictionary: ByteArray): String = Core.loadLanguage(meta, dictionary)

    override fun isLoaded(dictionaryId: String): Boolean = Core.isLoaded(dictionaryId)

    override fun unloadLanguage(dictionaryId: String) = Core.unloadLanguage(dictionaryId)

    override fun preview(dictionaryId: String, request: String): String = Core.preview(dictionaryId, request)

    override fun solve(dictionaryId: String, request: String): String = Core.solve(dictionaryId, request)

    override fun newGame(dictionaryId: String, request: String): String = Core.newGame(dictionaryId, request)

    override fun play(dictionaryId: String, state: String, move: String): String = Core.play(dictionaryId, state, move)

    override fun previewMove(dictionaryId: String, state: String, placements: String): String =
        Core.previewMove(dictionaryId, state, placements)

    override fun botMove(dictionaryId: String, state: String, seed: Long): String = Core.botMove(dictionaryId, state, seed)

    override fun assist(dictionaryId: String, state: String): String = Core.assist(dictionaryId, state)
}
