package sowiemark.us.schmubble.core

import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.IO
import kotlinx.coroutines.withContext
import kotlinx.serialization.builtins.ListSerializer
import kotlinx.serialization.json.Json

internal val CoreJson = Json {
    ignoreUnknownKeys = true
    explicitNulls = false
}

/**
 * Typed access to the Go core. Every call runs on [dispatcher]: solving a
 * position can take a while, so it must never run on the main thread.
 * Rule violations are results with an error code, exceptions mean broken
 * input or a dictionary that is not loaded.
 */
class GameCore(
    private val native: NativeCore,
    private val dispatcher: CoroutineDispatcher = Dispatchers.Default,
) {
    /** Version of the core, compared with minCoreVersion of the content manifest. */
    val version: Int by lazy { native.coreVersion().toInt() }

    /** The boards a game can be played on, the default first. */
    val boardPresets: List<BoardPreset> by lazy {
        decode(ListSerializer(BoardPreset.serializer()), native.boardPresets())
    }

    suspend fun loadLanguage(meta: ByteArray, dictionary: ByteArray): String =
        withContext(Dispatchers.IO) { native.loadLanguage(meta, dictionary) }

    fun isLoaded(dictionaryId: String): Boolean = native.isLoaded(dictionaryId)

    fun unloadLanguage(dictionaryId: String) = native.unloadLanguage(dictionaryId)

    suspend fun preview(dictionaryId: String, request: PreviewRequest): PreviewResult = withContext(dispatcher) {
        decode(PreviewResult.serializer(), native.preview(dictionaryId, encode(PreviewRequest.serializer(), request)))
    }

    /** Legal moves of a position, best first. */
    suspend fun solve(dictionaryId: String, request: SolveRequest): List<SolvedMove> = withContext(dispatcher) {
        decode(ListSerializer(SolvedMove.serializer()), native.solve(dictionaryId, encode(SolveRequest.serializer(), request)))
    }

    suspend fun newGame(dictionaryId: String, request: NewGameRequest): GameState = withContext(dispatcher) {
        GameState(native.newGame(dictionaryId, encode(NewGameRequest.serializer(), request)))
    }

    suspend fun play(dictionaryId: String, state: GameState, move: MoveRequest): PlayResult = withContext(dispatcher) {
        val raw = decode(RawPlayResult.serializer(), native.play(dictionaryId, state.json, encode(MoveRequest.serializer(), move)))
        PlayResult(GameState(raw.state.toString()), raw.move, raw.error)
    }

    suspend fun previewMove(dictionaryId: String, state: GameState, placements: List<Placement>): PreviewResult =
        withContext(dispatcher) {
            val json = encode(ListSerializer(Placement.serializer()), placements)
            decode(PreviewResult.serializer(), native.previewMove(dictionaryId, state.json, json))
        }

    /** The move of the bot on turn, null when a human is on turn or the game is over. */
    suspend fun botMove(dictionaryId: String, state: GameState, seed: Long): MoveRequest? = withContext(dispatcher) {
        val raw = native.botMove(dictionaryId, state.json, seed)
        if (raw.isEmpty()) null else decode(MoveRequest.serializer(), raw)
    }

    /** How good the best placement of the player on turn is, and whether there is one. */
    suspend fun assist(dictionaryId: String, state: GameState): AssistResult = withContext(dispatcher) {
        decode(AssistResult.serializer(), native.assist(dictionaryId, state.json))
    }

    private fun <T> encode(serializer: kotlinx.serialization.SerializationStrategy<T>, value: T) =
        CoreJson.encodeToString(serializer, value)

    private fun <T> decode(deserializer: kotlinx.serialization.DeserializationStrategy<T>, raw: String) =
        CoreJson.decodeFromString(deserializer, raw)
}
