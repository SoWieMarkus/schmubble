package sowiemark.us.schmubble.ui.board

import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.RepeatMode
import androidx.compose.animation.core.repeatable
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.gestures.awaitEachGesture
import androidx.compose.foundation.gestures.awaitFirstDown
import androidx.compose.foundation.gestures.awaitTouchSlopOrCancellation
import androidx.compose.foundation.gestures.calculateCentroid
import androidx.compose.foundation.gestures.calculatePan
import androidx.compose.foundation.gestures.calculateZoom
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.requiredSize
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.wrapContentSize
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.SideEffect
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.Stable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clipToBounds
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.TransformOrigin
import androidx.compose.ui.graphics.drawscope.DrawScope
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.input.pointer.PointerType
import androidx.compose.ui.input.pointer.changedToUpIgnoreConsumed
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.input.pointer.positionChange
import androidx.compose.ui.input.pointer.util.VelocityTracker
import androidx.compose.ui.layout.LayoutCoordinates
import androidx.compose.ui.layout.onGloballyPositioned
import androidx.compose.ui.layout.onSizeChanged
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.drawText
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.rememberTextMeasurer
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.Velocity
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.compose.ui.zIndex
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import sowiemark.us.schmubble.core.PreviewResult
import sowiemark.us.schmubble.game.BoardLayout
import sowiemark.us.schmubble.game.Cell
import sowiemark.us.schmubble.game.Draft
import sowiemark.us.schmubble.game.Premium
import sowiemark.us.schmubble.game.Tile
import sowiemark.us.schmubble.ui.kit.Motion
import sowiemark.us.schmubble.ui.kit.Schmubble
import sowiemark.us.schmubble.ui.kit.Spinner
import sowiemark.us.schmubble.ui.kit.Text
import sowiemark.us.schmubble.ui.kit.TileBack
import sowiemark.us.schmubble.ui.kit.TileFace
import kotlin.math.PI
import kotlin.math.cos
import kotlin.math.roundToInt
import kotlin.math.sin

/** The board on screen: its zoom and where it lies, to find the cell under a finger. */
@Stable
class BoardState {
    val viewport = BoardViewport()
    var geometry by mutableStateOf(BoardGeometry(15, 15))
        internal set
    internal var coordinates: LayoutCoordinates? = null
    internal var density = 1f

    /** The cell under a point of the window, null outside the board. */
    fun cellAt(window: Offset): Cell? {
        val coordinates = coordinates?.takeIf { it.isAttached } ?: return null
        val local = coordinates.windowToLocal(window)
        if (local.x < 0 || local.y < 0 || local.x > coordinates.size.width || local.y > coordinates.size.height) return null
        return cellAtLocal(local)
    }

    internal fun cellAtLocal(local: Offset): Cell? = geometry.cellAt(viewport.toBoard(local) / density)

    /** The middle of a cell in window coordinates. */
    fun windowCenter(cell: Cell): Offset {
        val coordinates = coordinates?.takeIf { it.isAttached } ?: return Offset.Zero
        return coordinates.localToWindow(viewport.toViewport(geometry.center(cell) * density))
    }

    /** The middle of a cell in board pixels, for zooming in on it. */
    fun boardCenter(cell: Cell): Offset = geometry.center(cell) * density

    /** How far to scroll when a dragged tile is near an edge of the board. */
    fun edgeScroll(window: Offset): Offset {
        val coordinates = coordinates?.takeIf { it.isAttached } ?: return Offset.Zero
        if (!viewport.zoomedIn) return Offset.Zero
        val local = coordinates.windowToLocal(window)
        val edge = 48f * density
        val speed = 14f * density
        val size = coordinates.size
        fun axis(position: Float, length: Int): Float = when {
            position < 0 || position > length -> 0f
            position < edge -> speed * (1 - position / edge)
            position > length - edge -> -speed * (1 - (length - position) / edge)
            else -> 0f
        }
        return Offset(axis(local.x, size.width), axis(local.y, size.height))
    }
}

/** Labels of the premium cells; German says B for Buchstabe. */
private fun premiumLabel(premium: Premium, language: String): String = when (premium) {
    Premium.DoubleLetter -> if (language == "de") "2×B" else "2×L"
    Premium.TripleLetter -> if (language == "de") "3×B" else "3×L"
    Premium.DoubleWord -> "2×W"
    Premium.TripleWord -> "3×W"
    else -> ""
}

