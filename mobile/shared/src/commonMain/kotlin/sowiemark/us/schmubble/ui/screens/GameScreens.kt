package sowiemark.us.schmubble.ui.screens

import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.tween
import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.RepeatMode
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.slideInVertically
import androidx.compose.animation.slideOutVertically
import androidx.compose.animation.togetherWith
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxScope
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.RowScope
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import sowiemark.us.schmubble.ui.kit.BestMovePill
import sowiemark.us.schmubble.ui.kit.Divider
import androidx.compose.ui.unit.IntOffset
import androidx.compose.runtime.key
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.BiasAlignment
import androidx.compose.ui.Modifier
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlin.time.Duration.Companion.milliseconds
import sowiemark.us.schmubble.AppGraph
import sowiemark.us.schmubble.api.GameStates
import sowiemark.us.schmubble.api.InviteStatus
import sowiemark.us.schmubble.api.MoveTypes
import sowiemark.us.schmubble.api.skinUrl
import sowiemark.us.schmubble.content.Level
import sowiemark.us.schmubble.core.GameModes
import sowiemark.us.schmubble.core.MoveRequest
import sowiemark.us.schmubble.core.PreviewResult
import sowiemark.us.schmubble.game.BoardLayout
import sowiemark.us.schmubble.game.Cell
import sowiemark.us.schmubble.game.Encoding
import sowiemark.us.schmubble.game.playedMoves
import sowiemark.us.schmubble.game.Medal
import sowiemark.us.schmubble.game.MoveBuilder
import sowiemark.us.schmubble.game.Tile
import sowiemark.us.schmubble.online.Emotes
import sowiemark.us.schmubble.online.OnlineGames
import sowiemark.us.schmubble.online.ShownEmote
import sowiemark.us.schmubble.ui.AssistHelp
import sowiemark.us.schmubble.ui.Avatar
import sowiemark.us.schmubble.ui.BotAvatar
import sowiemark.us.schmubble.ui.GameViewModel
import sowiemark.us.schmubble.ui.HUMAN
import sowiemark.us.schmubble.ui.LevelViewModel
import sowiemark.us.schmubble.ui.OnlineGameViewModel
import sowiemark.us.schmubble.ui.board.BoardState
import sowiemark.us.schmubble.ui.board.ExchangeSheet
import sowiemark.us.schmubble.ui.board.GamePlay
import sowiemark.us.schmubble.ui.board.JokerSheet
import sowiemark.us.schmubble.ui.i18n.LocalTexts
import sowiemark.us.schmubble.ui.i18n.Texts
import sowiemark.us.schmubble.ui.kit.ActionButton
import sowiemark.us.schmubble.ui.kit.Badge
import sowiemark.us.schmubble.ui.kit.Burst
import sowiemark.us.schmubble.ui.kit.Button
import sowiemark.us.schmubble.ui.kit.ButtonSize
import sowiemark.us.schmubble.ui.kit.ButtonVariant
import sowiemark.us.schmubble.ui.kit.Card
import sowiemark.us.schmubble.ui.kit.ConfirmSheet
import sowiemark.us.schmubble.ui.kit.Icon
import sowiemark.us.schmubble.ui.kit.IconButton
import sowiemark.us.schmubble.ui.kit.Icons
import sowiemark.us.schmubble.ui.kit.ListRow
import sowiemark.us.schmubble.ui.kit.Motion
import sowiemark.us.schmubble.ui.kit.Radii
import sowiemark.us.schmubble.ui.kit.Schmubble
import sowiemark.us.schmubble.ui.kit.SectionTitle
import sowiemark.us.schmubble.ui.kit.Sheet
import sowiemark.us.schmubble.ui.kit.Spinner
import sowiemark.us.schmubble.ui.kit.Text
import sowiemark.us.schmubble.ui.kit.TileBack
import sowiemark.us.schmubble.ui.kit.LocalToaster
import sowiemark.us.schmubble.ui.kit.Toaster
import sowiemark.us.schmubble.ui.kit.Tone
import sowiemark.us.schmubble.ui.kit.countUp
import sowiemark.us.schmubble.ui.forfeitWarning
import sowiemark.us.schmubble.ui.moveText
import sowiemark.us.schmubble.ui.timeLeft
import sowiemark.us.schmubble.ui.playerName
import sowiemark.us.schmubble.ui.shell.TopBar

/** A player in the strip at the top of a game. */
private data class StripPlayer(
    val id: Long,
    val name: String,
    val score: Int,
    val current: Boolean,
    /** The image of the player's skin; null draws the default back. */
    val skinUrl: String?,
    /** The tiles on the player's rack, shown as backs in their skin. */
    val tiles: Int,
    val avatar: @Composable (Modifier) -> Unit,
)

/** The image of a skin, or null for the default one, which is drawn. */
private fun AppGraph.skinUrlOf(name: String?): String? =
    name?.takeIf { it.isNotEmpty() && it != "default" }?.let { account.api().skinUrl(it) }

/** The tiles left in the bag, with the mode of a game that is not classic. */
private fun bagText(t: Texts, count: Int, mode: String): String =
    if (mode == GameModes.CLASSIC) t.bag(count) else "${t.bag(count)} · ${t.modeName(mode)}"

/** The bar of a game: back, the tiles left in the bag and more; the scoreboard below it. */
@Composable
private fun GameTopBar(
    bag: String,
    players: List<StripPlayer>,
    onBack: () -> Unit,
    extra: (@Composable () -> Unit)? = null,
    onMore: () -> Unit,
) {
    val c = Schmubble.colors
    Column(Modifier.background(c.bg)) {
        TopBar(
            null,
            onBack,
            center = { Text(bag, style = Schmubble.type.small, color = c.fgMuted, maxLines = 1) },
            actions = {
                extra?.invoke()
                IconButton(Icons.Ellipsis, onMore)
            },
        )
        Scoreboard(players)
        Divider()
    }
}

/**
 * Every player in a column of the same width: avatar and score, the name,
 * the tiles on the rack as backs in their skin. A bar below the player on
 * turn slides over when the turn changes, like the indicator of the tab bar.
 */
