package sowiemark.us.schmubble.ui.board

import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.BoxScope
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.RowScope
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.navigationBars
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.withFrameNanos
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.zIndex
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.layout.LayoutCoordinates
import androidx.compose.ui.layout.onGloballyPositioned
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.launch
import sowiemark.us.schmubble.core.PreviewResult
import sowiemark.us.schmubble.game.BoardLayout
import sowiemark.us.schmubble.game.Cell
import sowiemark.us.schmubble.game.MoveBuilder
import sowiemark.us.schmubble.game.Premium
import sowiemark.us.schmubble.game.Tile
import sowiemark.us.schmubble.ui.i18n.LocalTexts
import sowiemark.us.schmubble.ui.kit.Button
import sowiemark.us.schmubble.ui.kit.ButtonVariant
import sowiemark.us.schmubble.ui.kit.Divider
import sowiemark.us.schmubble.ui.kit.LocalToaster
import sowiemark.us.schmubble.ui.kit.Motion
import sowiemark.us.schmubble.ui.kit.Schmubble
import sowiemark.us.schmubble.ui.kit.Sheet
import sowiemark.us.schmubble.ui.kit.Text
import sowiemark.us.schmubble.ui.kit.TileFace
import kotlin.math.roundToInt

/**
 * The screen of a move: the board filling the space, below it a panel with
 * a status line, the rack and the actions. Tiles are dragged between board
 * and rack; the dragged tile is drawn above everything.
 */
