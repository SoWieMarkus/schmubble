package sowiemark.us.schmubble.content

import io.ktor.client.HttpClient
import io.ktor.client.request.get
import io.ktor.client.request.header
import io.ktor.client.statement.bodyAsBytes
import io.ktor.http.HttpHeaders
import io.ktor.http.HttpStatusCode
import io.ktor.http.isSuccess
import okio.FileSystem
import okio.Path

/** The content snapshot shipped with the app, laid out like /content. */
fun interface BundledContent {
    /** Reads a file of the snapshot, for example "manifest.json". */
    fun read(path: String): ByteArray

    companion object {
        const val MANIFEST = "manifest.json"
    }
}

/** Installed content files in a directory, written atomically. */
class ContentStore(private val fileSystem: FileSystem, private val directory: Path) {
    fun read(path: String): ByteArray = fileSystem.read(directory / path) { readByteArray() }

    fun exists(path: String): Boolean = fileSystem.exists(directory / path)

    fun write(path: String, data: ByteArray) {
        val target = directory / path
        target.parent?.let { fileSystem.createDirectories(it) }
        val temp = target.parent!! / "${target.name}.tmp"
        fileSystem.write(temp) { write(data) }
        fileSystem.atomicMove(temp, target)
    }

    fun delete(path: String) = fileSystem.delete(directory / path, mustExist = false)
}

/** The content routes of the server. */
interface ContentApi {
    /** The manifest, or null when it did not change since [etag]. */
    suspend fun manifest(etag: String?): Fetched?

    suspend fun file(file: ManifestFile): ByteArray

    class Fetched(val raw: ByteArray, val etag: String?)
}

class ContentHttpException(val status: Int, url: String) : Exception("GET $url: HTTP $status")

/** [ContentApi] over HTTP. [baseUrl] is the server without /api/v1, like https://schmubble.example. */
class KtorContentApi(private val client: HttpClient, private val baseUrl: String) : ContentApi {
    private val api get() = baseUrl.trimEnd('/') + "/api/v1"

    override suspend fun manifest(etag: String?): ContentApi.Fetched? {
        val url = "$api/content/manifest"
        val response = client.get(url) { etag?.let { header(HttpHeaders.IfNoneMatch, it) } }
        if (response.status == HttpStatusCode.NotModified) return null
        if (!response.status.isSuccess()) throw ContentHttpException(response.status.value, url)
        return ContentApi.Fetched(response.bodyAsBytes(), response.headers[HttpHeaders.ETag])
    }

    override suspend fun file(file: ManifestFile): ByteArray {
        val url = api + file.url
        val response = client.get(url)
        if (!response.status.isSuccess()) throw ContentHttpException(response.status.value, url)
        return response.bodyAsBytes()
    }
}
