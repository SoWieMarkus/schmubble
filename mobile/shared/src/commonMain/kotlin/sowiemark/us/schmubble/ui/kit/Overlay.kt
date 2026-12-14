package sowiemark.us.schmubble.ui.kit

import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.MutableTransitionState
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.scaleIn
import androidx.compose.animation.slideInVertically
import androidx.compose.animation.slideOutVertically
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.gestures.Orientation
import androidx.compose.foundation.gestures.draggable
import androidx.compose.foundation.gestures.rememberDraggableState
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.RowScope
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.asPaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBars
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBars
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.Stable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableStateListOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.Alignment
import androidx.compose.ui.ExperimentalComposeUiApi
import androidx.compose.ui.Modifier
import androidx.compose.ui.backhandler.BackHandler
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

/**
 * Sheets and toasts are drawn by the root of the app above everything else,
 * in the same composition, so they share the theme and texts and animate
 * like the rest of the UI.
 */
@Stable
class OverlayHost {
    internal val entries = mutableStateListOf<OverlayEntry>()
}

internal class OverlayEntry(content: @Composable () -> Unit) {
    var content by mutableStateOf(content)
}

val LocalOverlayHost = staticCompositionLocalOf { OverlayHost() }

/** Shows [content] above the whole app while this is in the composition. */
@Composable
fun Overlay(content: @Composable () -> Unit) {
    val host = LocalOverlayHost.current
    val entry = remember { OverlayEntry(content) }
    entry.content = content
    DisposableEffect(host) {
        host.entries += entry
        onDispose { host.entries -= entry }
    }
}

@Composable
fun OverlayLayer(host: OverlayHost) {
    for (entry in host.entries) key(entry) { entry.content() }
}

/**
 * A bottom sheet: the page dims, the sheet slides up and can be pulled
 * down to close it. [footer] stays at the bottom while the content scrolls.
 */
@OptIn(ExperimentalComposeUiApi::class)
@Composable
fun Sheet(
    open: Boolean,
    onDismiss: () -> Unit,
    title: String? = null,
    footer: (@Composable RowScope.() -> Unit)? = null,
    content: @Composable ColumnScope.() -> Unit,
) {
    val state = remember { MutableTransitionState(false) }
    state.targetState = open
    if (!state.currentState && !state.targetState && state.isIdle) return
    Overlay {
        val c = Schmubble.colors
        val scope = rememberCoroutineScope()
        val drag = remember { Animatable(0f) }
        val density = LocalDensity.current
        LaunchedEffect(open) { if (open) drag.snapTo(0f) }
        if (open) BackHandler(onBack = onDismiss)
        Box(Modifier.fillMaxSize()) {
            AnimatedVisibility(state, enter = fadeIn(Motion.tween()), exit = fadeOut(Motion.tween(Motion.Fast))) {
                Box(
                    Modifier
                        .fillMaxSize()
                        .background(c.scrim)
                        .clickable(remember { MutableInteractionSource() }, null, onClick = onDismiss),
                )
            }
            AnimatedVisibility(
                state,
                modifier = Modifier.align(Alignment.BottomCenter),
                // Slides up and settles, without bouncing past its place.
                enter = slideInVertically(androidx.compose.animation.core.tween(Motion.Page, easing = Motion.PageEase)) { it },
                exit = slideOutVertically(Motion.tween(Motion.Fast)) { it },
            ) {
                Column(
                    Modifier
                        .widthIn(max = 640.dp)
                        .fillMaxWidth()
                        .windowInsetsPadding(WindowInsets.statusBars)
                        .padding(top = 24.dp)
                        .graphicsLayer { translationY = drag.value }
                        .shadow(24.dp, RoundedCornerShape(topStart = Radii.sheet, topEnd = Radii.sheet))
                        .clip(RoundedCornerShape(topStart = Radii.sheet, topEnd = Radii.sheet))
                        .background(c.surface)
                        .clickable(remember { MutableInteractionSource() }, null) {}
                        .imePadding()
                        .windowInsetsPadding(WindowInsets.navigationBars),
                ) {
                    // The handle and the title can be pulled down to close the sheet.
                    Column(
                        Modifier
                            .fillMaxWidth()
                            .draggable(
                                rememberDraggableState { delta -> scope.launch { drag.snapTo((drag.value + delta).coerceAtLeast(0f)) } },
                                Orientation.Vertical,
                                onDragStopped = { velocity ->
                                    if (drag.value > with(density) { 120.dp.toPx() } || velocity > 1200f) onDismiss()
                                    else drag.animateTo(0f, Motion.snappy())
                                },
                            ),
                        horizontalAlignment = Alignment.CenterHorizontally,
                    ) {
                        Spacer(Modifier.height(10.dp))
                        Box(Modifier.width(40.dp).height(5.dp).clip(CircleShape).background(c.lineStrong))
                        if (title != null) {
                            Text(
                                title,
                                style = Schmubble.type.title.copy(fontSize = 20.sp),
                                modifier = Modifier.fillMaxWidth().padding(start = 20.dp, end = 20.dp, top = 14.dp, bottom = 4.dp),
                            )
                        } else {
                            Spacer(Modifier.height(10.dp))
                        }
                    }
                    Column(
                        Modifier
                            .weight(1f, fill = false)
                            .verticalScroll(rememberScrollState())
                            .padding(horizontal = 20.dp, vertical = 12.dp),
                        verticalArrangement = Arrangement.spacedBy(12.dp),
                        content = content,
                    )
                    if (footer != null) {
                        Divider()
                        Row(
                            Modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 12.dp),
                            horizontalArrangement = Arrangement.spacedBy(8.dp, Alignment.End),
                            verticalAlignment = Alignment.CenterVertically,
                            content = footer,
                        )
                    }
                }
            }
        }
    }
}

