@file:OptIn(ExperimentalForeignApi::class, BetaInteropApi::class)

package sowiemark.us.schmubble.core

import kotlinx.cinterop.BetaInteropApi
import kotlinx.cinterop.CPointer
import kotlinx.cinterop.ExperimentalForeignApi
import kotlinx.cinterop.ObjCObjectVar
import kotlinx.cinterop.alloc
import kotlinx.cinterop.memScoped
import kotlinx.cinterop.ptr
import kotlinx.cinterop.value
import platform.Foundation.NSError
import sowiemark.us.schmubble.gocore.SchmubbleCoreBoardPresets
import sowiemark.us.schmubble.gocore.SchmubbleCoreBotMove
import sowiemark.us.schmubble.gocore.SchmubbleCoreCoreVersion
import sowiemark.us.schmubble.gocore.SchmubbleCoreIsLoaded
import sowiemark.us.schmubble.gocore.SchmubbleCoreLoadLanguage
import sowiemark.us.schmubble.gocore.SchmubbleCoreNewGame
import sowiemark.us.schmubble.gocore.SchmubbleCorePlay
import sowiemark.us.schmubble.gocore.SchmubbleCorePreview
import sowiemark.us.schmubble.gocore.SchmubbleCorePreviewMove
import sowiemark.us.schmubble.gocore.SchmubbleCoreSolve
import sowiemark.us.schmubble.gocore.SchmubbleCoreUnloadLanguage
import sowiemark.us.schmubble.toNSData

/** An error of the Go core, like the exception gomobile throws on Android. */
class CoreException(message: String) : Exception(message)

/** [NativeCore] over the gomobile binding of mobile/core in SchmubbleCore.xcframework. */
object GoNativeCore : NativeCore {
    override fun coreVersion(): Long = SchmubbleCoreCoreVersion()

    override fun boardPresets(): String = call { SchmubbleCoreBoardPresets(it) }

    override fun loadLanguage(meta: ByteArray, dictionary: ByteArray): String =
        call { SchmubbleCoreLoadLanguage(meta.toNSData(), dictionary.toNSData(), it) }

    override fun isLoaded(dictionaryId: String): Boolean = SchmubbleCoreIsLoaded(dictionaryId)

    override fun unloadLanguage(dictionaryId: String) = SchmubbleCoreUnloadLanguage(dictionaryId)

    override fun preview(dictionaryId: String, request: String): String =
        call { SchmubbleCorePreview(dictionaryId, request, it) }

    override fun solve(dictionaryId: String, request: String): String =
        call { SchmubbleCoreSolve(dictionaryId, request, it) }

    override fun newGame(dictionaryId: String, request: String): String =
        call { SchmubbleCoreNewGame(dictionaryId, request, it) }

    override fun play(dictionaryId: String, state: String, move: String): String =
        call { SchmubbleCorePlay(dictionaryId, state, move, it) }

    override fun previewMove(dictionaryId: String, state: String, placements: String): String =
        call { SchmubbleCorePreviewMove(dictionaryId, state, placements, it) }

    override fun botMove(dictionaryId: String, state: String, seed: Long): String =
        call { SchmubbleCoreBotMove(dictionaryId, state, seed, it) }

    /** Calls a function of the core that returns (string, error) in Go, its error becomes a [CoreException]. */
    private inline fun call(block: (CPointer<ObjCObjectVar<NSError?>>) -> String?): String = memScoped {
        val error = alloc<ObjCObjectVar<NSError?>>()
        val result = block(error.ptr)
        error.value?.let { throw CoreException(it.localizedDescription) }
        result.orEmpty()
    }
}
