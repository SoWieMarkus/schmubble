package sowiemark.us.schmubble.ui.shell

import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.Animatable
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.RowScope
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBars
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.statusBars
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.composed
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import kotlinx.coroutines.delay
import sowiemark.us.schmubble.ui.kit.CountDot
import sowiemark.us.schmubble.ui.kit.Divider
import sowiemark.us.schmubble.ui.kit.Icon
import sowiemark.us.schmubble.ui.kit.IconButton
import sowiemark.us.schmubble.ui.kit.Icons
import sowiemark.us.schmubble.ui.kit.Motion
import sowiemark.us.schmubble.ui.kit.PageTitle
import sowiemark.us.schmubble.ui.kit.Schmubble
import sowiemark.us.schmubble.ui.kit.Text

/** The height the tab bar covers above the navigation bar; pages leave room for it. */
val TabBarHeight = 64.dp

/** A tab; [content] replaces the icon, drawn in the ink of the tab. */
data class TabItem(
    val icon: ImageVector,
    val label: String,
    val badge: Int = 0,
    val content: (@Composable (ink: Color) -> Unit)? = null,
)

/** The bottom tabs; an indicator slides to the chosen one, from the tab [from] shown before. */
@Composable
fun TabBar(items: List<TabItem>, selected: Int, onSelect: (Int) -> Unit, modifier: Modifier = Modifier, from: Int = selected) {
    val c = Schmubble.colors
    Column(modifier.fillMaxWidth().background(c.surface.copy(alpha = 0.97f))) {
        Divider()
        BoxWithConstraints(Modifier.fillMaxWidth().height(TabBarHeight)) {
            val width = maxWidth / items.size
            val position = remember { Animatable(from.coerceAtLeast(0).toFloat()) }
            LaunchedEffect(selected) { position.animateTo(selected.coerceAtLeast(0).toFloat(), Motion.bouncy()) }
            val offset = width * position.value
            if (selected >= 0) {
                Box(
                    Modifier
                        .offset(x = offset + (width - 56.dp) / 2, y = 8.dp)
                        .width(56.dp)
                        .height(30.dp)
                        .clip(CircleShape)
                        .background(c.primarySoft),
                )
            }
            Row(Modifier.fillMaxSize()) {
                items.forEachIndexed { i, item ->
                    val active = i == selected
                    val ink by animateColorAsState(if (active) c.primaryInk else c.fgMuted, Motion.tween(Motion.Fast), label = "tabInk")
                    Column(
                        Modifier
                            .weight(1f)
                            .fillMaxSize()
                            .clickable(remember { MutableInteractionSource() }, null) { onSelect(i) },
                        horizontalAlignment = Alignment.CenterHorizontally,
                    ) {
                        Box(Modifier.padding(top = 11.dp).height(24.dp), contentAlignment = Alignment.Center) {
                            val tint = if (active) c.onPrimarySoft else ink
                            if (item.content != null) item.content.invoke(tint) else Icon(item.icon, size = 22.dp, color = tint)
                            if (item.badge > 0) CountDot(item.badge, Modifier.align(Alignment.TopEnd).offset(x = 12.dp, y = (-4).dp))
                        }
                        Spacer(Modifier.height(7.dp))
                        Text(item.label, style = Schmubble.type.caption.copy(fontSize = 11.sp, lineHeight = 13.sp), color = ink, maxLines = 1)
                    }
                }
            }
        }
        Spacer(Modifier.windowInsetsPadding(WindowInsets.navigationBars))
    }
}

/** The bar of a page that was opened from another one: back, title with an optional line below, actions. */
@Composable
fun TopBar(
    title: String?,
    onBack: (() -> Unit)?,
    modifier: Modifier = Modifier,
    actions: @Composable RowScope.() -> Unit = {},
    center: (@Composable () -> Unit)? = null,
    subtitle: String? = null,
) {
    val c = Schmubble.colors
    Row(
        modifier
            .fillMaxWidth()
            .background(c.bg.copy(alpha = 0.92f))
            .windowInsetsPadding(WindowInsets.statusBars)
            .height(56.dp)
            .padding(horizontal = 4.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        if (onBack != null) IconButton(Icons.ArrowLeft, onBack, tint = c.fg) else Spacer(Modifier.width(12.dp))
        Box(Modifier.weight(1f).padding(horizontal = 4.dp)) {
            if (center != null) center()
            else if (title != null) {
                Column {
                    Text(title, style = Schmubble.type.heading, maxLines = 1)
                    if (subtitle != null) Text(subtitle, style = Schmubble.type.caption, color = c.fgMuted, maxLines = 1)
                }
            }
        }
        actions()
    }
}

/**
 * A scrolling page with the big title of the website. [tabbed] pages leave
 * room for the tab bar below.
 */
@Composable
fun Page(
    title: String?,
    modifier: Modifier = Modifier,
    subtitle: String? = null,
    onBack: (() -> Unit)? = null,
    tabbed: Boolean = true,
    header: (@Composable RowScope.() -> Unit)? = null,
    content: @Composable ColumnScope.() -> Unit,
) {
    Column(Modifier.fillMaxSize()) {
        if (onBack != null) TopBar(null, onBack)
        Column(
            modifier
                .fillMaxSize()
                // Edge to edge the window does not shrink for the keyboard: the page does, so the
                // focused field scrolls into view above it.
                .imePadding()
                .verticalScroll(rememberScrollState())
                .then(if (onBack == null) Modifier.windowInsetsPadding(WindowInsets.statusBars) else Modifier)
                .padding(horizontal = 16.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
        ) {
            Column(Modifier.widthIn(max = 720.dp).fillMaxWidth(), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                Spacer(Modifier.height(if (onBack == null) 16.dp else 0.dp))
                if (title != null || header != null) {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        if (title != null) PageTitle(title, Modifier.weight(1f), subtitle)
                        header?.invoke(this)
                    }
                    Spacer(Modifier.height(4.dp))
                }
                content()
                Spacer(Modifier.height(if (tabbed) TabBarHeight + 32.dp else 32.dp))
                // The tab bar sits above the navigation bar of the system, so both need room.
                Spacer(Modifier.windowInsetsPadding(WindowInsets.navigationBars))
            }
        }
    }
}

/** Lets an item of a list fade and slide in, a little later for every [index]. */
fun Modifier.appear(index: Int = 0): Modifier = composed {
    // Only the first time: coming back to a page, its items are just there.
    var shown by rememberSaveable { mutableStateOf(false) }
    val progress = remember { Animatable(if (shown) 1f else 0f) }
    LaunchedEffect(Unit) {
        if (progress.value < 1f) {
            delay(35L * index.coerceAtMost(12))
            progress.animateTo(1f, Motion.tween(Motion.Slow))
        }
        shown = true
    }
    graphicsLayer {
        alpha = progress.value
        translationY = (1f - progress.value) * 12.dp.toPx()
    }
}