/**
 * The board with its tiles. One finger pans; a pinch or a double tap
 * switches between the whole board and the zoomed in one; draft tiles can be dragged to another cell or off the board.
 */
@Composable
fun Board(
    state: BoardState,
    layout: BoardLayout,
    tiles: Map<Cell, Tile>,
    draft: Draft,
    drag: DragController,
    modifier: Modifier = Modifier,
    interactive: Boolean = true,
    highlighted: Set<Cell> = emptySet(),
    animateIncoming: Boolean = false,
    /** The skin an incoming move shows before its tiles turn over; null is the default back. */
    incomingSkinUrl: String? = null,
    preview: PreviewResult? = null,
    checking: Boolean = false,
    /** The draft is only tried out while somebody else is on turn: its score is grey. */
    tentative: Boolean = false,
    labelLanguage: String = "en",
    onCellTap: (Cell) -> Unit = {},
) {
    val c = Schmubble.colors
    val density = LocalDensity.current
    val geometry = remember(layout) { BoardGeometry(layout.rows, layout.columns) }
    state.geometry = geometry
    state.density = density.density
    val viewport = state.viewport
    val scope = rememberCoroutineScope()
    val currentDraft by rememberUpdatedState(draft)
    val currentInteractive by rememberUpdatedState(interactive)
    val currentTap by rememberUpdatedState(onCellTap)
    var settle by remember { mutableStateOf<Job?>(null) }

    Box(
        modifier
            .clipToBounds()
            .onSizeChanged { size ->
                viewport.layout(
                    Size(size.width.toFloat(), size.height.toFloat()),
                    Size(geometry.width * density.density, geometry.height * density.density),
                )
            }
            .onGloballyPositioned { state.coordinates = it }
            .pointerInput(Unit) {
                val tracker = VelocityTracker()
                var lastTap: Pair<Long, Offset>? = null
                awaitEachGesture {
                    val down = awaitFirstDown(requireUnconsumed = false)
                    settle?.cancel()
                    val cell = state.cellAtLocal(down.position)
                    val draftTile = cell?.let { currentDraft.at(it) }
                    val touch = down.type == PointerType.Touch
                    val origin = state.coordinates?.localToWindow(Offset.Zero) ?: Offset.Zero

                    // A draft tile: drag it, or take it back with a tap.
                    if (currentInteractive && cell != null && draftTile != null) {
                        val start = awaitTouchSlopOrCancellation(down.id) { change, _ -> change.consume() }
                        if (start == null) {
                            if (currentEvent.changes.any { it.changedToUpIgnoreConsumed() }) currentTap(cell)
                            return@awaitEachGesture
                        }
                        val source = DragSource.Board(cell)
                        drag.start(DragItem(draftTile.tile, source, touch), origin + start.position, state.windowCenter(cell))
                        var released = false
                        try {
                            while (true) {
                                val event = awaitPointerEvent()
                                if (event.changes.count { it.pressed } > 1) {
                                    released = true
                                    drag.cancel()
                                    return@awaitEachGesture
                                }
                                val change = event.changes.firstOrNull { it.id == start.id } ?: break
                                if (!change.pressed) break
                                change.consume()
                                drag.move(origin + change.position)
                            }
                            released = true
                            drag.end()
                        } finally {
                            // The board left mid-drag: the tile must not stay in the air.
                            if (!released && drag.isDragged(source)) drag.abort()
                        }
                        return@awaitEachGesture
                    }

                    // Otherwise pan, pinch or tap.
                    var moved = false
                    var pinched = false
                    // A pinch only switches between the two zoom levels, once per gesture.
                    var pinch = 1f
                    var switched = false
                    var travel = Offset.Zero
                    tracker.resetTracking()
                    tracker.addPosition(down.uptimeMillis, down.position)
                    while (true) {
                        val event = awaitPointerEvent()
                        val pressed = event.changes.filter { it.pressed }
                        if (pressed.isEmpty()) break
                        if (pressed.size >= 2) {
                            pinched = true
                            moved = true
                            event.changes.forEach { it.consume() }
                            if (switched) continue
                            pinch *= event.calculateZoom()
                            when {
                                pinch > PINCH_STEP && !viewport.zoomedIn -> {
                                    switched = true
                                    val centroid = event.calculateCentroid()
                                    settle = scope.launch { viewport.toggleZoom(centroid) }
                                }
                                pinch < 1 / PINCH_STEP && viewport.zoomedIn -> {
                                    switched = true
                                    settle = scope.launch { viewport.showAll() }
                                }
                                // Fingers that neither spread nor close pan the board.
                                else -> viewport.pan(event.calculatePan())
                            }
                        } else {
                            val change = pressed.first()
                            val delta = change.positionChange()
                            travel += delta
                            if (!moved && travel.getDistance() > viewConfiguration.touchSlop) moved = true
                            if (moved) {
                                viewport.pan(delta)
                                change.consume()
                            }
                            tracker.addPosition(change.uptimeMillis, change.position)
                        }
                    }
                    if (moved) {
                        if (!switched) {
                            val velocity = if (pinched) Velocity.Zero else tracker.calculateVelocity()
                            settle = scope.launch { viewport.settle(velocity) }
                        }
                        return@awaitEachGesture
                    }
                    val now = currentEvent.changes.firstOrNull()?.uptimeMillis ?: down.uptimeMillis
                    if (now - down.uptimeMillis > 500) return@awaitEachGesture
                    val previous = lastTap
                    if (previous != null && now - previous.first < 300 && (previous.second - down.position).getDistance() < 60f * density.density) {
                        lastTap = null
                        settle = scope.launch { viewport.toggleZoom(down.position) }
                    } else {
                        lastTap = now to down.position
                        if (currentInteractive && cell != null) currentTap(cell)
                    }
                }
            },
    ) {
        BoardContent(state, layout, tiles, draft, drag, highlighted, animateIncoming, incomingSkinUrl, labelLanguage)
        PreviewBadge(state, draft, preview, checking, tentative)
    }
}

