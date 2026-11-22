package sowiemark.us.schmubble.content

import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.IO
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.withContext
import sowiemark.us.schmubble.db.SchmubbleDatabase
import kotlin.time.Clock

/** An installed content file. */
data class InstalledFile(val kind: String, val language: String, val id: String, val size: Long) {
    val path: String get() = if (language.isEmpty()) "$kind/$id" else "$kind/$language/$id"
}

/** Outcome of [ContentRegistry.sync]. */
sealed interface SyncOutcome {
    /** The server has nothing new. */
    data object UpToDate : SyncOutcome

    /** New files were installed and are active now. */
    data class Updated(val files: List<InstalledFile>) : SyncOutcome

    /** The server's files need a newer core: the app keeps its files and should be updated. */
    data class UpdateRequired(val minCoreVersion: Int) : SyncOutcome
}

class ContentIntegrityException(path: String, expected: String, actual: String) :
    Exception("$path has content id $actual, expected $expected")

/**
 * The content files of the app: dictionaries, letters, levels and bots.
 *
 * The first start installs the snapshot bundled with the app, so everything
 * works offline. [sync] compares the server's manifest with what is
 * installed and downloads only changed files; every file is checked against
 * its content id before it becomes active. Replaced files stay installed
 * until [collectGarbage] finds nothing that still refers to them, because
 * running games keep their dictionary and unsent level attempts name theirs.
 */
class ContentRegistry(
    database: SchmubbleDatabase,
    private val store: ContentStore,
    private val bundled: BundledContent,
    private val coreVersion: Int,
    private val clock: Clock = Clock.System,
) {
    private val queries = database.contentQueries
    private val mutex = Mutex()

    /** The active file of a kind and language ("" for bots), null when none is installed. */
    fun active(kind: String, language: String = ""): InstalledFile? =
        queries.active(kind, language).executeAsOneOrNull()?.let { InstalledFile(it.kind, it.language, it.id, it.size) }

    /** Every active file. */
    fun allActive(): List<InstalledFile> =
        queries.allActive().executeAsList().map { InstalledFile(it.kind, it.language, it.id, it.size) }

    /** An installed file by id, also an inactive one. */
    fun installed(kind: String, language: String, id: String): InstalledFile? =
        queries.installed(kind, language, id).executeAsOneOrNull()?.let { InstalledFile(it.kind, it.language, it.id, it.size) }

    suspend fun read(file: InstalledFile): ByteArray = withContext(Dispatchers.IO) { store.read(file.path) }

    /**
     * Installs the bundled snapshot. It only does work on the first start and
     * after an app update brought a new snapshot.
     */
    suspend fun installBundled() = mutex.withLock {
        withContext(Dispatchers.IO) {
            val raw = bundled.read(BundledContent.MANIFEST)
            val manifestId = contentId(raw)
            if (setting(BUNDLED_MANIFEST) == manifestId) return@withContext
            val manifest = Manifest.parse(raw)
            apply(manifest) { entry -> bundled.read(entry.file.path) }
            queries.putSetting(BUNDLED_MANIFEST, manifestId)
            // The server may have newer files than the snapshot: fetch its
            // manifest again on the next sync instead of trusting the etag.
            queries.putSetting(MANIFEST_ETAG, "")
        }
    }

    /** Fetches the server's manifest and installs what changed. */
    suspend fun sync(api: ContentApi): SyncOutcome = mutex.withLock {
        val fetched = api.manifest(setting(MANIFEST_ETAG)?.ifEmpty { null }) ?: return@withLock SyncOutcome.UpToDate
        val manifest = Manifest.parse(fetched.raw)
        if (manifest.minCoreVersion > coreVersion) return@withLock SyncOutcome.UpdateRequired(manifest.minCoreVersion)
        val changed = apply(manifest) { entry -> api.file(entry.file) }
        fetched.etag?.let { queries.putSetting(MANIFEST_ETAG, it) }
        if (changed.isEmpty()) SyncOutcome.UpToDate else SyncOutcome.Updated(changed)
    }

    /**
     * Deletes inactive files nothing refers to anymore. [keepDictionaries]
     * are the dictionary ids of running games and unsent attempts. Returns
     * the number of deleted files.
     */
    suspend fun collectGarbage(keepDictionaries: Set<String>): Int = mutex.withLock {
        withContext(Dispatchers.IO) {
            var deleted = 0
            for (f in queries.inactive().executeAsList()) {
                if (f.kind == ContentKind.DICTIONARY && f.id in keepDictionaries) continue
                val file = InstalledFile(f.kind, f.language, f.id, f.size)
                store.delete(file.path)
                queries.remove(f.kind, f.language, f.id)
                deleted++
            }
            deleted
        }
    }

    /**
     * Installs the files of [manifest] that are missing, reading them with
     * [fetch], and makes all of them active. Returns the files that became
     * active.
     */
    private suspend fun apply(manifest: Manifest, fetch: suspend (Manifest.Entry) -> ByteArray): List<InstalledFile> {
        val now = clock.now().toEpochMilliseconds()
        for (entry in manifest.entries()) {
            val file = InstalledFile(entry.kind, entry.language, entry.file.id, entry.file.size)
            if (installed(file.kind, file.language, file.id) != null && store.exists(file.path)) continue
            val data = fetch(entry)
            val id = contentId(data)
            if (id != entry.file.id) throw ContentIntegrityException(entry.file.path, entry.file.id, id)
            withContext(Dispatchers.IO) { store.write(file.path, data) }
            queries.install(file.kind, file.language, file.id, data.size.toLong(), now)
        }
        val changed = mutableListOf<InstalledFile>()
        queries.transaction {
            for (entry in manifest.entries()) {
                val previous = active(entry.kind, entry.language)
                if (previous?.id == entry.file.id) continue
                queries.deactivate(entry.kind, entry.language)
                queries.activate(entry.kind, entry.language, entry.file.id)
                changed += InstalledFile(entry.kind, entry.language, entry.file.id, entry.file.size)
            }
        }
        return changed
    }

    private fun setting(key: String): String? = queries.setting(key).executeAsOneOrNull()

    private companion object {
        const val BUNDLED_MANIFEST = "bundled_manifest"
        const val MANIFEST_ETAG = "manifest_etag"
    }
}
