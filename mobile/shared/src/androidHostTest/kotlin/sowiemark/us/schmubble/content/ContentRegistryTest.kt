package sowiemark.us.schmubble.content

import app.cash.sqldelight.driver.jdbc.sqlite.JdbcSqliteDriver
import kotlinx.coroutines.test.runTest
import okio.Path.Companion.toPath
import okio.fakefilesystem.FakeFileSystem
import sowiemark.us.schmubble.db.SchmubbleDatabase
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFailsWith
import kotlin.test.assertFalse
import kotlin.test.assertIs
import kotlin.test.assertNotNull
import kotlin.test.assertNull
import kotlin.test.assertTrue

class ContentRegistryTest {
    /** A content source laid out like /content, built from file contents. */
    private class Files(dictionary: String, minCore: Int = 1) {
        val data = mutableMapOf<String, ByteArray>()
        val manifest: Manifest

        init {
            fun file(kind: String, language: String, content: String): ManifestFile {
                val bytes = content.encodeToByteArray()
                val id = contentId(bytes)
                val path = if (language.isEmpty()) "$kind/$id" else "$kind/$language/$id"
                data[path] = bytes
                return ManifestFile(id, bytes.size.toLong(), "/content/$path")
            }
            manifest = Manifest(
                minCoreVersion = minCore,
                languages = listOf(
                    LanguageContent(
                        code = "de",
                        dictionary = file(ContentKind.DICTIONARY, "de", dictionary),
                        meta = file(ContentKind.META, "de", "meta"),
                        levels = file(ContentKind.LEVELS, "de", "levels"),
                    ),
                ),
                bots = file(ContentKind.BOTS, "", "bots"),
            )
            data[BundledContent.MANIFEST] = ContentJson.encodeToString(Manifest.serializer(), manifest).encodeToByteArray()
        }

        val dictionaryId get() = manifest.languages.single().dictionary.id
    }

    private class FakeApi(val files: Files, val etag: String = "v1") : ContentApi {
        val requested = mutableListOf<String>()

        override suspend fun manifest(etag: String?): ContentApi.Fetched? =
            if (etag == this.etag) null else ContentApi.Fetched(files.data.getValue(BundledContent.MANIFEST), this.etag)

        override suspend fun file(file: ManifestFile): ByteArray {
            requested += file.path
            return files.data.getValue(file.path)
        }
    }

    private val fileSystem = FakeFileSystem()
    private val bundle = Files(dictionary = "AB BA")
    private val registry = ContentRegistry(
        database = SchmubbleDatabase(JdbcSqliteDriver(JdbcSqliteDriver.IN_MEMORY).also { SchmubbleDatabase.Schema.create(it) }),
        store = ContentStore(fileSystem, "/content".toPath()),
        bundled = BundledContent { path -> bundle.data.getValue(path) },
        coreVersion = 1,
    )

    @Test
    fun installsTheBundledSnapshot() = runTest {
        registry.installBundled()
        val dictionary = assertNotNull(registry.active(ContentKind.DICTIONARY, "de"))
        assertEquals(bundle.dictionaryId, dictionary.id)
        assertEquals("AB BA", registry.read(dictionary).decodeToString())
        assertEquals(4, registry.allActive().size)
        assertNotNull(registry.active(ContentKind.BOTS))

        // A second start does nothing.
        registry.installBundled()
        assertEquals(4, registry.allActive().size)
    }

    @Test
    fun syncDownloadsOnlyChangedFiles() = runTest {
        registry.installBundled()
        val api = FakeApi(Files(dictionary = "AB BA AA"))

        val outcome = assertIs<SyncOutcome.Updated>(registry.sync(api))
        assertEquals(listOf(ContentKind.DICTIONARY), outcome.files.map { it.kind })
        assertEquals(listOf("dictionaries/de/${api.files.dictionaryId}"), api.requested)
        assertEquals(api.files.dictionaryId, registry.active(ContentKind.DICTIONARY, "de")?.id)

        // The replaced dictionary stays installed for running games.
        assertNotNull(registry.installed(ContentKind.DICTIONARY, "de", bundle.dictionaryId))

        // The etag makes the next sync cheap.
        assertEquals(SyncOutcome.UpToDate, registry.sync(api))
    }

    @Test
    fun keepsItsFilesWhenTheServerNeedsANewerCore() = runTest {
        registry.installBundled()
        val outcome = registry.sync(FakeApi(Files(dictionary = "XY", minCore = 2)))
        assertEquals(SyncOutcome.UpdateRequired(2), outcome)
        assertEquals(bundle.dictionaryId, registry.active(ContentKind.DICTIONARY, "de")?.id)
    }

    @Test
    fun rejectsFilesThatDoNotMatchTheirId() = runTest {
        registry.installBundled()
        val files = Files(dictionary = "AB BA AA")
        files.data["dictionaries/de/${files.dictionaryId}"] = "tampered".encodeToByteArray()
        assertFailsWith<ContentIntegrityException> { registry.sync(FakeApi(files)) }
        assertEquals(bundle.dictionaryId, registry.active(ContentKind.DICTIONARY, "de")?.id)
    }

    @Test
    fun garbageCollectionKeepsReferencedDictionaries() = runTest {
        registry.installBundled()
        val first = Files(dictionary = "AB BA AA")
        registry.sync(FakeApi(first, etag = "v1"))
        registry.sync(FakeApi(Files(dictionary = "AB BA AA BB"), etag = "v2"))

        // The bundled dictionary is still used by a game, the first update by nothing.
        assertEquals(1, registry.collectGarbage(keepDictionaries = setOf(bundle.dictionaryId)))
        assertNotNull(registry.installed(ContentKind.DICTIONARY, "de", bundle.dictionaryId))
        assertNull(registry.installed(ContentKind.DICTIONARY, "de", first.dictionaryId))
        assertTrue(fileSystem.exists("/content/dictionaries/de/${bundle.dictionaryId}".toPath()))
        assertFalse(fileSystem.exists("/content/dictionaries/de/${first.dictionaryId}".toPath()))
    }

    @Test
    fun contentIdsMatchTheServer() {
        // content.ID("abc") of the server, see pkg/content/content_test.go.
        assertEquals("ba7816bf8f01cfea", contentId("abc".encodeToByteArray()))
    }
}
