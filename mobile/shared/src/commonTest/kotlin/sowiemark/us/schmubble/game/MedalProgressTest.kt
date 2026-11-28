package sowiemark.us.schmubble.game

import kotlin.test.Test
import kotlin.test.assertEquals

class MedalProgressTest {
    @Test
    fun isZeroWithoutLevels() {
        assertEquals(0f, medalProgress(emptyList()))
    }

    @Test
    fun isZeroWithoutAnyMedal() {
        assertEquals(0f, medalProgress(listOf(Medal.None, Medal.None)))
    }

    @Test
    fun isOneWithChampionEverywhere() {
        assertEquals(1f, medalProgress(listOf(Medal.Champion, Medal.Champion, Medal.Champion)))
    }

    @Test
    fun countsOneToFourPointsPerLevelOutOfFourPerLevel() {
        assertEquals(listOf(0, 1, 2, 3, 4), Medal.entries.map { it.points })
        // 1 + 2 + 3 + 4 + 0 = 10 of 20 points
        assertEquals(0.5f, medalProgress(listOf(Medal.Bronze, Medal.Silver, Medal.Gold, Medal.Champion, Medal.None)))
        // 1 of 8 points
        assertEquals(0.125f, medalProgress(listOf(Medal.Bronze, Medal.None)))
    }
}