@Composable
private fun Scoreboard(players: List<StripPlayer>) {
    val c = Schmubble.colors
    val turn = players.indexOfFirst { it.current }
    BoxWithConstraints(Modifier.fillMaxWidth().padding(horizontal = 8.dp).padding(top = 2.dp, bottom = 8.dp)) {
        val column = maxWidth / players.size.coerceAtLeast(1)
        val position = remember { Animatable(turn.coerceAtLeast(0).toFloat()) }
        LaunchedEffect(turn) { if (turn >= 0) position.animateTo(turn.toFloat(), tween(Motion.Page, easing = Motion.PageEase)) }
        val bar by animateFloatAsState(if (turn >= 0) 1f else 0f, Motion.tween(), label = "turnBar")
        Column {
            Row(Modifier.fillMaxWidth()) {
                for (player in players) {
                    key(player.id) {
                        Column(Modifier.weight(1f).padding(horizontal = 2.dp), horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(3.dp)) {
                            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                                player.avatar(Modifier.size(28.dp))
                                Text(
                                    countUp(player.score).toString(),
                                    style = Schmubble.type.score.copy(fontSize = 17.sp, lineHeight = 20.sp),
                                    color = if (player.current) c.primaryInk else c.fg,
                                    maxLines = 1,
                                )
                            }
                            Text(
                                player.name,
                                style = Schmubble.type.caption.copy(fontWeight = if (player.current) FontWeight.SemiBold else FontWeight.Normal),
                                color = if (player.current) c.primaryInk else c.fgMuted,
                                maxLines = 1,
                            )
                            Row(Modifier.height(10.dp), horizontalArrangement = Arrangement.spacedBy(1.dp), verticalAlignment = Alignment.CenterVertically) {
                                repeat(player.tiles) { TileBack(8.dp, skinUrl = player.skinUrl) }
                            }
                        }
                    }
                }
            }
            Spacer(Modifier.height(6.dp))
            Box(
                Modifier
                    .offset { IntOffset((column * position.value + column * 0.2f).roundToPx(), 0) }
                    .width(column * 0.6f)
                    .height(3.dp)
                    .graphicsLayer { alpha = bar }
                    .clip(CircleShape)
                    .background(c.primaryInk),
            )
        }
    }
}

/** The line above the rack: the score of the draft, an error, or whose turn it is. */
@Composable
internal fun StatusLine(text: String, tone: Tone = Tone.Neutral, busy: Boolean = false) {
    val c = Schmubble.colors
    AnimatedContent(
        text to tone,
        transitionSpec = { (fadeIn(Motion.tween(Motion.Fast)) + slideInVertically { it / 3 }) togetherWith fadeOut(Motion.tween(Motion.Fast)) },
        label = "status",
    ) { (line, kind) ->
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            if (busy) Spinner(size = 14.dp)
            Text(
                line,
                style = Schmubble.type.small,
                color = when (kind) {
                    Tone.Danger -> c.danger
                    Tone.Primary -> c.primaryInk
                    Tone.Neutral -> c.fgMuted
                },
                maxLines = 1,
                textAlign = TextAlign.Center,
            )
        }
    }
}

internal fun previewText(t: Texts, preview: PreviewResult?): Pair<String, Tone> = when {
    preview == null -> t.tapHint to Tone.Neutral
    preview.valid -> t.previewScore(preview.score, preview.words.joinToString { it.word }) to Tone.Primary
    else -> (preview.error?.let { t.moveError(it.code, it.word) } ?: t.invalidMove) to Tone.Danger
}

/**
 * How close the move being built comes to the best possible move, as a bar
 * without numbers: the best score stays a secret, only the distance shows.
 */
@Composable
private fun MoveRating(assist: AssistHelp?, preview: PreviewResult?, builder: MoveBuilder) {
    val best = assist?.bestScore?.takeIf { it > 0 } ?: return
    val t = LocalTexts.current
    val score = preview?.takeIf { it.valid && !builder.draft.isEmpty }?.score ?: 0
    RatingBar(score, best, if (score >= best) t.bestMove else t.moveRating)
}

/** A bar that fills as [score] comes closer to [best], with [label] behind it. */
@Composable
internal fun RatingBar(score: Int, best: Int, label: String) {
    val c = Schmubble.colors
    val share = (score.toFloat() / best).coerceIn(0f, 1f)
    val top = share >= 1f
    val fill by animateFloatAsState(share, tween(300, easing = Motion.Ease), label = "rating")
    val fillColor by animateColorAsState(if (top) c.primary else c.fgSubtle.copy(alpha = 0.5f), Motion.tween(), label = "ratingColor")
    Row(Modifier.fillMaxWidth().padding(horizontal = 4.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
        Box(Modifier.weight(1f).height(8.dp).clip(CircleShape).background(c.surface2)) {
            Box(Modifier.fillMaxWidth(fill).fillMaxHeight().clip(CircleShape).background(fillColor))
        }
        Text(
            label,
            style = Schmubble.type.caption.copy(fontWeight = if (top) FontWeight.SemiBold else FontWeight.Normal),
            color = if (top) c.primaryInk else c.fgMuted,
            maxLines = 1,
        )
    }
}

/** Recall while tiles lie on the board, shuffle otherwise, like on the website. */
@Composable
internal fun RecallOrShuffle(builder: MoveBuilder, enabled: Boolean, onChange: ((MoveBuilder) -> MoveBuilder) -> Unit) {
    val t = LocalTexts.current
    if (builder.draft.isEmpty) ActionButton(Icons.Shuffle, t.shuffle, { onChange { it.shuffle() } }, enabled = enabled)
    else ActionButton(Icons.RotateCcw, t.recall, { onChange { it.recall() } }, enabled = enabled)
}

@Composable
internal fun RowScope.PlayButton(preview: PreviewResult?, enabled: Boolean, busy: Boolean, onPlay: () -> Unit) {
    val t = LocalTexts.current
    val valid = preview?.valid == true
    Button(
        if (valid) t.playScore(preview!!.score) else t.play,
        onPlay,
        Modifier.weight(1f),
        size = ButtonSize.Lg,
        icon = Icons.Check,
        enabled = enabled && valid,
        loading = busy,
    )
}

/** Seven tiles in one move make a bingo. */
internal const val BINGO_TILES = 7

/**
 * "Bingo!" with confetti. Fires only when [key] changes to a move that is
 * [active] (all seven tiles, and no 67, which wins), so moves already on the
 * board when the screen opens stay quiet.
 */
@Composable
internal fun BoxScope.BingoOverlay(key: Any?, active: Boolean) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    val first = remember { mutableStateOf(key) }
    var trigger by remember { mutableStateOf<Any?>(null) }
    LaunchedEffect(key) {
        if (key != first.value && active) trigger = key
        first.value = key
    }
    val shown = trigger ?: return
    val pop = remember(shown) { Animatable(0f) }
    LaunchedEffect(shown) {
        delay(500)
        pop.animateTo(1f, Motion.bouncy())
        delay(1400)
        pop.animateTo(0f, tween(300))
    }
    Burst(shown, Modifier.align(Alignment.Center).size(320.dp))
    Text(
        t.bingo,
        style = Schmubble.type.pageTitle.copy(fontSize = 44.sp, lineHeight = 48.sp),
        color = c.primaryInk,
        modifier = Modifier.align(Alignment.Center).graphicsLayer {
            scaleX = 0.5f + pop.value * 0.5f
            scaleY = 0.5f + pop.value * 0.5f
            alpha = pop.value.coerceIn(0f, 1f)
            rotationZ = -4f
        },
    )
}

