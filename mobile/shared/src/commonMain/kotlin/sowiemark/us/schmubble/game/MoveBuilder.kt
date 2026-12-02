package sowiemark.us.schmubble.game

/**
 * The UI state of a move being built: the rack, the draft on the board,
 * the selected rack tile and a joker waiting for its letter.
 *
 * Tiles get on the board by dragging them there, or by tapping a rack tile
 * and then a cell. Draft tiles can be dragged to another cell or back onto
 * the rack, where the order of the tiles can be changed too. Every change
 * returns a new builder.
 */
data class MoveBuilder(
    val rack: List<Tile>,
    val draft: Draft = Draft(),
    val selected: Int? = null,
    /** A joker was put on this cell and waits for its letter. */
    val pendingJoker: PendingJoker? = null,
    /**
     * A stable id for every rack slot, moved along when the order changes,
     * so the UI can animate a tile from its old place to its new one.
     */
    val ids: List<Int> = rack.indices.toList(),
    /** Ids of the tiles just drawn from the bag, they rise into the rack. */
    val drawn: Set<Int> = emptySet(),
) {
    data class PendingJoker(val rackIndex: Int, val cell: Cell)

    /** The rack indices of the tiles that are not on the board, in rack order. */
    val free: List<Int> get() = rack.indices.filter { !draft.uses(it) }

    fun selectRack(index: Int): MoveBuilder = copy(selected = if (selected == index) null else index)

    /**
     * Handles a tap on [cell]. [occupied] tells whether a played tile lies
     * there; such cells are ignored.
     */
    fun tapCell(cell: Cell, occupied: Boolean): MoveBuilder {
        if (draft.at(cell) != null) return copy(draft = draft.remove(cell))
        if (occupied) return this
        val index = selected ?: return this
        return placeAt(index, cell, occupied = false).let { if (it.pendingJoker != null) it else it.copy(selected = it.nextSelection(index)) }
    }

    /**
     * Puts the rack tile [rackIndex] on [cell], for a drop. A draft tile that
     * lay there goes back to the rack; a blank joker first asks for its letter.
     */
    fun placeAt(rackIndex: Int, cell: Cell, occupied: Boolean): MoveBuilder {
        if (occupied || rackIndex !in rack.indices) return this
        val tile = rack[rackIndex]
        if (tile.isBlankJoker) return copy(pendingJoker = PendingJoker(rackIndex, cell), selected = null)
        return copy(draft = draft.place(rackIndex, cell, tile), selected = null)
    }

    /** Moves a draft tile to another cell; two draft tiles swap their cells. */
    fun moveDraft(from: Cell, to: Cell, occupied: Boolean): MoveBuilder {
        val moving = draft.at(from) ?: return this
        if (from == to || occupied) return this
        val other = draft.at(to)
        val tiles = draft.tiles.filterNot { it.cell == from || it.cell == to } +
            listOfNotNull(other?.copy(cell = from), moving.copy(cell = to))
        return copy(draft = Draft(tiles), selected = null)
    }

    /**
     * Takes the draft tile on [cell] back. With [at], a position among the
     * free rack tiles, it lands there.
     */
    fun returnToRack(cell: Cell, at: Int? = null): MoveBuilder {
        val tile = draft.at(cell) ?: return this
        val back = copy(draft = draft.remove(cell), selected = null)
        return if (at == null) back else back.moveTo(tile.rackIndex, at)
    }

    /** Moves the free rack tile [rackIndex] to the position [at] among the free tiles. */
    fun moveTo(rackIndex: Int, at: Int): MoveBuilder {
        val free = free
        if (rackIndex !in free) return this
        val others = free - rackIndex
        val target = at.coerceIn(0, others.size)
        // The slot the tile goes to, counted in the whole rack.
        val to = when {
            others.isEmpty() -> rackIndex
            target < others.size -> others[target].let { if (it > rackIndex) it - 1 else it }
            else -> others.last().let { if (it > rackIndex) it else it + 1 }
        }
        return reorder(rackIndex, to)
    }

    /** Moves the rack tile at [from] to [to]; the draft keeps pointing at the same tiles. */
    fun reorder(from: Int, to: Int): MoveBuilder {
        if (from == to || from !in rack.indices || to !in rack.indices) return this
        val order = rack.indices.toMutableList().apply { add(to, removeAt(from)) }
        return permute(order)
    }

    fun chooseJoker(letter: String): MoveBuilder {
        val pending = pendingJoker ?: return this
        val tile = Tile(letter, 0, isJoker = true)
        return copy(draft = draft.place(pending.rackIndex, pending.cell, tile), pendingJoker = null)
    }

    fun cancelJoker(): MoveBuilder = copy(pendingJoker = null)

    /**
     * Lays [placements] out as the draft, each with a matching tile of the
     * rack, for example the best move of a level again. Null when the rack
     * lacks a tile of them.
     */
    fun withPlacements(placements: List<sowiemark.us.schmubble.core.Placement>): MoveBuilder? {
        var draft = Draft()
        for (p in placements) {
            val index = rack.indices.firstOrNull { i ->
                !draft.uses(i) && if (p.isJoker) rack[i].isBlankJoker else !rack[i].isJoker && rack[i].letter.equals(p.letter, ignoreCase = true)
            } ?: return null
            val tile = if (p.isJoker) Tile(p.letter, 0, isJoker = true) else rack[index]
            draft = draft.place(index, Cell(p.row, p.column), tile)
        }
        return copy(draft = draft, selected = null, pendingJoker = null)
    }

    /**
     * The builder for the rack [next] after a move or an exchange. Tiles that
     * stayed on the rack keep their order and id; the tiles drawn from the
     * bag come at the end with new ids, listed in [drawn]. The draft is gone.
     */
    fun refill(next: List<Tile>): MoveBuilder {
        val pool = next.toMutableList()
        val keptTiles = mutableListOf<Tile>()
        val keptIds = mutableListOf<Int>()
        for (index in free) {
            val at = pool.indexOfFirst { it.sameAs(rack[index]) }
            if (at < 0) continue
            keptTiles += pool.removeAt(at)
            keptIds += ids[index]
        }
        val first = (ids.maxOrNull() ?: -1) + 1
        val newIds = pool.indices.map { first + it }
        return MoveBuilder(rack = keptTiles + pool, ids = keptIds + newIds, drawn = newIds.toSet())
    }

    private fun Tile.sameAs(other: Tile): Boolean =
        isJoker == other.isJoker && (isJoker || letter == other.letter)

    /** Takes every draft tile back; they keep their places in the rack. */
    fun recall(): MoveBuilder = copy(draft = Draft(), selected = null, pendingJoker = null)

    /** Takes the draft back and shuffles the rack. */
    fun shuffle(random: kotlin.random.Random = kotlin.random.Random.Default): MoveBuilder =
        recall().permute(rack.indices.shuffled(random))

    /** Reorders the rack: the new slot i holds the old slot order[i]. */
    private fun permute(order: List<Int>): MoveBuilder {
        val newIndex = IntArray(order.size).also { array -> order.forEachIndexed { new, old -> array[old] = new } }
        return copy(
            rack = order.map { rack[it] },
            ids = order.map { ids[it] },
            draft = Draft(draft.tiles.map { it.copy(rackIndex = newIndex[it.rackIndex]) }),
            selected = selected?.let { newIndex[it] },
            pendingJoker = pendingJoker?.let { it.copy(rackIndex = newIndex[it.rackIndex]) },
        )
    }

    /** After placing a tile, select the next free one, so a word can be typed by tapping cells. */
    private fun nextSelection(placed: Int): Int? {
        val free = rack.indices.filter { it != placed && !draft.uses(it) }
        return free.firstOrNull { it > placed } ?: free.firstOrNull()
    }
}