/** Asks before something that cannot be undone. */
@Composable
fun ConfirmSheet(
    open: Boolean,
    title: String,
    text: String?,
    confirm: String,
    cancel: String,
    onConfirm: () -> Unit,
    onDismiss: () -> Unit,
    danger: Boolean = true,
) {
    Sheet(
        open = open,
        onDismiss = onDismiss,
        title = title,
        footer = {
            Button(cancel, onDismiss, variant = ButtonVariant.Ghost)
            Button(confirm, onConfirm, variant = if (danger) ButtonVariant.Danger else ButtonVariant.Primary)
        },
    ) {
        if (text != null) Text(text, color = Schmubble.colors.fgMuted)
    }
}

/** Short notices at the top of the screen, like sonner on the website. */
@Stable
class Toaster {
    internal data class Toast(
        val id: Long,
        val message: String,
        val tone: Tone,
        val icon: ImageVector? = null,
        val iconColor: Color? = null,
        val group: String? = null,
        val extra: String? = null,
        // Counts up when [extra] arrives, so the toast stays a while longer.
        val version: Int = 0,
        // Shown at the bottom, above the panel of the screen, instead of at the top.
        val bottom: Boolean = false,
    )

    internal val toasts = mutableStateListOf<Toast>()
    private var next = 0L

    /** How far toasts at the bottom stay from the bottom edge, set by a screen with a panel there. */
    var bottomOffset by mutableStateOf(0.dp)

    /** Shows [message]; a toast of the same [group] is replaced. [bottom] shows it above the panel at the bottom. */
    fun show(
        message: String,
        tone: Tone = Tone.Neutral,
        icon: ImageVector? = null,
        iconColor: Color? = null,
        group: String? = null,
        bottom: Boolean = false,
    ) {
        toasts.removeAll { it.message == message || (group != null && it.group == group) }
        toasts += Toast(next++, message, tone, icon, iconColor, group, bottom = bottom)
        while (toasts.size > 3) toasts.removeAt(0)
    }

    private val receivers = mutableMapOf<String, (String) -> Unit>()

    /**
     * Adds a small chip like "+20 XP" to the toast of [group], or hands it to whoever
     * [receive]s it in place of a toast; false when there is neither.
     */
    fun attach(group: String, extra: String): Boolean {
        val index = toasts.indexOfLast { it.group == group }
        if (index < 0) return receivers[group]?.invoke(extra) != null
        val toast = toasts[index]
        toasts[index] = toast.copy(extra = extra, version = toast.version + 1)
        return true
    }

    /**
     * Takes the chips of [group] while no toast of it is shown, like the XP of a new best
     * that celebrates in the top bar instead. Returns the function that stops it.
     */
    fun receive(group: String, onExtra: (String) -> Unit): () -> Unit {
        receivers[group] = onExtra
        return { if (receivers[group] === onExtra) receivers.remove(group) }
    }

    companion object {
        /** The result of a played level, which the XP of its medal joins once synced. */
        const val LevelResult = "level-result"
    }

    fun error(message: String) = show(message, Tone.Danger)