/**
 * A place move that scores exactly 67 or brings the mover's total to exactly
 * 67 earns the "6 7" celebration.
 */
internal fun isSixSeven(place: Boolean, score: Int, total: Int?): Boolean = place && (score == 67 || total == 67)

/**
 * The "6 7" celebration: two hands weighing up and down like a scale and a
 * popping "6 7". Fires only when [key] changes to a move that is [active], so
 * moves already on the board when the screen opens stay quiet.
 */
@Composable
internal fun BoxScope.SixSevenOverlay(key: Any?, active: Boolean) {
    val c = Schmubble.colors
    val first = remember { mutableStateOf(key) }
    var trigger by remember { mutableStateOf<Any?>(null) }
    LaunchedEffect(key) {
        if (key != first.value && active) trigger = key
        first.value = key
    }
    val shown = trigger ?: return
    val pop = remember(shown) { Animatable(0f) }
    LaunchedEffect(shown) {
        delay(500)
        pop.animateTo(1f, Motion.bouncy())
        delay(2500)
        pop.animateTo(0f, tween(300))
        trigger = null
    }
    val weigh by rememberInfiniteTransition(label = "sixSeven").animateFloat(
        -1f,
        1f,
        infiniteRepeatable(tween(420, easing = LinearEasing), RepeatMode.Reverse),
        label = "weigh",
    )
    Burst(shown, Modifier.align(Alignment.Center).size(320.dp))
    Column(
        Modifier.align(Alignment.Center).graphicsLayer {
            scaleX = 0.5f + pop.value * 0.5f
            scaleY = 0.5f + pop.value * 0.5f
            alpha = pop.value.coerceIn(0f, 1f)
        },
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        Row(horizontalArrangement = Arrangement.spacedBy(24.dp)) {
            val hand = Schmubble.type.pageTitle.copy(fontSize = 64.sp, lineHeight = 72.sp)
            val digit = Schmubble.type.pageTitle.copy(fontSize = 44.sp, lineHeight = 48.sp)
            // One open palm each (🤲 would be two hands each) weighing its digit, the right one
            // mirrored and half a cycle behind the left: one goes up while the other goes down.
            for ((number, side) in listOf("6" to -1f, "7" to 1f)) {
                Column(
                    Modifier.graphicsLayer { translationY = side * weigh * 18.dp.toPx() },
                    horizontalAlignment = Alignment.CenterHorizontally,
                ) {
                    Text(number, style = digit, color = c.primaryInk)
                    Text("🫴", style = hand, modifier = Modifier.graphicsLayer { if (side > 0) scaleX = -1f })
                }
            }
        }
    }
}

/**
 * The bingo and 67 celebrations of a one move puzzle, a level or a daily
 * challenge, for the move counted by [plays]. A single move is all there is,
 * so 67 means the move scored 67.
 */
@Composable
internal fun BoxScope.PuzzleOverlays(plays: Int, score: Int?, tiles: Int) {
    val sixSeven = score != null && isSixSeven(true, score, null)
    SixSevenOverlay(plays, sixSeven)
    BingoOverlay(plays, score != null && tiles >= BINGO_TILES && !sixSeven)
}

/** The "more" sheet of a game: whole board, history, giving up. */
@Composable
private fun MoreSheet(
    open: Boolean,
    onDismiss: () -> Unit,
    board: BoardState,
    history: List<Pair<String, String>>,
    onForfeit: (() -> Unit)?,
    onCancelGame: (() -> Unit)? = null,
) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    val scope = rememberCoroutineScope()
    var confirm by remember { mutableStateOf(false) }
    Sheet(open = open, onDismiss = onDismiss, title = t.more) {
        if (onForfeit != null) ListRow(t.forfeit, onClick = { confirm = true }, leading = { Icon(Icons.Flag, color = c.danger) }, titleColor = c.danger)
        if (onCancelGame != null) ListRow(t.cancelGame, onClick = { onCancelGame(); onDismiss() }, leading = { Icon(Icons.X, color = c.danger) }, titleColor = c.danger)
        if (history.isNotEmpty()) {
            SectionTitle(t.history, count = history.size)
            for ((who, what) in history.asReversed()) {
                Row(Modifier.fillMaxWidth().padding(vertical = 2.dp)) {
                    Text(who, style = Schmubble.type.small.copy(fontWeight = FontWeight.SemiBold), modifier = Modifier.width(96.dp), maxLines = 1)
                    Text(what, style = Schmubble.type.small, color = c.fgMuted)
                }
            }
        }
    }
    ConfirmSheet(
        open = confirm,
        title = t.forfeit,
        text = null,
        confirm = t.forfeit,
        cancel = t.cancel,
        onConfirm = {
            confirm = false
            onDismiss()
            onForfeit?.invoke()
        },
        onDismiss = { confirm = false },
    )
}