@Composable
fun GamePlay(
    layout: BoardLayout,
    tiles: Map<Cell, Tile>,
    builder: MoveBuilder,
    onChange: ((MoveBuilder) -> MoveBuilder) -> Unit,
    topBar: @Composable () -> Unit,
    /** The line above the rack, null for none. */
    status: (@Composable () -> Unit)?,
    actions: @Composable RowScope.() -> Unit,
    modifier: Modifier = Modifier,
    board: BoardState = remember { BoardState() },
    interactive: Boolean = true,
    showRack: Boolean = true,
    preview: PreviewResult? = null,
    /** The score of the draft is being worked out. */
    checking: Boolean = false,
    /** The draft cannot be played yet, see [Board]. */
    tentative: Boolean = false,
    highlighted: Set<Cell> = emptySet(),
    animateIncoming: Boolean = false,
    /** Number of the last move; when it changes the board zooms out and a dragged tile is let go. */
    turn: Int? = null,
    /** The skin of the player whose move comes in, see [Board]. */
    incomingSkinUrl: String? = null,
    above: @Composable ColumnScope.() -> Unit = {},
    /** Drawn at the top of the panel below the board, above the status line. */
    panelTop: @Composable () -> Unit = {},
    overlay: @Composable BoxScope.() -> Unit = {},
) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    val scope = rememberCoroutineScope()
    val haptics = LocalHapticFeedback.current
    val rack = remember { RackState() }
    val drag = remember { DragController(scope) }
    val currentBuilder by rememberUpdatedState(builder)
    val currentTiles by rememberUpdatedState(tiles)
    val currentChange by rememberUpdatedState(onChange)
    val root = remember { arrayOfNulls<LayoutCoordinates>(1) }
    val toaster = LocalToaster.current
    val density = LocalDensity.current
    DisposableEffect(toaster) { onDispose { toaster.bottomOffset = 0.dp } }

    // After every move the whole board comes back into view: a tile in the air
    // may have lost its place, so it is let go. A refresh without a new move
    // (the tiles of an own move coming in) only zooms out when not animated.
    val seen = remember { arrayOf<Any?>(tiles, turn) }
    LaunchedEffect(tiles, turn) {
        val turnChanged = turn != seen[1]
        val tilesChanged = tiles != seen[0]
        seen[0] = tiles
        seen[1] = turn
        if (turnChanged || (tilesChanged && !animateIncoming)) {
            drag.abort()
            board.viewport.showAll()
        }
    }

    fun free(cell: Cell) = layout.premium(cell.row, cell.column) != Premium.Hole && cell !in currentTiles

    fun focus(cell: Cell) {
        if (!board.viewport.zoomedIn) scope.launch { board.viewport.focus(board.boardCenter(cell)) }
    }

    drag.lift = with(androidx.compose.ui.platform.LocalDensity.current) { TouchLift.toPx() }
    drag.hitTest = { point ->
        board.cellAt(point)?.let { DropTarget.Board(it) } ?: rack.positionAt(point)?.let { DropTarget.Rack(it) }
    }
    drag.accepts = { _, target ->
        when (target) {
            is DropTarget.Board -> free(target.cell)
            is DropTarget.Rack -> true
        }
    }
    drag.onDrop = { item, target ->
        val source = item.source
        // The tile may have left its place meanwhile, like when a move of
        // another player sent the draft back to the rack.
        val stale = when (source) {
            is DragSource.Rack -> currentBuilder.rack.getOrNull(source.index) != item.tile ||
                currentBuilder.draft.uses(source.index)
            is DragSource.Board -> currentBuilder.draft.at(source.cell) == null
        }
        val done = when {
            stale -> false
            target is DropTarget.Board && source is DragSource.Rack -> {
                currentChange { it.placeAt(source.index, target.cell, occupied = false) }
                focus(target.cell)
                true
            }
            target is DropTarget.Board && source is DragSource.Board -> {
                currentChange { it.moveDraft(source.cell, target.cell, occupied = false) }
                true
            }
            target is DropTarget.Rack && source is DragSource.Rack -> {
                currentChange { it.moveTo(source.index, target.position) }
                true
            }
            target is DropTarget.Rack && source is DragSource.Board -> {
                currentChange { it.returnToRack(source.cell, target.position) }
                true
            }
            // A draft tile dragged off the board goes home to the rack.
            target == null && source is DragSource.Board -> {
                currentChange { it.returnToRack(source.cell) }
                true
            }
            else -> false
        }
        if (done) haptics.performHapticFeedback(HapticFeedbackType.TextHandleMove)
        done
    }

    // Picking a tile up gives a short buzz; near the board edges the board scrolls along.
    LaunchedEffect(drag.dragging) {
        if (!drag.dragging) return@LaunchedEffect
        haptics.performHapticFeedback(HapticFeedbackType.LongPress)
        // Only after resting at an edge for a moment, so passing it on the way from the rack does not scroll.
        var since = -1L
        while (true) {
            val now = withFrameNanos { it }
            val delta = board.edgeScroll(drag.position.value - Offset(0f, if (drag.item?.touch == true) drag.lift else 0f))
            if (delta == Offset.Zero) since = -1L
            else if (since < 0) since = now
            else if (now - since > 350_000_000L) board.viewport.nudge(delta)
        }
    }

    Box(modifier.fillMaxSize().onGloballyPositioned { root[0] = it }) {
        Column(Modifier.fillMaxSize()) {
            // Drawn over the board, so what pops out of the bar, like the sparks of a new best, is not hidden.
            Box(Modifier.zIndex(1f)) { topBar() }
            above()
            Board(
                state = board,
                layout = layout,
                tiles = tiles,
                draft = builder.draft,
                drag = drag,
                modifier = Modifier.weight(1f).fillMaxWidth().padding(horizontal = 8.dp, vertical = 6.dp),
                interactive = interactive,
                highlighted = highlighted,
                animateIncoming = animateIncoming,
                incomingSkinUrl = incomingSkinUrl,
                preview = preview,
                checking = checking,
                tentative = tentative,
                labelLanguage = t.code,
                onCellTap = { cell ->
                    val before = currentBuilder
                    currentChange { it.tapCell(cell, occupied = cell in currentTiles) }
                    if (before.selected != null && before.draft.at(cell) == null && free(cell)) focus(cell)
                },
            )
            Divider()
            Column(
                Modifier
                    // Toasts at the bottom, like the result of a level, sit just above this panel.
                    .onGloballyPositioned { toaster.bottomOffset = with(density) { it.size.height.toDp() } }
                    .fillMaxWidth()
                    .background(c.surface)
                    .padding(horizontal = 16.dp)
                    .padding(top = 10.dp, bottom = 8.dp)
                    .windowInsetsPadding(WindowInsets.navigationBars),
                horizontalAlignment = Alignment.CenterHorizontally,
            ) {
                Column(Modifier.widthIn(max = 560.dp).fillMaxWidth(), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    panelTop()
                    if (status != null) Box(Modifier.fillMaxWidth().height(20.dp), contentAlignment = Alignment.Center) { status() }
                    if (showRack) {
                        Rack(builder, rack, drag, enabled = interactive, onTap = { index -> currentChange { it.selectRack(index) } })
                    }
                    Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(4.dp), content = actions)
                }
            }
        }
        overlay()
        DragLayer(drag, rack, root)
    }
}

