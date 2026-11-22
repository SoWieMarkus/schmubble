package sowiemark.us.schmubble.game

/**
 * The UI state of a move being built: the rack, the draft on the board,
 * the selected rack tile and a joker waiting for its letter. Tap a rack
 * tile to select it, tap an empty cell to put it there, tap a draft tile to
 * take it back. Every change returns a new builder.
 */
data class MoveBuilder(
    val rack: List<Tile>,
    val draft: Draft = Draft(),
    val selected: Int? = null,
    /** A joker was put on this cell and waits for its letter. */
    val pendingJoker: PendingJoker? = null,
) {
    data class PendingJoker(val rackIndex: Int, val cell: Cell)

    fun selectRack(index: Int): MoveBuilder = copy(selected = if (selected == index) null else index)

    /**
     * Handles a tap on [cell]. [occupied] tells whether a played tile lies
     * there; such cells are ignored.
     */
    fun tapCell(cell: Cell, occupied: Boolean): MoveBuilder {
        if (draft.at(cell) != null) return copy(draft = draft.remove(cell))
        if (occupied) return this
        val index = selected ?: return this
        val tile = rack[index]
        if (tile.isBlankJoker) return copy(pendingJoker = PendingJoker(index, cell), selected = null)
        return copy(draft = draft.place(index, cell, tile), selected = nextSelection(index))
    }

    fun chooseJoker(letter: String): MoveBuilder {
        val pending = pendingJoker ?: return this
        val tile = Tile(letter, 0, isJoker = true)
        return copy(draft = draft.place(pending.rackIndex, pending.cell, tile), pendingJoker = null)
    }

    fun cancelJoker(): MoveBuilder = copy(pendingJoker = null)

    fun recall(): MoveBuilder = copy(draft = Draft(), selected = null, pendingJoker = null)

    fun shuffle(random: kotlin.random.Random = kotlin.random.Random.Default): MoveBuilder =
        MoveBuilder(rack = rack.shuffled(random))

    /** After placing a tile, select the next free one, so a word can be typed by tapping cells. */
    private fun nextSelection(placed: Int): Int? {
        val free = rack.indices.filter { it != placed && !draft.uses(it) }
        return free.firstOrNull { it > placed } ?: free.firstOrNull()
    }
}