@Composable
private fun BoardContent(
    state: BoardState,
    layout: BoardLayout,
    tiles: Map<Cell, Tile>,
    draft: Draft,
    drag: DragController,
    highlighted: Set<Cell>,
    animateIncoming: Boolean,
    incomingSkinUrl: String?,
    labelLanguage: String,
) {
    val c = Schmubble.colors
    val type = Schmubble.type
    val geometry = state.geometry
    val viewport = state.viewport
    val measurer = rememberTextMeasurer()
    val labelStyle = TextStyle(fontFamily = type.sans, fontWeight = FontWeight.SemiBold, fontSize = 10.sp, letterSpacing = 0.sp)
    val target = (drag.target as? DropTarget.Board)?.cell

    Box(
        Modifier
            .wrapContentSize(Alignment.TopStart, unbounded = true)
            .requiredSize(geometry.width.dp, geometry.height.dp)
            .graphicsLayer {
                transformOrigin = TransformOrigin(0f, 0f)
                scaleX = viewport.scale
                scaleY = viewport.scale
                translationX = viewport.offset.x
                translationY = viewport.offset.y
            },
    ) {
        Canvas(Modifier.fillMaxSize()) {
            val unit = size.width / geometry.width
            drawRoundRect(c.board, cornerRadius = CornerRadius(12f * unit))
            val radius = CornerRadius(5f * unit)
            for (row in 0 until layout.rows) {
                for (column in 0 until layout.columns) {
                    val premium = layout.premium(row, column)
                    if (premium == Premium.Hole) continue
                    val origin = geometry.origin(Cell(row, column)) * unit
                    val cell = Size(BoardGeometry.CELL * unit, BoardGeometry.CELL * unit)
                    drawRoundRect(c.premium(premium), origin, cell, radius)
                    if (premium == Premium.Start) {
                        drawStar(origin + Offset(cell.width / 2, cell.height / 2), cell.width * 0.26f, c.premiumInk(Premium.DoubleWord).copy(alpha = 0.75f))
                    } else if (premium != Premium.None) {
                        val text = measurer.measure(premiumLabel(premium, labelLanguage), labelStyle)
                        drawText(
                            text,
                            color = c.premiumInk(premium),
                            topLeft = origin + Offset((cell.width - text.size.width) / 2, (cell.height - text.size.height) / 2),
                        )
                    }
                }
            }
            if (target != null) {
                val origin = geometry.origin(target) * unit
                val cell = Size(BoardGeometry.CELL * unit, BoardGeometry.CELL * unit)
                drawRoundRect(c.primary.copy(alpha = 0.25f), origin, cell, CornerRadius(6f * unit))
                drawRoundRect(c.primaryInk, origin, cell, CornerRadius(6f * unit), style = Stroke(2f * unit))
            }
        }

        // Played tiles; an incoming move drops in and turns over. The last move
        // stays marked until the player lays a tile of their own.
        val incomingKey = remember { mutableStateOf(highlighted) }
        val fresh = animateIncoming && highlighted != incomingKey.value
        for ((cell, tile) in tiles) {
            key(cell) {
                PlacedTile(
                    geometry.origin(cell),
                    tile,
                    glow = cell in highlighted && draft.isEmpty,
                    incoming = fresh && cell in highlighted,
                    incomingIndex = highlighted.sortedWith(compareBy({ it.row }, { it.column })).indexOf(cell),
                    glowKey = highlighted,
                    skinUrl = incomingSkinUrl,
                )
            }
        }
        LaunchedEffect(highlighted) { incomingKey.value = highlighted }

        // Only tiles that just came from the rack pop in; one moved to another
        // cell, swapped or dropped back where it was stays quiet.
        val previousDraft = remember { arrayOf(draft) }
        val arrivals = draft.arrivalsSince(previousDraft[0])
        // A tile dropped onto another one lands where it was let go; the
        // other one slides over to the cell the dropped tile came from.
        val dragFrom = remember { arrayOfNulls<Cell>(1) }
        (drag.item?.source as? DragSource.Board)?.let { dragFrom[0] = it.cell }
        val swaps = draft.swapsSince(previousDraft[0])
        SideEffect { previousDraft[0] = draft }
        for (tile in draft.tiles) {
            if (drag.isDragged(DragSource.Board(tile.cell))) continue
            val from = swaps[tile.cell]?.takeIf { it != dragFrom[0] }
            // Not keyed by the rack index: taking another tile back renumbers the
            // rack, and the tile would pop in again.
            key("draft", tile.cell, tile.tile) {
                DraftTile(
                    geometry.origin(tile.cell),
                    tile.tile,
                    popIn = tile.cell in arrivals,
                    slideFrom = from?.let { geometry.origin(it) },
                )
            }
        }
    }
}

