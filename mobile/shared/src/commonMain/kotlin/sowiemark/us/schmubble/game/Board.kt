package sowiemark.us.schmubble.game

import sowiemark.us.schmubble.core.Placement

/** Bonus of a cell, from the layout codes of pkg/board. */
enum class Premium { None, Start, DoubleLetter, TripleLetter, DoubleWord, TripleWord, Hole }

/** A tile, on the board or on the rack. A placed joker carries the letter it stands for. */
data class Tile(val letter: String, val score: Int, val isJoker: Boolean = false) {
    /** A joker on the rack, before a letter is chosen. */
    val isBlankJoker: Boolean get() = isJoker && letter == JOKER_LETTER

    companion object {
        const val JOKER_LETTER = "*"
        val Joker = Tile(JOKER_LETTER, 0, isJoker = true)
    }
}

/** An empty board layout, decoded from board.Encode: one line per row, one character per cell. */
class BoardLayout(encoded: String) {
    val premiums: List<List<Premium>> = encoded.lines().filter { it.isNotEmpty() }.map { line ->
        line.map { code ->
            when (code) {
                'S' -> Premium.Start
                '1' -> Premium.DoubleLetter
                '2' -> Premium.TripleLetter
                '3' -> Premium.DoubleWord
                '4' -> Premium.TripleWord
                '#' -> Premium.Hole
                else -> Premium.None
            }
        }
    }
    val rows: Int get() = premiums.size
    val columns: Int get() = premiums.maxOfOrNull { it.size } ?: 0

    fun premium(row: Int, column: Int): Premium = premiums.getOrNull(row)?.getOrNull(column) ?: Premium.Hole
}

data class Cell(val row: Int, val column: Int)

/** Encodings of pkg/tiles and pkg/board. */
object Encoding {
    /** Decodes a tile like "A_1" or a joker like "E_0_*" (placed) or "*_0_*" (on the rack). */
    fun tile(encoded: String): Tile {
        val parts = encoded.split("_")
        require(parts.size in 2..3) { "invalid tile $encoded" }
        return Tile(parts[0], parts[1].toInt(), isJoker = parts.size == 3)
    }

    /** Decodes a rack or a list of tiles, separated by "|". */
    fun tiles(encoded: String): List<Tile> = encoded.split("|").filter { it.isNotEmpty() }.map(::tile)

    /** Decodes placements like "A_1@7_7|B_3@7_8" into the tiles on their cells. */
    fun placements(encoded: String): Map<Cell, Tile> = encoded.split("|").filter { it.isNotEmpty() }.associate { part ->
        val (tile, at) = part.split("@")
        val (row, column) = at.split("_").map { it.toInt() }
        Cell(row, column) to tile(tile)
    }
}

/** A tile the player put on the board but has not played yet. */
data class DraftTile(val rackIndex: Int, val cell: Cell, val tile: Tile)

/**
 * A move being built: which rack tiles lie on which cells. Jokers get the
 * letter the player chose. It only holds UI state, the core judges the move.
 */
data class Draft(val tiles: List<DraftTile> = emptyList()) {
    fun at(cell: Cell): DraftTile? = tiles.firstOrNull { it.cell == cell }

    fun uses(rackIndex: Int): Boolean = tiles.any { it.rackIndex == rackIndex }

    fun place(rackIndex: Int, cell: Cell, tile: Tile): Draft =
        Draft(tiles.filterNot { it.cell == cell || it.rackIndex == rackIndex } + DraftTile(rackIndex, cell, tile))

    fun remove(cell: Cell): Draft = Draft(tiles.filterNot { it.cell == cell })

    fun toPlacements(): List<Placement> =
        tiles.map { Placement(row = it.cell.row, column = it.cell.column, letter = it.tile.letter, isJoker = it.tile.isJoker) }

    val isEmpty: Boolean get() = tiles.isEmpty()

    /**
     * The cells whose tiles came onto the board since [previous], from the
     * rack or as a joker that got its letter. A tile that only moved to
     * another cell, or swapped with another, does not count.
     */
    fun arrivalsSince(previous: Draft): Set<Cell> {
        val before = previous.tiles.groupingBy { it.tile }.eachCount().toMutableMap()
        val known = previous.tiles.mapTo(HashSet()) { it.cell to it.tile }
        // Tiles that stayed on their cell use up their count first.
        for (t in tiles) if (t.cell to t.tile in known) before[t.tile] = (before[t.tile] ?: 0) - 1
        val arrivals = HashSet<Cell>()
        for (t in tiles) {
            if (t.cell to t.tile in known) continue
            val left = before[t.tile] ?: 0
            if (left > 0) before[t.tile] = left - 1 else arrivals += t.cell
        }
        return arrivals
    }

    /**
     * The tiles that swapped cells with another since [previous]: their new
     * cell to the one they came from. Both tiles of a swap are in it.
     */
    fun swapsSince(previous: Draft): Map<Cell, Cell> {
        val swaps = HashMap<Cell, Cell>()
        for (t in tiles) {
            val before = previous.at(t.cell) ?: continue
            if (before.tile == t.tile) continue
            val from = previous.tiles.firstOrNull { it.tile == t.tile && at(it.cell)?.tile == before.tile } ?: continue
            swaps[t.cell] = from.cell
        }
        return swaps
    }
}