/** The emote of a player popping over their avatar, and fading once it is gone. */
@Composable
private fun BoxScope.EmoteBubble(emote: ShownEmote?) {
    val c = Schmubble.colors
    // The last emote stays drawn while the bubble fades out.
    var last by remember { mutableStateOf<ShownEmote?>(null) }
    LaunchedEffect(emote) { if (emote != null) last = emote }
    val visible by animateFloatAsState(if (emote != null) 1f else 0f, Motion.tween(Motion.Fast), label = "emoteFade")
    val shown = emote ?: last ?: return
    if (emote == null && visible == 0f) return
    key(shown.id) {
        val pop = remember { Animatable(0.4f) }
        LaunchedEffect(Unit) { pop.animateTo(1f, Motion.bouncy()) }
        Box(
            Modifier
                .matchParentSize()
                .graphicsLayer {
                    scaleX = pop.value
                    scaleY = pop.value
                    alpha = visible
                }
                .shadow(3.dp, CircleShape)
                .background(c.surface, CircleShape)
                .border(1.dp, c.line, CircleShape),
            contentAlignment = Alignment.Center,
        ) {
            Text(shown.emoji, style = Schmubble.type.body.copy(fontSize = 17.sp, lineHeight = 20.sp))
        }
    }
}

/**
 * The emotes of the other players, big over the board and with a buzz, so
 * nobody misses them while looking at their tiles. The own emote only shows
 * on the avatar.
 */
@Composable
private fun BoxScope.EmoteOverlay(emotes: List<Pair<String, ShownEmote>>) {
    // Side by side, long names may not be wider than the emotes, so those of all three opponents fit on a phone.
    val nameWidth = if (emotes.size > 1) BigEmoteSize else 160.dp
    Row(
        Modifier.align(BiasAlignment(0f, -0.5f)).padding(horizontal = 16.dp),
        horizontalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        for ((name, emote) in emotes) key(emote.id) { BigEmote(name, emote.emoji, nameWidth) }
    }
}

private val BigEmoteSize = 104.dp

/** One emote popping in, wiggling for attention and fading within [Emotes.shown]. */
@Composable
private fun BigEmote(name: String, emoji: String, nameWidth: Dp) {
    val c = Schmubble.colors
    val haptics = LocalHapticFeedback.current
    val pop = remember { Animatable(0f) }
    val tilt = remember { Animatable(0f) }
    LaunchedEffect(Unit) {
        launch {
            delay(Emotes.shown - 300.milliseconds)
            pop.animateTo(0f, tween(280))
        }
        launch {
            haptics.performHapticFeedback(HapticFeedbackType.LongPress)
            delay(150)
            haptics.performHapticFeedback(HapticFeedbackType.LongPress)
        }
        launch {
            delay(350)
            for (angle in listOf(-14f, 14f, -14f, 14f, 0f)) tilt.animateTo(angle, tween(180))
        }
        pop.animateTo(1f, Motion.bouncy())
    }
    Column(
        Modifier.graphicsLayer {
            scaleX = 0.3f + pop.value * 0.7f
            scaleY = 0.3f + pop.value * 0.7f
            alpha = pop.value.coerceIn(0f, 1f)
            rotationZ = tilt.value
        },
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy((-12).dp),
    ) {
        Box(
            Modifier.size(BigEmoteSize).shadow(10.dp, CircleShape).background(c.surface, CircleShape).border(4.dp, c.primary, CircleShape),
            contentAlignment = Alignment.Center,
        ) {
            Text(emoji, style = Schmubble.type.body.copy(fontSize = 58.sp, lineHeight = 68.sp))
        }
        Text(
            name,
            style = Schmubble.type.small.copy(fontWeight = FontWeight.SemiBold),
            color = c.onPrimary,
            maxLines = 1,
            modifier = Modifier.widthIn(max = nameWidth).background(c.primary, CircleShape).padding(horizontal = 12.dp, vertical = 4.dp),
        )
    }
}

/** The emotes to pick from, in a 3×3 grid. */
@Composable
private fun EmoteSheet(open: Boolean, onDismiss: () -> Unit, onPick: (String) -> Unit) {
    val t = LocalTexts.current
    Sheet(open = open, onDismiss = onDismiss, title = t.emoteSend) {
        Column(Modifier.fillMaxWidth(), horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(8.dp)) {
            for (row in Emotes.all.chunked(3)) {
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    for ((key, emoji) in row) {
                        Box(
                            Modifier
                                .size(64.dp)
                                .clip(Radii.Md)
                                .clickable { onPick(key) }
                                .semantics { contentDescription = t.emoteName(key) },
                            contentAlignment = Alignment.Center,
                        ) {
                            Text(emoji, style = Schmubble.type.body.copy(fontSize = 32.sp, lineHeight = 38.sp))
                        }
                    }
                }
            }
        }
    }
}

/** The end of a game: who won, and the way back. */
@Composable
private fun ResultPanel(
    text: String,
    won: Boolean,
    onBack: () -> Unit,
    /** Null when no move of the game can be analyzed. */
    onAnalysis: (() -> Unit)?,
    onMore: () -> Unit,
) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    Column(Modifier.fillMaxWidth(), horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(10.dp)) {
        Box(contentAlignment = Alignment.Center) {
            if (won) Burst(text, Modifier.size(220.dp))
            Text(text, style = Schmubble.type.title.copy(fontSize = 24.sp), color = if (won) c.primaryInk else c.fg, textAlign = TextAlign.Center)
        }
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            Button(t.history, onMore, variant = ButtonVariant.Secondary, icon = Icons.History)
            if (onAnalysis != null) Button(t.analysis, onAnalysis, variant = ButtonVariant.Secondary, icon = Icons.ChartNoAxesColumn)
            Button(t.back, onBack, icon = Icons.ArrowLeft)
        }
    }
}

