package sowiemark.us.schmubble.ui

import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.Immutable
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.graphics.Color
import sowiemark.us.schmubble.game.Medal
import sowiemark.us.schmubble.game.Premium

/** Colors of the board and the tiles, the same as on the website (website/src/index.css). */
@Immutable
data class BoardColors(
    val cell: Color,
    val doubleLetter: Color,
    val tripleLetter: Color,
    val doubleWord: Color,
    val tripleWord: Color,
    val cellInk: Color,
    val tile: Color,
    val tileEdge: Color,
    val tileInk: Color,
    val draft: Color,
) {
    fun premium(premium: Premium): Color = when (premium) {
        Premium.None -> cell
        Premium.Start, Premium.DoubleWord -> doubleWord
        Premium.DoubleLetter -> doubleLetter
        Premium.TripleLetter -> tripleLetter
        Premium.TripleWord -> tripleWord
        Premium.Hole -> Color.Transparent
    }
}

private val LightBoard = BoardColors(
    cell = Color(0xFFF7F1E4),
    doubleLetter = Color(0xFFD3E5EC),
    tripleLetter = Color(0xFF86B4CB),
    doubleWord = Color(0xFFF1D3C8),
    tripleWord = Color(0xFFD98A70),
    cellInk = Color(0xFF5B5043),
    tile = Color(0xFFF3E3C3),
    tileEdge = Color(0xFFCFB07A),
    tileInk = Color(0xFF3A2D1F),
    draft = Color(0xFF2F6F62),
)

private val DarkBoard = BoardColors(
    cell = Color(0xFF17302A),
    doubleLetter = Color(0xFF24505A),
    tripleLetter = Color(0xFF3A7086),
    doubleWord = Color(0xFF5A3B33),
    tripleWord = Color(0xFF8E4D39),
    cellInk = Color(0xFFC4D0C7),
    tile = Color(0xFFECD8AE),
    tileEdge = Color(0xFFA9895A),
    tileInk = Color(0xFF2C2218),
    draft = Color(0xFF6FB3A3),
)

val LocalBoardColors = staticCompositionLocalOf { LightBoard }

fun medalColor(medal: Medal): Color = when (medal) {
    Medal.None -> Color(0xFF978B7B)
    Medal.Bronze -> Color(0xFFB0793C)
    Medal.Silver -> Color(0xFF8D99A3)
    Medal.Gold -> Color(0xFFD4A72C)
    Medal.Champion -> Color(0xFF2F6F62)
}

private val Light = lightColorScheme(
    primary = Color(0xFF2F6F62),
    onPrimary = Color.White,
    primaryContainer = Color(0xFFD8E9E3),
    onPrimaryContainer = Color(0xFF12382F),
    background = Color(0xFFF5F0E6),
    surface = Color(0xFFFFFCF5),
    surfaceVariant = Color(0xFFEFE8DA),
    onSurface = Color(0xFF2B2620),
    onSurfaceVariant = Color(0xFF6B6155),
    outline = Color(0xFFCBBDA4),
    error = Color(0xFFB3402E),
)

private val Dark = darkColorScheme(
    primary = Color(0xFF6FB3A3),
    onPrimary = Color(0xFF0E2A24),
    primaryContainer = Color(0xFF24504A),
    onPrimaryContainer = Color(0xFFD8E9E3),
    background = Color(0xFF0F211D),
    surface = Color(0xFF142925),
    surfaceVariant = Color(0xFF1C3530),
    onSurface = Color(0xFFE6EDE8),
    onSurfaceVariant = Color(0xFFA9B8B0),
    outline = Color(0xFF3B5A52),
    error = Color(0xFFE07A66),
)

@Composable
fun SchmubbleTheme(content: @Composable () -> Unit) {
    val dark = isSystemInDarkTheme()
    CompositionLocalProvider(LocalBoardColors provides if (dark) DarkBoard else LightBoard) {
        MaterialTheme(colorScheme = if (dark) Dark else Light, content = content)
    }
}