private fun DrawScope.drawStar(center: Offset, radius: Float, color: Color) {
    val path = Path()
    for (i in 0 until 10) {
        val r = if (i % 2 == 0) radius else radius * 0.45f
        val angle = -PI / 2 + i * PI / 5
        val point = Offset(center.x + (r * cos(angle)).toFloat(), center.y + (r * sin(angle)).toFloat())
        if (i == 0) path.moveTo(point.x, point.y) else path.lineTo(point.x, point.y)
    }
    path.close()
    drawPath(path, color)
}

private val TileSize = BoardGeometry.CELL.dp

/** Spreading or closing the fingers by this factor switches the zoom level. */
private const val PINCH_STEP = 1.15f

@Composable
private fun PlacedTile(origin: Offset, tile: Tile, glow: Boolean, incoming: Boolean, incomingIndex: Int, glowKey: Any, skinUrl: String? = null) {
    val c = Schmubble.colors
    // Only a tile that is new on the board turns over, decided when it appears.
    val turnsOver = remember { incoming }
    val landing = remember { Animatable(if (turnsOver) 0f else 1f) }
    val pulse = remember { Animatable(0f) }
    LaunchedEffect(Unit) {
        if (turnsOver) {
            landing.snapTo(0f)
            delay(LANDING_STAGGER_MS * incomingIndex)
            landing.animateTo(1f, tween(LANDING_MS, easing = LinearEasing))
        }
    }
    // Pulses once per move. The ring itself follows glow: it goes while the
    // player lays tiles and comes back calm when they take them back.
    LaunchedEffect(glowKey) {
        if (glow) {
            if (turnsOver) delay(LANDING_MS + LANDING_STAGGER_MS * incomingIndex)
            pulse.snapTo(0f)
            pulse.animateTo(1f, repeatable(2, tween(800, easing = Motion.Ease), RepeatMode.Reverse))
            pulse.animateTo(0f, tween(400))
        }
    }
    // Read per frame only in the layer and draw blocks below; composition
    // only runs again when the face comes up.
    val showBack by remember { derivedStateOf { landingFrame(landing.value).showBack } }
    Box(
        Modifier
            // Lower rows lie in front: their tiles cover the edge of the tile above.
            .zIndex(origin.y)
            .offset { IntOffset((origin.x * density).roundToInt(), (origin.y * density).roundToInt()) }
            .size(TileSize)
            .graphicsLayer {
                // Drops in skin up, rests a moment and turns over to the letter.
                val f = landingFrame(landing.value)
                translationY = f.drop * TileSize.toPx()
                scaleX = f.scale
                scaleY = f.scale
                rotationY = f.rotation
                cameraDistance = 12f * density
                alpha = f.alpha
            },
    ) {
        if (showBack) {
            TileBack(TileSize, Modifier.graphicsLayer { rotationY = 180f }, skinUrl = skinUrl)
        } else {
            TileFace(tile.letter, tile.score, TileSize, joker = tile.isJoker)
            if (glow) {
                Box(
                    Modifier
                        .fillMaxSize()
                        .drawBehind {
                            // The pulse is read while drawing, so it never relayouts.
                            val p = pulse.value
                            val width = (2f + 2f * p).dp.toPx()
                            val radius = (TileSize * 0.14f).toPx() - width / 2
                            drawRoundRect(
                                c.primaryInk.copy(alpha = 0.55f + 0.35f * p),
                                topLeft = Offset(width / 2, width / 2),
                                size = Size(size.width - width, size.height - width),
                                cornerRadius = CornerRadius(radius.coerceAtLeast(0f)),
                                style = Stroke(width),
                            )
                        },
                )
            }
        }
    }
}

