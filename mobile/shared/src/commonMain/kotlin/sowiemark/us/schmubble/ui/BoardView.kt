package sowiemark.us.schmubble.ui

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.grid.GridCells
import androidx.compose.foundation.lazy.grid.LazyVerticalGrid
import androidx.compose.foundation.lazy.grid.items
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import sowiemark.us.schmubble.game.BoardLayout
import sowiemark.us.schmubble.game.Cell
import sowiemark.us.schmubble.game.Draft
import sowiemark.us.schmubble.game.Premium
import sowiemark.us.schmubble.game.Tile
import sowiemark.us.schmubble.ui.i18n.LocalTexts

private fun premiumLabel(premium: Premium): String = when (premium) {
    Premium.Start -> "★"
    Premium.DoubleLetter -> "2L"
    Premium.TripleLetter -> "3L"
    Premium.DoubleWord -> "2W"
    Premium.TripleWord -> "3W"
    else -> ""
}

/**
 * The board: premium cells, the tiles played so far, the draft of the
 * current move and the cells of the last move. Tapping a cell calls
 * [onCellClick]; the board scales to the available width.
 */
@Composable
fun BoardView(
    layout: BoardLayout,
    tiles: Map<Cell, Tile>,
    draft: Draft,
    modifier: Modifier = Modifier,
    highlighted: Set<Cell> = emptySet(),
    /** Labels of premium cells; off for small previews. */
    showLabels: Boolean = true,
    onCellClick: ((Cell) -> Unit)? = null,
) {
    val colors = LocalBoardColors.current
    BoxWithConstraints(modifier.fillMaxWidth().aspectRatio(layout.columns.toFloat() / layout.rows)) {
        val cellSize: Dp = maxWidth / layout.columns
        Column {
            for (row in 0 until layout.rows) {
                Row {
                    for (column in 0 until layout.columns) {
                        val cell = Cell(row, column)
                        val premium = layout.premium(row, column)
                        val draftTile = draft.at(cell)?.tile
                        val tile = draftTile ?: tiles[cell]
                        Box(
                            modifier = Modifier
                                .size(cellSize)
                                .padding(0.5.dp)
                                .background(colors.premium(premium), RoundedCornerShape(2.dp))
                                .then(if (onCellClick != null && premium != Premium.Hole) Modifier.clickable { onCellClick(cell) } else Modifier),
                            contentAlignment = Alignment.Center,
                        ) {
                            when {
                                tile != null -> TileView(
                                    tile = tile,
                                    size = cellSize,
                                    outline = when {
                                        draftTile != null -> colors.draft
                                        cell in highlighted -> colors.tripleWord
                                        else -> null
                                    },
                                )
                                showLabels && premium != Premium.None && premium != Premium.Hole -> Text(
                                    premiumLabel(premium),
                                    fontSize = (cellSize.value * 0.32f).sp,
                                    color = colors.cellInk,
                                )
                            }
                        }
                    }
                }
            }
        }
    }
}

/** A tile with its letter and points. A joker shows its letter without points. */
@Composable
fun TileView(tile: Tile, size: Dp, modifier: Modifier = Modifier, outline: androidx.compose.ui.graphics.Color? = null, selected: Boolean = false) {
    val colors = LocalBoardColors.current
    val border = when {
        selected -> BorderStroke(3.dp, MaterialTheme.colorScheme.primary)
        outline != null -> BorderStroke(2.dp, outline)
        else -> BorderStroke(1.dp, colors.tileEdge)
    }
    Box(
        modifier = modifier
            .size(size)
            .padding(1.dp)
            .background(colors.tile, RoundedCornerShape(size * 0.15f))
            .border(border, RoundedCornerShape(size * 0.15f)),
    ) {
        Text(
            text = if (tile.isBlankJoker) "" else tile.letter,
            modifier = Modifier.align(Alignment.Center),
            fontSize = (size.value * 0.5f).sp,
            fontWeight = FontWeight.SemiBold,
            color = if (tile.isJoker && !tile.isBlankJoker) colors.draft else colors.tileInk,
        )
        if (!tile.isJoker) {
            Text(
                text = tile.score.toString(),
                modifier = Modifier.align(Alignment.BottomEnd).padding(end = size * 0.08f, bottom = size * 0.02f),
                fontSize = (size.value * 0.22f).sp,
                color = colors.tileInk,
            )
        }
    }
}

/** The rack. Tiles on the board in the current draft are left out; tapping selects a tile. */
@Composable
fun RackView(rack: List<Tile>, draft: Draft, selected: Int?, onTileClick: (Int) -> Unit, modifier: Modifier = Modifier) {
    BoxWithConstraints(modifier.fillMaxWidth()) {
        val size = minOf(maxWidth / 7, 56.dp)
        Row(horizontalArrangement = Arrangement.spacedBy(2.dp, Alignment.CenterHorizontally), modifier = Modifier.fillMaxWidth()) {
            rack.forEachIndexed { index, tile ->
                if (!draft.uses(index)) {
                    TileView(tile, size, Modifier.clickable { onTileClick(index) }, selected = index == selected)
                }
            }
        }
    }
}

/** Lets the player pick the letter a joker stands for. */
@Composable
fun JokerPicker(alphabet: List<String>, onPick: (String) -> Unit, onDismiss: () -> Unit) {
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text(LocalTexts.current.jokerTitle) },
        text = {
            LazyVerticalGrid(columns = GridCells.Adaptive(44.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                items(alphabet) { letter ->
                    TileView(Tile(letter, 0, isJoker = true), 44.dp, Modifier.clickable { onPick(letter) })
                }
            }
        },
        confirmButton = {},
        dismissButton = { TextButton(onClick = onDismiss) { Text(LocalTexts.current.cancel) } },
    )
}