// Offline games against bots.

@Composable
fun GameScreen(graph: AppGraph, viewModel: GameViewModel, onAnalysis: () -> Unit, onBack: () -> Unit) {
    val t = LocalTexts.current
    val state by viewModel.state.collectAsStateWithLifecycle()
    val game = state.game
    if (game == null) {
        Column(Modifier.fillMaxSize()) { TopBar(null, onBack) }
        return
    }
    val view = game.state.view
    val board = remember { BoardState() }
    var more by remember { mutableStateOf(false) }
    val tiles: Map<Cell, Tile> = remember(view.moves) {
        view.moves.filter { it.type == MoveRequest.PLACE }.flatMap { Encoding.placements(it.payload).entries }.associate { it.key to it.value }
    }
    val lastPlace = view.moves.lastOrNull { it.type == MoveRequest.PLACE }
    val lastMove = remember(lastPlace) { lastPlace?.let { Encoding.placements(it.payload).keys }.orEmpty() }
    val sixSeven = view.moves.lastOrNull().let { move ->
        move != null && isSixSeven(move.type == MoveRequest.PLACE, move.score, view.players.firstOrNull { it.id == move.playerId }?.score)
    }
    val myTurn = view.currentPlayer?.id == HUMAN
    val builder = state.builder
    val players = view.players.map { player ->
        val botId = game.botIds.getOrNull((player.id - 2).toInt())
        val skin = if (player.id == HUMAN) graph.account.user?.skin else state.bots[botId]?.skin
        StripPlayer(
            player.id,
            playerName(t, game, player, state.bots),
            player.score,
            view.currentPlayer?.id == player.id,
            graph.skinUrlOf(skin),
            Encoding.tiles(player.rack).size,
        ) { m ->
            if (player.id == HUMAN) {
                val user = graph.account.user
                if (user != null) Avatar(graph, user.avatar, user.displayName, modifier = m) else sowiemark.us.schmubble.ui.kit.Avatar(null, t.you, modifier = m)
            } else {
                BotAvatar(graph, botId.orEmpty(), playerName(t, game, player, state.bots), state.bots[botId]?.level, modifier = m, language = game.language)
            }
        }
    }
    val history = view.moves.map { move ->
        val player = view.players.firstOrNull { it.id == move.playerId }
        val who = player?.let { playerName(t, game, it, state.bots) } ?: "?"
        who to when (move.type) {
            MoveRequest.PLACE -> t.movePlace(move.words.joinToString { it.word }, move.score)
            MoveRequest.EXCHANGE -> t.moveExchange(Encoding.tiles(move.payload).size)
            MoveRequest.PASS -> t.movePass
            else -> t.moveForfeit
        }
    }
    val (status, tone) = when {
        state.message != null -> state.message!!(t) to Tone.Danger
        !view.inProgress -> "" to Tone.Neutral
        myTurn && builder.draft.isEmpty && state.assist?.hasMove == false -> t.noWordFits to Tone.Primary
        myTurn -> previewText(t, state.preview)
        else -> t.waitingBots to Tone.Neutral
    }
    val noWord = myTurn && state.assist?.hasMove == false

    GamePlay(
        layout = BoardLayout(view.layout),
        tiles = tiles,
        builder = builder,
        onChange = viewModel::update,
        board = board,
        interactive = myTurn,
        showRack = view.inProgress,
        preview = if (myTurn) state.preview else null,
        checking = myTurn && state.checking,
        highlighted = lastMove,
        animateIncoming = lastPlace?.playerId != HUMAN,
        turn = view.moves.size,
        incomingSkinUrl = players.firstOrNull { it.id == lastPlace?.playerId }?.skinUrl,
        topBar = {
            GameTopBar(bagText(t, Encoding.tiles(view.bag).size, GameModes.of(game.preset)), players, onBack) { more = true }
        },
        panelTop = { if (myTurn) MoveRating(state.assist, state.preview, builder) },
        status = { if (view.inProgress) StatusLine(status, tone, busy = state.botThinking) else Text(bagText(t, Encoding.tiles(view.bag).size, GameModes.of(game.preset)), style = Schmubble.type.caption, color = Schmubble.colors.fgSubtle) },
        actions = {
            if (view.inProgress) {
                val bagEmpty = Encoding.tiles(view.bag).isEmpty()
                RecallOrShuffle(builder, myTurn, viewModel::update)
                ActionButton(Icons.Repeat2, t.exchange, viewModel::openExchange, enabled = myTurn, highlight = noWord && !bagEmpty)
                ActionButton(Icons.SkipForward, t.pass, viewModel::pass, enabled = myTurn, highlight = noWord && bagEmpty)
                PlayButton(state.preview, myTurn, false, viewModel::play)
            } else {
                val me = view.players.first { it.id == HUMAN }
                val analyzable = remember(view) { view.playedMoves().any { it.analyzable } }
                ResultPanel(if (me.won) t.resultWon else t.gameOver, me.won, onBack, onAnalysis.takeIf { analyzable }) { more = true }
            }
        },
        overlay = {
            SixSevenOverlay(view.moves.size, sixSeven)
            BingoOverlay(lastMove, lastMove.size >= BINGO_TILES && !sixSeven)
        },
    )

    JokerSheet(builder.pendingJoker != null, state.alphabet, { l -> viewModel.update { it.chooseJoker(l) } }, { viewModel.update { it.cancelJoker() } })
    ExchangeSheet(state.exchange != null, builder.rack, state.exchange.orEmpty(), viewModel::toggleExchange, viewModel::exchange, viewModel::closeExchange)
    MoreSheet(more, { more = false }, board, history, onForfeit = if (view.inProgress) viewModel::forfeit else null)
}

// Online games.

