@file:OptIn(ExperimentalForeignApi::class)

package sowiemark.us.schmubble.core

import kotlinx.cinterop.ExperimentalForeignApi
import sowiemark.us.schmubble.gocore.SchmubbleCallAssist
import sowiemark.us.schmubble.gocore.SchmubbleCallBoardPresets
import sowiemark.us.schmubble.gocore.SchmubbleCallBotMove
import sowiemark.us.schmubble.gocore.SchmubbleCallLoadLanguage
import sowiemark.us.schmubble.gocore.SchmubbleCallNewGame
import sowiemark.us.schmubble.gocore.SchmubbleCallPlay
import sowiemark.us.schmubble.gocore.SchmubbleCallPreview
import sowiemark.us.schmubble.gocore.SchmubbleCallPreviewMove
import sowiemark.us.schmubble.gocore.SchmubbleCallSolve
import sowiemark.us.schmubble.gocore.SchmubbleCoreCoreVersion
import sowiemark.us.schmubble.gocore.SchmubbleCoreIsLoaded
import sowiemark.us.schmubble.gocore.SchmubbleCoreUnloadLanguage
import sowiemark.us.schmubble.toNSData

/** An error of the Go core, like the exception gomobile throws on Android. */
class CoreException(message: String) : Exception(message)

/**
 * [NativeCore] over the gomobile binding of mobile/core in
 * SchmubbleCore.xcframework. Functions that can fail go through the
 * SchmubbleCall wrappers of schmubbleCore.def.
 */
object GoNativeCore : NativeCore {
    override fun coreVersion(): Long = SchmubbleCoreCoreVersion()

    override fun boardPresets(): String = result(SchmubbleCallBoardPresets())

    override fun loadLanguage(meta: ByteArray, dictionary: ByteArray): String =
        result(SchmubbleCallLoadLanguage(meta.toNSData(), dictionary.toNSData()))

    override fun isLoaded(dictionaryId: String): Boolean = SchmubbleCoreIsLoaded(dictionaryId)

    override fun unloadLanguage(dictionaryId: String) = SchmubbleCoreUnloadLanguage(dictionaryId)

    override fun preview(dictionaryId: String, request: String): String =
        result(SchmubbleCallPreview(dictionaryId, request))

    override fun solve(dictionaryId: String, request: String): String =
        result(SchmubbleCallSolve(dictionaryId, request))

    override fun newGame(dictionaryId: String, request: String): String =
        result(SchmubbleCallNewGame(dictionaryId, request))

    override fun play(dictionaryId: String, state: String, move: String): String =
        result(SchmubbleCallPlay(dictionaryId, state, move))

    override fun previewMove(dictionaryId: String, state: String, placements: String): String =
        result(SchmubbleCallPreviewMove(dictionaryId, state, placements))

    override fun botMove(dictionaryId: String, state: String, seed: Long): String =
        result(SchmubbleCallBotMove(dictionaryId, state, seed))

    override fun assist(dictionaryId: String, state: String): String =
        result(SchmubbleCallAssist(dictionaryId, state))

    /** The result of a wrapper: [result] on success, ["", message] on an error of the core. */
    private fun result(call: List<*>?): String {
        val values = call.orEmpty()
        if (values.size > 1) throw CoreException(values[1] as? String ?: "error")
        return values.firstOrNull() as? String ?: ""
    }
}