/** A dragged tile floats this far above a finger, so the finger does not hide it. */
private val TouchLift = 28.dp

/** Draws the dragged tile above the finger, a little bigger and tilted. */
@Composable
private fun DragLayer(drag: DragController, rack: RackState, root: Array<LayoutCoordinates?>) {
    val item = drag.item ?: return
    val size = rack.tileSize * 1.25f
    val lift by animateFloatAsState(1f, Motion.bouncy(), label = "lift")
    Box(
        Modifier
            .offset {
                val layer = root[0]
                val window = drag.position.value
                val local = if (layer != null && layer.isAttached) layer.windowToLocal(window) else window
                val above = if (item.touch) TouchLift.toPx() else 0f
                IntOffset((local.x - size.toPx() / 2).roundToInt(), (local.y - size.toPx() / 2 - above).roundToInt())
            }
            .graphicsLayer {
                rotationZ = -3f * lift
                scaleX = 0.9f + 0.15f * lift
                scaleY = 0.9f + 0.15f * lift
            }
            .shadow(14.dp, androidx.compose.foundation.shape.RoundedCornerShape(size * 0.14f), clip = false),
    ) {
        TileFace(item.tile.letter, item.tile.score, size, joker = item.tile.isJoker)
    }
}

/** Lets the player choose the letter of a blank joker. */
@Composable
fun JokerSheet(open: Boolean, alphabet: List<String>, onPick: (String) -> Unit, onDismiss: () -> Unit) {
    val t = LocalTexts.current
    Sheet(open = open, onDismiss = onDismiss, title = t.jokerTitle) {
        FlowRow(
            Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.spacedBy(8.dp, Alignment.CenterHorizontally),
            verticalArrangement = Arrangement.spacedBy(10.dp),
        ) {
            for (letter in alphabet) {
                TileFace(letter, 0, 46.dp, Modifier.clickable { onPick(letter) }, joker = true)
            }
        }
    }
}

/** Lets the player choose the rack tiles to swap with the bag. */
@Composable
fun ExchangeSheet(
    open: Boolean,
    rack: List<Tile>,
    chosen: Set<Int>,
    onToggle: (Int) -> Unit,
    onConfirm: () -> Unit,
    onDismiss: () -> Unit,
) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    Sheet(
        open = open,
        onDismiss = onDismiss,
        title = t.exchangeTitle,
        footer = {
            Button(t.cancel, onDismiss, variant = ButtonVariant.Ghost)
            Button(t.exchangeConfirm(chosen.size), onConfirm, enabled = chosen.isNotEmpty())
        },
    ) {
        // All seven rack tiles stay in one row: on narrow phones they shrink
        // to fit instead of the Row squeezing the last one.
        BoxWithConstraints(Modifier.fillMaxWidth().padding(vertical = 12.dp)) {
            val gap = 6.dp
            val tileSize = minOf(42.dp, (maxWidth - gap * 6) / 7)
            Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(gap, Alignment.CenterHorizontally)) {
                rack.forEachIndexed { index, tile ->
                    val lift by animateFloatAsState(if (index in chosen) 1f else 0f, Motion.bouncy(), label = "exchange")
                    Box(
                        Modifier
                            .graphicsLayer {
                                translationY = -lift * 10.dp.toPx()
                                alpha = 0.55f + 0.45f * lift
                            }
                            .clickable { onToggle(index) },
                    ) {
                        TileFace(tile.letter, tile.score, tileSize, joker = tile.isJoker)
                    }
                }
            }
        }
        Text(t.exchangeConfirm(chosen.size), style = Schmubble.type.small, color = c.fgMuted, modifier = Modifier.align(Alignment.CenterHorizontally))
        Spacer(Modifier.height(4.dp))
    }
}