@Composable
fun OnlineGameScreen(graph: AppGraph, viewModel: OnlineGameViewModel, onAnalysis: () -> Unit, onBack: () -> Unit) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    val state by viewModel.state.collectAsStateWithLifecycle()
    val board = remember { BoardState() }
    var more by remember { mutableStateOf(false) }
    var emoting by remember { mutableStateOf(false) }
    val game = state.game
    if (game == null) {
        Column(Modifier.fillMaxSize()) {
            TopBar(null, onBack)
            Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                val message = state.message
                if (message != null) Text(message(t), color = c.danger) else Spinner(size = 28.dp)
            }
        }
        return
    }
    val tiles: Map<Cell, Tile> = remember(game.board.tiles) { OnlineGames.tiles(game.board.tiles) }
    val lastMove = remember(game.lastMove) { game.lastMove?.placements?.map { Cell(it.row, it.column) }?.toSet().orEmpty() }
    val sixSeven = game.lastMove.let { move ->
        move != null && isSixSeven(move.type == MoveTypes.PLACE, move.score, game.players.firstOrNull { it.id == move.playerId }?.score)
    }
    val myTurn = game.myTurn
    val builder = state.builder
    val names = game.players.associate { it.id to if (it.id == game.myPlayerId) t.you else it.name }
    val players = game.players.map { player ->
        StripPlayer(
            player.id,
            names.getValue(player.id),
            player.score,
            game.currentPlayerId == player.id,
            graph.skinUrlOf(player.skin),
            player.rackCount,
        ) { m ->
            val user = player.user
            val presence = game.showsPresence(player)
            Box(m) {
                val fill = Modifier.matchParentSize()
                if (user != null) Avatar(graph, user.avatar, user.displayName, modifier = fill, online = player.online.takeIf { presence })
                else BotAvatar(graph, player.botId.orEmpty(), player.name, player.bot, modifier = fill, badge = presence && player.bot != null, language = game.language)
                EmoteBubble(state.emotes[player.id])
            }
        }
    }
    val history = state.moves.map { (names[it.playerId] ?: "?") to moveText(t, it) }
    val running = game.state == GameStates.IN_PROGRESS
    // The player on turn is close to having the game given up for them by the server.
    val warning = if (running) forfeitWarning(game.forfeitAt) else null
    val (status, tone) = when {
        state.message != null -> state.message!!(t) to Tone.Danger
        !running -> "" to Tone.Neutral
        warning != null && myTurn && builder.draft.isEmpty -> t.forfeitSoonYou(timeLeft(t, warning)) to Tone.Danger
        // A move tried out while waiting shows its score too.
        !myTurn && !builder.draft.isEmpty -> previewText(t, state.preview).let { (text, tone) ->
            // Not in the color of a move that can be played.
            text to if (tone == Tone.Primary) Tone.Neutral else tone
        }
        warning != null && !myTurn -> t.forfeitSoon(names[game.currentPlayerId] ?: t.somebody, timeLeft(t, warning)) to Tone.Danger
        myTurn && builder.draft.isEmpty && state.assist?.hasMove == false -> t.noWordFits to Tone.Primary
        myTurn -> previewText(t, state.preview)
        else -> t.waitingFor(names[game.currentPlayerId] ?: t.somebody) to Tone.Neutral
    }
    val noWord = myTurn && state.assist?.hasMove == false
    // Tiles may be laid while waiting, to see whether a move fits and what it scores.
    val canMove = running && game.me?.active == true

    GamePlay(
        layout = BoardLayout(game.board.layout.joinToString("\n")),
        tiles = tiles,
        builder = builder,
        onChange = viewModel::update,
        board = board,
        interactive = canMove && !state.busy,
        showRack = running,
        preview = state.preview,
        checking = state.checking,
        tentative = !myTurn,
        highlighted = lastMove,
        animateIncoming = game.lastMove?.playerId != game.myPlayerId,
        turn = game.lastMove?.turnNumber,
        incomingSkinUrl = players.firstOrNull { it.id == game.lastMove?.playerId }?.skinUrl,
        topBar = {
            GameTopBar(
                bagText(t, game.bagCount, game.mode),
                players.filterIndexed { i, _ -> game.players[i].inviteStatus != InviteStatus.DECLINED },
                onBack,
                extra = if (running) {
                    { IconButton(Icons.SmilePlus, { emoting = true }, enabled = !state.emoteResting) }
                } else null,
            ) { more = true }
        },
        above = {
            if (game.state == GameStates.WAITING) WaitingRoom(graph, game, names, viewModel)
        },
        panelTop = { if (myTurn) MoveRating(state.assist, state.preview, builder) },
        status = {
            if (running) StatusLine(status, tone, busy = state.busy)
            else Text("${bagText(t, game.bagCount, game.mode)} · ${t.languageName(game.language)}", style = Schmubble.type.caption, color = c.fgSubtle)
        },
        actions = {
            when (game.state) {
                GameStates.IN_PROGRESS -> {
                    RecallOrShuffle(builder, canMove && !state.busy, viewModel::update)
                    ActionButton(Icons.Repeat2, t.exchange, viewModel::openExchange, enabled = myTurn && !state.busy, highlight = noWord && game.bagCount > 0)
                    ActionButton(Icons.SkipForward, t.pass, viewModel::pass, enabled = myTurn && !state.busy, highlight = noWord && game.bagCount == 0)
                    PlayButton(state.preview, myTurn, state.busy, viewModel::play)
                }
                GameStates.WAITING -> Spacer(Modifier.height(4.dp))
                else -> {
                    val timedOut = game.lastMove?.takeIf { it.type == MoveTypes.FORFEIT && it.timedOut }
                    val text = when {
                        game.state == GameStates.ABANDONED -> t.cancelled
                        timedOut?.playerId == game.myPlayerId -> t.resultTimedOutYou
                        timedOut != null && game.me?.won == true -> t.resultTimedOutOther(names[timedOut.playerId] ?: t.somebody)
                        game.me?.won == true -> t.resultWon
                        else -> t.resultLost(game.players.filter { it.won }.joinToString { names.getValue(it.id) })
                    }
                    ResultPanel(text, game.me?.won == true, onBack, onAnalysis.takeIf { state.moves.any { it.analyzable } }) { more = true }
                }
            }
        },
        overlay = {
            SixSevenOverlay(game.lastMove?.turnNumber, sixSeven)
            BingoOverlay(lastMove, lastMove.size >= BINGO_TILES && !sixSeven)
            EmoteOverlay(
                game.players.filter { it.id != game.myPlayerId }
                    .mapNotNull { p -> state.emotes[p.id]?.let { names.getValue(p.id) to it } },
            )
        },
    )

    JokerSheet(builder.pendingJoker != null, state.alphabet, { l -> viewModel.update { it.chooseJoker(l) } }, { viewModel.update { it.cancelJoker() } })
    ExchangeSheet(state.exchange != null, builder.rack, state.exchange.orEmpty(), viewModel::toggleExchange, viewModel::exchange, viewModel::closeExchange)
    MoreSheet(
        more,
        { more = false },
        board,
        history,
        onForfeit = if (running && game.me?.active == true) viewModel::forfeit else null,
        onCancelGame = if (game.state == GameStates.WAITING && game.creatorPlayerId == game.myPlayerId) viewModel::cancel else null,
    )
    EmoteSheet(emoting && running, { emoting = false }) { key ->
        emoting = false
        viewModel.sendEmote(key)
    }
}