    internal fun dismiss(id: Long) {
        toasts.removeAll { it.id == id }
    }
}

val LocalToaster = staticCompositionLocalOf { Toaster() }

@Composable
fun ToastLayer(toaster: Toaster) {
    Box(Modifier.fillMaxSize()) {
        Column(
            Modifier.fillMaxWidth().windowInsetsPadding(WindowInsets.safeDrawing).padding(top = 8.dp, start = 16.dp, end = 16.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            for (toast in toaster.toasts) if (!toast.bottom) key(toast.id) { ToastItem(toaster, toast) }
        }
        // Toasts at the bottom sit just above the panel of the screen, like the rack of a level.
        val navigation = WindowInsets.navigationBars.asPaddingValues().calculateBottomPadding()
        Column(
            Modifier
                .align(Alignment.BottomCenter)
                .fillMaxWidth()
                .padding(bottom = maxOf(toaster.bottomOffset, navigation) + 8.dp, start = 16.dp, end = 16.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            for (toast in toaster.toasts) if (toast.bottom) key(toast.id) { ToastItem(toaster, toast) }
        }
    }
}

@Composable
private fun ToastItem(toaster: Toaster, toast: Toaster.Toast) {
    val c = Schmubble.colors
    // Top toasts come down from above, bottom ones rise from below.
    val from = if (toast.bottom) 2 else -2
    val visible = remember { MutableTransitionState(false) }
    LaunchedEffect(toast.version) {
        visible.targetState = true
        delay(if (toast.tone == Tone.Danger) 4500 else 3000)
        visible.targetState = false
        delay(Motion.Normal.toLong())
        toaster.dismiss(toast.id)
    }
    AnimatedVisibility(
        visible,
        enter = slideInVertically(Motion.bouncy()) { it * from } + fadeIn(Motion.tween()),
        exit = slideOutVertically(Motion.tween()) { it * from } + fadeOut(Motion.tween()),
    ) {
        Row(
            Modifier
                .widthIn(max = 480.dp)
                .shadow(12.dp, Radii.Lg)
                .clip(Radii.Lg)
                .background(c.surface)
                .border(1.dp, c.line, Radii.Lg)
                .clickable { visible.targetState = false }
                .heightIn(min = 48.dp)
                .padding(horizontal = 14.dp, vertical = 10.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(10.dp),
        ) {
            if (toast.icon != null) {
                // A medal or the like springs in a moment after the toast.
                val pop = remember { Animatable(0f) }
                LaunchedEffect(Unit) {
                    delay(120)
                    pop.animateTo(1f, Motion.bouncy())
                }
                Icon(
                    toast.icon,
                    Modifier.graphicsLayer {
                        scaleX = pop.value
                        scaleY = pop.value
                        rotationZ = (1f - pop.value) * -40f
                    },
                    size = 20.dp,
                    color = toast.iconColor ?: c.fg,
                )
            } else {
                when (toast.tone) {
                    Tone.Danger -> Icon(Icons.CircleAlert, size = 18.dp, color = c.danger)
                    Tone.Primary -> Icon(Icons.Check, size = 18.dp, color = c.primaryInk)
                    Tone.Neutral -> Icon(Icons.Info, size = 18.dp, color = c.fgMuted)
                }
            }
            // The message wraps if it must, the chip next to it stays on one line.
            Text(toast.message, Modifier.weight(1f, fill = false), style = Schmubble.type.label, color = c.fg)
            AnimatedVisibility(
                toast.extra != null,
                enter = scaleIn(Motion.bouncy(), initialScale = 0.4f) + fadeIn(Motion.tween(Motion.Fast)),
            ) {
                Text(
                    toast.extra.orEmpty(),
                    Modifier
                        .clip(CircleShape)
                        .background(c.primaryInk.copy(alpha = 0.14f))
                        .padding(horizontal = 8.dp, vertical = 2.dp),
                    style = Schmubble.type.label,
                    color = c.primaryInk,
                    maxLines = 1,
                )
            }
        }
    }
}

/** Provides the overlay host and the toaster and draws them above [content]. */
@Composable
fun OverlayRoot(content: @Composable () -> Unit) {
    val host = remember { OverlayHost() }
    val toaster = remember { Toaster() }
    CompositionLocalProvider(LocalOverlayHost provides host, LocalToaster provides toaster) {
        Box(Modifier.fillMaxSize().background(Schmubble.colors.bg)) {
            content()
            OverlayLayer(host)
            ToastLayer(toaster)
        }
    }
}