/** How long an incoming tile takes to land and turn over; PLACE_FLIP_SECONDS on the website. */
internal const val LANDING_MS = 1100

/** Milliseconds between the tiles of one move landing; FLIP_STAGGER on the website. */
private const val LANDING_STAGGER_MS = 90L

/**
 * One moment of an incoming tile landing, as the website's place-drop and
 * place-flip keyframes: [drop] in tile sizes (negative is up), [rotation] in
 * degrees around the vertical axis, 180 while the skin side is up.
 */
internal data class LandingFrame(val drop: Float, val scale: Float, val rotation: Float, val alpha: Float) {
    val showBack: Boolean get() = rotation > 90f
}

/**
 * The landing at progress [p] (0..1): dropping in for the first 30 %, resting
 * skin up until 55 %, then turning over by 100 % in one smooth motion, a
 * little larger at 90° halfway through the turn. Unlike the website's
 * keyframes the turn does not stop at 90° and has no long tail: on a phone
 * that read as a hang at the end.
 */
internal fun landingFrame(p: Float): LandingFrame {
    val drop = Motion.Ease.transform(segment(p, 0f, 0.3f))
    val turn = segment(p, 0.55f, 1f)
    val eased = 0.5f - 0.5f * cos(PI * turn).toFloat()
    val swell = sin(PI * turn).toFloat()
    return LandingFrame(
        drop = -0.4f * (1f - drop),
        scale = if (p < 0.55f) 1.3f - 0.3f * drop else 1f + 0.12f * swell,
        rotation = 180f * (1f - eased),
        alpha = drop,
    )
}

/** Progress at which an incoming tile stands on its edge, halfway through the turn. */
internal const val LANDING_EDGE = 0.775f

/** Where [p] lies between [from] and [to], clamped to 0..1. */
private fun segment(p: Float, from: Float, to: Float): Float = ((p - from) / (to - from)).coerceIn(0f, 1f)

/** How long a draft tile slides to the cell of the tile it swapped with; SLIDE_MS on the website. */
private const val SLIDE_MS = 260