@Composable
private fun WaitingRoom(graph: AppGraph, game: sowiemark.us.schmubble.api.GameDto, names: Map<Long, String>, viewModel: OnlineGameViewModel) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    Card(Modifier.fillMaxWidth().padding(horizontal = 12.dp, vertical = 4.dp), highlight = c.primaryInk.copy(alpha = 0.35f)) {
        Text(t.waitingPlayers, style = Schmubble.type.heading)
        Text(t.waitingPlayersHint, style = Schmubble.type.small, color = c.fgMuted)
        if (game.mode != GameModes.CLASSIC) Text("${t.gameMode}: ${t.modeName(game.mode)}", style = Schmubble.type.small, color = c.primaryInk)
        if (game.assists.any) {
            val on = listOfNotNull(t.assistMoveRating.takeIf { game.assists.moveRating }, t.assistNoMove.takeIf { game.assists.noMove })
            Text("${t.assists}: ${on.joinToString()}", style = Schmubble.type.small, color = c.primaryInk)
        }
        Spacer(Modifier.height(8.dp))
        for (player in game.players) {
            Row(Modifier.padding(vertical = 3.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                val user = player.user
                val presence = game.showsPresence(player)
                if (user != null) Avatar(graph, user.avatar, user.displayName, size = 28.dp, online = player.online.takeIf { presence })
                else BotAvatar(graph, player.botId.orEmpty(), player.name, player.bot, size = 28.dp, badge = presence && player.bot != null, language = game.language)
                Text(names.getValue(player.id), modifier = Modifier.weight(1f))
                Badge(t.inviteStatus(player.inviteStatus), tone = if (player.inviteStatus == InviteStatus.PENDING) Tone.Neutral else Tone.Primary)
            }
        }
        val me = game.me
        Spacer(Modifier.height(8.dp))
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            if (me?.inviteStatus == InviteStatus.PENDING) {
                Button(t.accept, viewModel::accept, icon = Icons.Check)
                Button(t.decline, viewModel::decline, variant = ButtonVariant.Ghost)
            }
            if (game.creatorPlayerId == game.myPlayerId) Button(t.cancelGame, viewModel::cancel, variant = ButtonVariant.Danger)
        }
    }
}

// Levels.

