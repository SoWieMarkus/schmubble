package sowiemark.us.schmubble.game

import app.cash.sqldelight.driver.jdbc.sqlite.JdbcSqliteDriver
import kotlinx.coroutines.test.runTest
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.jsonArray
import kotlinx.serialization.json.jsonObject
import okio.Path.Companion.toPath
import okio.fakefilesystem.FakeFileSystem
import sowiemark.us.schmubble.content.BundledContent
import sowiemark.us.schmubble.content.ContentKind
import sowiemark.us.schmubble.content.ContentRegistry
import sowiemark.us.schmubble.content.ContentStore
import sowiemark.us.schmubble.content.LanguageContent
import sowiemark.us.schmubble.content.Languages
import sowiemark.us.schmubble.content.Levels
import sowiemark.us.schmubble.content.Manifest
import sowiemark.us.schmubble.content.ManifestFile
import sowiemark.us.schmubble.content.contentId
import sowiemark.us.schmubble.core.GameCore
import sowiemark.us.schmubble.core.NativeCore
import sowiemark.us.schmubble.core.Placement
import sowiemark.us.schmubble.db.SchmubbleDatabase
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertIs
import kotlin.test.assertTrue
import kotlin.time.Clock
import kotlin.time.Instant

class CampaignTest {
    /** Scores a move with 10 points per tile, rejects moves on row 0. */
    private class FakeNative : NativeCore {
        override fun coreVersion() = 1L
        override fun boardPresets() = "[]"
        override fun loadLanguage(meta: ByteArray, dictionary: ByteArray) = contentId(dictionary)
        override fun isLoaded(dictionaryId: String) = false
        override fun unloadLanguage(dictionaryId: String) {}
        override fun preview(dictionaryId: String, request: String): String {
            val placements = Json.parseToJsonElement(request).jsonObject.getValue("placements").jsonArray
            val onRowZero = placements.any { it.jsonObject.getValue("row").toString() == "0" }
            return if (onRowZero) """{"valid":false,"error":{"code":"not_connected"}}"""
            else """{"valid":true,"score":${placements.size * 10},"words":[]}"""
        }
        override fun solve(dictionaryId: String, request: String) = "[]"
        override fun newGame(dictionaryId: String, request: String) = error("not used")
        override fun play(dictionaryId: String, state: String, move: String) = error("not used")
        override fun previewMove(dictionaryId: String, state: String, placements: String) = error("not used")
        override fun botMove(dictionaryId: String, state: String, seed: Long) = ""
        override fun assist(dictionaryId: String, state: String) = """{"hasMove":false,"bestScore":0}"""
    }

    private class StepClock : Clock {
        var now = Instant.fromEpochMilliseconds(1_000_000)
        override fun now() = now
    }

    private val files = mutableMapOf<String, ByteArray>()
    private val clock = StepClock()
    private val database = SchmubbleDatabase(JdbcSqliteDriver(JdbcSqliteDriver.IN_MEMORY).also { SchmubbleDatabase.Schema.create(it) })
    private val campaign: Campaign
    private val registry: ContentRegistry

    init {
        fun file(kind: String, language: String, content: String): ManifestFile {
            val bytes = content.encodeToByteArray()
            val id = contentId(bytes)
            val path = if (language.isEmpty()) "$kind/$id" else "$kind/$language/$id"
            files[path] = bytes
            return ManifestFile(id, bytes.size.toLong(), "/content/$path")
        }
        val dictionary = file(ContentKind.DICTIONARY, "de", "dawg")
        val levels = """{"language":"de","levels":[{"number":1,"preset":"default","board":"...","tiles":"","rack":"A_1|B_3",""" +
            """"thresholds":{"bronze":10,"silver":20,"gold":30,"champion":40},"moves":10,"positionId":"pos1","dictionaryId":"${dictionary.id}"}]}"""
        val manifest = Manifest(
            minCoreVersion = 1,
            languages = listOf(LanguageContent("de", dictionary, file(ContentKind.META, "de", """{"code":"de","alphabet":"AB"}"""), file(ContentKind.LEVELS, "de", levels))),
            bots = file(ContentKind.BOTS, "", "[]"),
        )
        files[BundledContent.MANIFEST] = Json.encodeToString(Manifest.serializer(), manifest).encodeToByteArray()
        registry = ContentRegistry(database, ContentStore(FakeFileSystem(), "/c".toPath()), { files.getValue(it) }, 1)
        val core = GameCore(FakeNative())
        val languages = Languages(registry, core)
        campaign = Campaign(database, languages, Levels(registry), core, clock)
    }

    private fun move(tiles: Int, row: Int = 7) = (0 until tiles).map { Placement(row, 7 + it, "A") }

    @Test
    fun recordsAttemptsAndKeepsTheBestMove() = runTest {
        registry.installBundled()
        val level = campaign.levels("de").single().level
        assertEquals(Medal.None, campaign.levels("de").single().medal)

        val first = assertIs<AttemptResult.Played>(campaign.play("de", level, move(2)))
        assertEquals(20, first.score)
        assertEquals(Medal.Silver, first.medal)
        assertTrue(first.newBest)

        clock.now = Instant.fromEpochMilliseconds(2_000_000)
        val weaker = assertIs<AttemptResult.Played>(campaign.play("de", level, move(1)))
        assertEquals(false, weaker.newBest)
        assertEquals(20, weaker.best.score)
        assertEquals(2, weaker.best.attempts)

        // An equal score later keeps the earlier move.
        clock.now = Instant.fromEpochMilliseconds(3_000_000)
        val equal = assertIs<AttemptResult.Played>(campaign.play("de", level, move(2)))
        assertEquals(Instant.fromEpochMilliseconds(1_000_000), equal.best.playedAt)

        val champion = assertIs<AttemptResult.Played>(campaign.play("de", level, move(4)))
        assertEquals(Medal.Champion, champion.best.medal)
        assertEquals(Medal.Champion, campaign.levels("de").single().medal)

        // Every valid move waits for the sync, with the dictionary it was checked with.
        val attempts = database.playQueries.unsyncedAttempts().executeAsList()
        assertEquals(4, attempts.size)
        assertEquals(4, attempts.map { it.attempt_id }.toSet().size)
        assertTrue(attempts.all { it.position_id == "pos1" && it.dictionary_id == level.dictionaryId })
        assertEquals(setOf(level.dictionaryId), campaign.pendingDictionaries())
    }

    @Test
    fun invalidMovesAreNotCounted() = runTest {
        registry.installBundled()
        val level = campaign.levels("de").single().level
        val result = assertIs<AttemptResult.Invalid>(campaign.play("de", level, move(2, row = 0)))
        assertEquals("not_connected", result.preview.error?.code)
        assertTrue(database.playQueries.unsyncedAttempts().executeAsList().isEmpty())
        assertEquals(null, campaign.levels("de").single().best)
    }

    @Test
    fun aBestOfAReplacedPositionIsDropped() = runTest {
        registry.installBundled()
        val level = campaign.levels("de").single().level
        // 40 points on the position the level had before it was replaced.
        val old = """[{"row":7,"column":7,"letter":"A"}]"""
        database.playQueries.ensureBest("de", 1, 40, old, 500_000, "old-position")
        assertEquals(null, campaign.levels("de").single().best)

        // The first move on the new position starts over.
        val played = assertIs<AttemptResult.Played>(campaign.play("de", level, move(1)))
        assertTrue(played.newBest)
        assertEquals(10, played.best.score)
        assertEquals(1, played.best.attempts)
        assertEquals(10, campaign.levels("de").single().best?.score)
    }
}
