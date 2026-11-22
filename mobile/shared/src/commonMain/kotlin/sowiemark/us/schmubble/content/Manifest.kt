package sowiemark.us.schmubble.content

import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json
import okio.ByteString.Companion.toByteString

internal val ContentJson = Json { ignoreUnknownKeys = true }

/** Kinds of content files, the path segment after /content/. */
object ContentKind {
    const val DICTIONARY = "dictionaries"
    const val META = "meta"
    const val LEVELS = "levels"
    const val BOTS = "bots"
}

/** A file of the manifest, see FileResponse of internal/content. */
@Serializable
data class ManifestFile(val id: String, val size: Long, val url: String) {
    /** Path of the file below /content/, also its path in the store and the bundle. */
    val path: String get() = url.removePrefix("/content/")
}

@Serializable
data class LanguageContent(
    val code: String,
    val dictionary: ManifestFile,
    val meta: ManifestFile,
    val levels: ManifestFile? = null,
)

/** The content manifest, as served by GET /api/v1/content/manifest and bundled with the app. */
@Serializable
data class Manifest(
    val minCoreVersion: Int,
    val languages: List<LanguageContent>,
    val bots: ManifestFile,
) {
    /** Every file with its kind and language ("" for bots). */
    fun entries(): List<Entry> = buildList {
        add(Entry(ContentKind.BOTS, "", bots))
        for (l in languages) {
            add(Entry(ContentKind.DICTIONARY, l.code, l.dictionary))
            add(Entry(ContentKind.META, l.code, l.meta))
            l.levels?.let { add(Entry(ContentKind.LEVELS, l.code, it)) }
        }
    }

    data class Entry(val kind: String, val language: String, val file: ManifestFile)

    companion object {
        fun parse(raw: ByteArray): Manifest = ContentJson.decodeFromString(serializer(), raw.decodeToString())
    }
}

/** Content id of data, the same as content.ID of the server: 16 hex digits of SHA-256. */
fun contentId(data: ByteArray): String = data.toByteString().sha256().hex().substring(0, 16)
