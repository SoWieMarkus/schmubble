package sowiemark.us.schmubble.game

import sowiemark.us.schmubble.content.Level
import sowiemark.us.schmubble.content.Thresholds
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.time.Instant

class LevelSortTest {
    private fun summary(number: Int, medal: Medal?) = LevelSummary(
        Level(number, "", "", "", "", Thresholds(10, 20, 30, 40), 1, "", ""),
        medal?.let { Best(0, it, 1, emptyList(), Instant.fromEpochMilliseconds(0)) },
    )

    // 1 gold, 2 not played, 3 played without medal, 4 bronze, 5 champion, 6 gold
    private val levels = listOf(
        summary(4, Medal.Bronze),
        summary(1, Medal.Gold),
        summary(6, Medal.Gold),
        summary(2, null),
        summary(5, Medal.Champion),
        summary(3, Medal.None),
    )

    private fun List<LevelSummary>.numbers() = map { it.level.number }

    @Test
    fun byNumber() {
        assertEquals(listOf(1, 2, 3, 4, 5, 6), levels.sortedFor(LevelSort.Number).numbers())
    }

    @Test
    fun bestMedalsFirst() {
        assertEquals(listOf(5, 1, 6, 4, 2, 3), levels.sortedFor(LevelSort.Best).numbers())
    }

    @Test
    fun worstPlayedFirstAndNotPlayedLast() {
        assertEquals(listOf(3, 4, 1, 6, 5, 2), levels.sortedFor(LevelSort.Worst).numbers())
    }
}
