package sowiemark.us.schmubble.ui.screens

import kotlin.test.Test
import kotlin.test.assertFalse
import kotlin.test.assertTrue

class SixSevenTest {
    @Test
    fun placeMoveScoringSixtySevenCelebrates() = assertTrue(isSixSeven(place = true, score = 67, total = 120))

    @Test
    fun placeMoveReachingSixtySevenCelebrates() = assertTrue(isSixSeven(place = true, score = 12, total = 67))

    @Test
    fun otherScoresStayQuiet() = assertFalse(isSixSeven(place = true, score = 66, total = 68))

    @Test
    fun otherMoveTypesStayQuiet() = assertFalse(isSixSeven(place = false, score = 0, total = 67))
}
