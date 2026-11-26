package sowiemark.us.schmubble.ui.board

import androidx.compose.foundation.Canvas
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import sowiemark.us.schmubble.game.BoardLayout
import sowiemark.us.schmubble.game.Premium
import sowiemark.us.schmubble.ui.kit.Schmubble

/** A small picture of a board layout, for choosing a board. */
@Composable
fun MiniBoard(layout: String, modifier: Modifier = Modifier) {
    val board = remember(layout) { BoardLayout(layout) }
    val c = Schmubble.colors
    Canvas(modifier.aspectRatio(board.columns.toFloat() / board.rows)) {
        val cell = size.width / board.columns
        val gap = cell * 0.12f
        // The wood of the board below the cells, so a shaped board reads like the real one.
        drawRoundRect(c.board, cornerRadius = CornerRadius(cell * 0.4f))
        for (row in 0 until board.rows) {
            for (column in 0 until board.columns) {
                val premium = board.premium(row, column)
                if (premium == Premium.Hole) continue
                drawRoundRect(
                    c.premium(premium),
                    Offset(column * cell + gap / 2, row * cell + gap / 2),
                    Size(cell - gap, cell - gap),
                    CornerRadius(cell * 0.18f),
                )
            }
        }
    }
}