@Composable
private fun DraftTile(origin: Offset, tile: Tile, popIn: Boolean, slideFrom: Offset? = null) {
    val c = Schmubble.colors
    // Decided when the tile appears: later recompositions do not pop it again.
    val pop = remember { Animatable(if (popIn) 0.7f else 1f) }
    LaunchedEffect(Unit) { if (pop.value < 1f) pop.animateTo(1f, Motion.bouncy()) }
    // A tile that swapped with a dropped one slides over from its old cell.
    val start = remember { slideFrom }
    val slide = remember { Animatable(if (start != null) 0f else 1f) }
    LaunchedEffect(Unit) { if (slide.value < 1f) slide.animateTo(1f, tween(SLIDE_MS, easing = Motion.Ease)) }
    Box(
        Modifier
            .zIndex(origin.y)
            .offset {
                val at = if (start == null) origin else start + (origin - start) * slide.value
                IntOffset((at.x * density).roundToInt(), (at.y * density).roundToInt())
            }
            .size(TileSize)
            .graphicsLayer {
                scaleX = pop.value
                scaleY = pop.value
            },
    ) {
        TileFace(tile.letter, tile.score, TileSize, joker = tile.isJoker)
        Box(Modifier.fillMaxSize().border(2.5.dp, c.primaryInk, RoundedCornerShape(TileSize * 0.14f)))
    }
}

/**
 * Where the score badge goes: centred on the top right corner of the tile
 * between [tileTopLeft] and [tileBottomRight]. Past the right edge of the
 * [viewport] it moves to the left corner, past the top to the bottom one, and
 * it always stays [margin] inside.
 */
internal fun badgePosition(tileTopLeft: Offset, tileBottomRight: Offset, badge: Size, viewport: Size, margin: Float): Offset {
    var x = tileBottomRight.x - badge.width / 2
    var y = tileTopLeft.y - badge.height / 2
    if (x + badge.width > viewport.width - margin) x = tileTopLeft.x - badge.width / 2
    if (y < margin) y = tileBottomRight.y - badge.height / 2
    val maxX = (viewport.width - badge.width - margin).coerceAtLeast(margin)
    val maxY = (viewport.height - badge.height - margin).coerceAtLeast(margin)
    return Offset(x.coerceIn(margin, maxX), y.coerceIn(margin, maxY))
}

/** How long a check must take before the badge shows a spinner: quick checks would only flicker. */
private const val CHECKING_DELAY_MS = 250L

/**
 * The score of the draft at its last tile; the same size at every zoom. A
 * spinner takes the place of the score while a slow check is running.
 */
@Composable
private fun PreviewBadge(state: BoardState, draft: Draft, preview: PreviewResult?, checking: Boolean, tentative: Boolean) {
    val c = Schmubble.colors
    val validInk = if (tentative) c.surface else c.onPrimary
    var slow by remember { mutableStateOf(false) }
    LaunchedEffect(checking) {
        slow = false
        if (checking) {
            delay(CHECKING_DELAY_MS)
            slow = true
        }
    }
    val spinning = checking && slow
    if (draft.isEmpty || (preview == null && !spinning)) return
    val last = draft.tiles.maxWith(compareBy({ it.cell.row }, { it.cell.column })).cell
    val geometry = state.geometry
    val viewport = state.viewport
    val valid = spinning || preview?.valid == true
    val appear = remember(preview?.valid, preview?.score, spinning) { Animatable(0.4f) }
    LaunchedEffect(preview?.valid, preview?.score, spinning) { appear.animateTo(1f, Motion.bouncy()) }
    var badgeSize by remember { mutableStateOf(Size.Zero) }
    Box(
        Modifier
            .offset {
                val topLeft = viewport.toViewport(geometry.origin(last) * density)
                val bottomRight = viewport.toViewport((geometry.origin(last) + Offset(BoardGeometry.CELL, BoardGeometry.CELL)) * density)
                val position = badgePosition(topLeft, bottomRight, badgeSize, viewport.size, 4.dp.toPx())
                IntOffset(position.x.roundToInt(), position.y.roundToInt())
            }
            .onSizeChanged { badgeSize = Size(it.width.toFloat(), it.height.toFloat()) }
            .graphicsLayer { scaleX = appear.value; scaleY = appear.value }
            .defaultMinSize(26.dp, 26.dp)
            .shadow(4.dp, CircleShape)
            .background(if (!valid) c.danger else if (tentative) c.fgMuted else c.primary, CircleShape)
            .padding(horizontal = 6.dp),
        contentAlignment = Alignment.Center,
    ) {
        if (spinning) Spinner(size = 14.dp, color = validInk)
        else if (preview != null) Text(
            if (preview.valid) preview.score.toString() else "!",
            style = Schmubble.type.caption.copy(fontWeight = FontWeight.Bold, fontSize = 13.sp, lineHeight = 14.sp),
            color = if (preview.valid) validInk else if (c.dark) Color(0xFF2B1510) else Color.White,
        )
    }
}