@Composable
fun LevelScreen(graph: AppGraph, viewModel: LevelViewModel, onNext: (Int) -> Unit, onBack: () -> Unit) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    val state by viewModel.state.collectAsStateWithLifecycle()
    val summary = state.summary
    if (summary == null) {
        // The level is still loading: the bar is there at once, so the page does not slide in empty.
        Column(Modifier.fillMaxSize()) { TopBar(null, onBack) }
        return
    }
    val level = summary.level
    val tiles = remember(level) { Encoding.placements(level.tiles) }
    val builder = state.builder
    val board = remember { BoardState() }
    val (status, tone) = previewText(t, state.preview)
    var showResult by remember { mutableStateOf(false) }
    var rankingOpen by remember { mutableStateOf(false) }
    val toaster = LocalToaster.current
    // The XP of a new best, shown under the best move in the top bar once synced.
    var xpChip by remember { mutableStateOf<String?>(null) }
    val newBest = state.result?.takeIf { it.newBest }
    LaunchedEffect(state.result) {
        val result = state.result
        showResult = result != null
        xpChip = null
        // A new best celebrates in the top bar, with its medal and XP; else a short toast.
        if (result != null && !result.newBest) {
            // It goes by itself, down by the rack.
            toaster.show(
                t.levelPlayed(result.medal, result.score, result.newBest),
                if (result.medal == Medal.None) Tone.Neutral else Tone.Primary,
                icon = if (result.medal == Medal.None) null else if (result.medal == Medal.Champion) Icons.Crown else Icons.Medal,
                iconColor = c.medal(result.medal),
                group = Toaster.LevelResult,
                bottom = true,
            )
        }
        // The move counted: the whole board again, like after a move in a game.
        if (result != null) board.viewport.showAll()
    }
    // While a new best celebrates, its XP goes to the top bar instead of a toast.
    if (newBest != null) DisposableEffect(newBest) { onDispose(toaster.receive(Toaster.LevelResult) { xpChip = it }) }
    // A new try starts with the first tile: the old result does not come back on recall.
    LaunchedEffect(builder.draft.isEmpty) { if (!builder.draft.isEmpty) showResult = false }
    // The result sits in the panel, the board stays free to search on.
    val shown = state.result?.takeIf { showResult && builder.draft.isEmpty }
    val next = state.next

    GamePlay(
        layout = remember(level) { BoardLayout(level.board) },
        tiles = tiles,
        builder = builder,
        onChange = viewModel::update,
        board = board,
        preview = state.preview,
        checking = state.checking,
        topBar = {
            TopBar(
                t.levelTitle(level.number),
                onBack,
                actions = {
                    // The best move with its word; a tap lays it out on the board again.
                    // A new best makes it pop and count up.
                    summary.best?.let { best ->
                        val word = state.bestWords.firstOrNull()
                        BestMovePill(
                            score = best.score,
                            label = { score -> if (word != null) "${word.uppercase()} · $score" else t.best(score) },
                            onClick = viewModel::showBest,
                            celebrate = newBest,
                            modifier = Modifier.padding(end = 8.dp),
                            chip = xpChip,
                            icon = { Icon(if (best.medal == Medal.Champion) Icons.Crown else Icons.Medal, size = 16.dp, color = c.medal(best.medal)) },
                        )
                    }
                    state.ranking?.let { ranking ->
                        IconButton(Icons.Users, { rankingOpen = true }, badge = ranking.count { !it.me })
                    }
                },
            )
        },
        panelTop = { MedalTrack(level, score = state.preview?.takeIf { it.valid }?.score, best = summary.best?.score) },
        overlay = { PuzzleOverlays(state.plays, state.result?.score, state.playedTiles) },
        status = {
            if (shown != null && shown.medal != Medal.Champion) Text(t.keepSearching, style = Schmubble.type.small, color = c.fgMuted, maxLines = 1)
            else if (shown == null) StatusLine(status, tone)
        },
        actions = {
            RecallOrShuffle(builder, true, viewModel::update)
            Spacer(Modifier.width(4.dp))
            when {
                shown != null && next != null -> Button(t.continueLevel(next), { onNext(next) }, Modifier.weight(1f), size = ButtonSize.Lg, icon = Icons.ChevronRight)
                shown != null -> Button(t.levels, onBack, Modifier.weight(1f), size = ButtonSize.Lg, icon = Icons.LayoutGrid)
                else -> PlayButton(state.preview, true, false, viewModel::play)
            }
        },
    )

    JokerSheet(builder.pendingJoker != null, state.alphabet, { l -> viewModel.update { it.chooseJoker(l) } }, { viewModel.update { it.cancelJoker() } })

    Sheet(open = rankingOpen, onDismiss = { rankingOpen = false }, title = t.friendsRanking) {
        state.ranking?.let { ranking ->
            if (ranking.none { !it.me }) Text(t.friendsEmpty, style = Schmubble.type.small, color = c.fgMuted)
            for (row in ranking) {
                val medal = Medal.entries.firstOrNull { m -> m.name.equals(row.medal, ignoreCase = true) } ?: Medal.None
                ListRow(
                    if (row.me) t.you else row.user.displayName,
                    leading = {
                        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                            Text("${row.rank}.", style = Schmubble.type.label, color = c.fgMuted, modifier = Modifier.width(24.dp))
                            Avatar(graph, row.user.avatar, row.user.displayName, size = 32.dp)
                        }
                    },
                    trailing = { Text(row.score.toString(), style = Schmubble.type.score, color = c.medal(medal)) },
                )
            }
        }
    }
}

/**
 * The points of the move being built on a scale up to the best possible
 * move, with a mark for every medal and one for the best so far, like
 * website/src/game/MedalTrack.tsx.
 */
@Composable
private fun MedalTrack(level: Level, score: Int?, best: Int?) {
    val c = Schmubble.colors
    val th = level.thresholds
    val max = th.champion.coerceAtLeast(1)
    val shown = score ?: 0
    val medals = listOf(Medal.Bronze to th.bronze, Medal.Silver to th.silver, Medal.Gold to th.gold, Medal.Champion to th.champion)
    val reached = medals.lastOrNull { shown >= it.second }?.first
    fun at(points: Int) = (points.toFloat() / max).coerceIn(0f, 1f)
    val fill by animateFloatAsState(at(shown), tween(300, easing = Motion.Ease), label = "track")
    val fillColor by animateColorAsState(if (reached != null) c.medal(reached) else c.fgSubtle.copy(alpha = 0.5f), Motion.tween(), label = "trackColor")

    BoxWithConstraints(Modifier.fillMaxWidth().padding(horizontal = 4.dp)) {
        val width = maxWidth
        Column {
            Box(Modifier.fillMaxWidth().height(16.dp), contentAlignment = Alignment.CenterStart) {
                Box(Modifier.fillMaxWidth().height(8.dp).clip(CircleShape).background(c.surface2)) {
                    Box(Modifier.fillMaxWidth(fill).fillMaxHeight().clip(CircleShape).background(fillColor))
                }
                if (best != null && best > 0) {
                    Box(
                        Modifier
                            .offset(x = width * at(best) - 1.dp)
                            .width(2.dp)
                            .height(16.dp)
                            .clip(CircleShape)
                            .background(c.fg),
                    )
                }
            }
            Box(Modifier.fillMaxWidth().height(32.dp)) {
                for ((medal, points) in medals) {
                    val center = if (medal == Medal.Champion) width - 10.dp else width * at(points)
                    val earned = shown >= points
                    Column(
                        Modifier.width(40.dp).offset(x = center - 20.dp),
                        horizontalAlignment = Alignment.CenterHorizontally,
                    ) {
                        val pop by animateFloatAsState(if (earned) 1.2f else 1f, Motion.bouncy(), label = "medalPop")
                        Icon(
                            if (medal == Medal.Champion) Icons.Crown else Icons.Medal,
                            Modifier.graphicsLayer { scaleX = pop; scaleY = pop },
                            size = 16.dp,
                            color = if (earned) c.medal(medal) else c.fgSubtle.copy(alpha = 0.6f),
                        )
                        Text(points.toString(), style = Schmubble.type.caption.copy(fontSize = 11.sp, lineHeight = 13.sp), color = c.fgMuted)
                    }
                }
            }
        }
    }
}
