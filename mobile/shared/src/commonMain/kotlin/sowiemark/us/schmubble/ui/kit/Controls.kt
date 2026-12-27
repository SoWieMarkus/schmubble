package sowiemark.us.schmubble.ui.kit

import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.animateDpAsState
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.togetherWith
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.LocalIndication
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.selection.toggleable
import androidx.compose.foundation.interaction.collectIsFocusedAsState
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.RowScope
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.focus.FocusDirection
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.input.VisualTransformation
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

enum class ButtonVariant { Primary, Secondary, Ghost, Danger, Soft }

enum class ButtonSize(val height: Dp, val padding: Dp, val icon: Dp) {
    Sm(32.dp, 12.dp, 16.dp),
    Md(40.dp, 16.dp, 18.dp),
    Lg(48.dp, 20.dp, 20.dp),
}

@Composable
fun Button(
    text: String,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    variant: ButtonVariant = ButtonVariant.Primary,
    size: ButtonSize = ButtonSize.Md,
    icon: ImageVector? = null,
    enabled: Boolean = true,
    loading: Boolean = false,
) {
    val c = Schmubble.colors
    val (background, ink, border) = when (variant) {
        ButtonVariant.Primary -> Triple(c.primary, c.onPrimary, null)
        ButtonVariant.Secondary -> Triple(c.surface, c.fg, c.line)
        ButtonVariant.Ghost -> Triple(Color.Transparent, c.fgMuted, null)
        ButtonVariant.Danger -> Triple(c.dangerSoft, c.danger, null)
        ButtonVariant.Soft -> Triple(c.primarySoft, c.onPrimarySoft, null)
    }
    val source = remember { MutableInteractionSource() }
    Row(
        modifier
            .pressScale(source)
            .alpha(if (enabled) 1f else 0.5f)
            .then(if (variant == ButtonVariant.Primary && enabled) Modifier.shadow(1.dp, Radii.Md, clip = false) else Modifier)
            .clip(Radii.Md)
            .background(background)
            .then(if (border != null) Modifier.border(1.dp, border, Radii.Md) else Modifier)
            .clickable(source, LocalIndication.current, enabled = enabled && !loading, onClick = onClick)
            .defaultMinSize(minHeight = size.height)
            .padding(horizontal = size.padding),
        horizontalArrangement = Arrangement.Center,
        verticalAlignment = Alignment.CenterVertically,
    ) {
        AnimatedContent(loading, transitionSpec = { fadeIn(Motion.tween(Motion.Fast)) togetherWith fadeOut(Motion.tween(Motion.Fast)) }, label = "button") { busy ->
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                if (busy) Spinner(size = size.icon, color = ink)
                else if (icon != null) Icon(icon, size = size.icon, color = ink)
                Text(text, style = Schmubble.type.button, color = ink, maxLines = 1)
            }
        }
    }
}

@Composable
fun IconButton(
    icon: ImageVector,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    size: Dp = 40.dp,
    tint: Color = Schmubble.colors.fgMuted,
    enabled: Boolean = true,
    badge: Int = 0,
) {
    val source = remember { MutableInteractionSource() }
    Box(
        modifier
            .size(size)
            .pressScale(source, 0.92f)
            .clip(Radii.Md)
            .clickable(source, LocalIndication.current, enabled = enabled, onClick = onClick)
            .alpha(if (enabled) 1f else 0.4f),
        contentAlignment = Alignment.Center,
    ) {
        Icon(icon, size = 22.dp, color = tint)
        if (badge > 0) CountDot(badge, Modifier.align(Alignment.TopEnd).offset((-2).dp, 2.dp))
    }
}

/** An icon with a small label below, for the action row of a game (56×48). */
@Composable
fun ActionButton(
    icon: ImageVector,
    label: String,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    enabled: Boolean = true,
    /** Points the player to this action, for example when no word fits. */
    highlight: Boolean = false,
) {
    val source = remember { MutableInteractionSource() }
    val c = Schmubble.colors
    Column(
        modifier
            .width(56.dp)
            .height(48.dp)
            .pressScale(source, 0.92f)
            .clip(Radii.Md)
            .then(if (highlight) Modifier.background(c.primarySoft).border(2.dp, c.primaryInk, Radii.Md) else Modifier)
            .clickable(source, LocalIndication.current, enabled = enabled, onClick = onClick)
            .alpha(if (enabled) 1f else 0.4f),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Center,
    ) {
        AnimatedContent(icon, transitionSpec = { fadeIn(Motion.tween(Motion.Fast)) togetherWith fadeOut(Motion.tween(Motion.Fast)) }, label = "action") {
            Icon(it, size = 20.dp, color = c.fg)
        }
        Spacer(Modifier.height(2.dp))
        Text(label, style = Schmubble.type.caption.copy(fontSize = 11.sp, lineHeight = 13.sp), color = c.fgMuted, maxLines = 1)
    }
}

@Composable
fun TextField(
    value: String,
    onValueChange: (String) -> Unit,
    modifier: Modifier = Modifier,
    label: String? = null,
    placeholder: String? = null,
    hint: String? = null,
    error: String? = null,
    leading: ImageVector? = null,
    password: Boolean = false,
    keyboardType: KeyboardType = KeyboardType.Text,
    imeAction: ImeAction = ImeAction.Next,
    onImeAction: (() -> Unit)? = null,
    enabled: Boolean = true,
) {
    val c = Schmubble.colors
    val type = Schmubble.type
    val source = remember { MutableInteractionSource() }
    val focused by source.collectIsFocusedAsState()
    var reveal by remember { mutableStateOf(false) }
    val focusManager = LocalFocusManager.current
    val borderColor by animateColorAsState(
        when {
            error != null -> c.danger
            focused -> c.primaryInk
            else -> c.line
        },
        Motion.tween(Motion.Fast),
        label = "border",
    )
    val borderWidth by animateDpAsState(if (focused) 1.5.dp else 1.dp, Motion.tween(Motion.Fast), label = "width")
    Column(modifier, verticalArrangement = Arrangement.spacedBy(6.dp)) {
        if (label != null) Text(label, style = type.label, color = c.fg)
        BasicTextField(
            value = value,
            onValueChange = onValueChange,
            enabled = enabled,
            singleLine = true,
            interactionSource = source,
            textStyle = type.body.copy(color = c.fg, fontSize = 16.sp),
            cursorBrush = SolidColor(c.primaryInk),
            visualTransformation = if (password && !reveal) PasswordVisualTransformation() else VisualTransformation.None,
            keyboardOptions = KeyboardOptions(
                keyboardType = if (password) KeyboardType.Password else keyboardType,
                imeAction = imeAction,
                autoCorrectEnabled = !password && keyboardType == KeyboardType.Text,
            ),
            // Without an own action the key does what it says: Next moves on, Done closes the keyboard.
            keyboardActions = KeyboardActions(onAny = {
                when {
                    onImeAction != null -> onImeAction()
                    imeAction == ImeAction.Next -> focusManager.moveFocus(FocusDirection.Down)
                    else -> focusManager.clearFocus()
                }
            }),
            modifier = Modifier.fillMaxWidth(),
            decorationBox = { inner ->
                Row(
                    Modifier
                        .fillMaxWidth()
                        .heightIn(min = 44.dp)
                        .clip(Radii.Md)
                        .background(c.surface)
                        .border(borderWidth, borderColor, Radii.Md)
                        .padding(start = if (leading != null) 10.dp else 12.dp, end = 4.dp),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    if (leading != null) {
                        Icon(leading, size = 18.dp, color = c.fgSubtle)
                        Spacer(Modifier.width(8.dp))
                    }
                    Box(Modifier.weight(1f).padding(vertical = 10.dp)) {
                        if (value.isEmpty() && placeholder != null) Text(placeholder, color = c.fgSubtle, style = type.body.copy(fontSize = 16.sp), maxLines = 1)
                        inner()
                    }
                    if (password) {
                        IconButton(if (reveal) Icons.EyeOff else Icons.Eye, onClick = { reveal = !reveal }, size = 36.dp, tint = c.fgSubtle)
                    } else {
                        Spacer(Modifier.width(8.dp))
                    }
                }
            },
        )
        when {
            error != null -> Text(error, style = type.small, color = c.danger)
            hint != null -> Text(hint, style = type.small, color = c.fgMuted)
        }
    }
}

/** A section of a page: flat, without box or border, so it sits on the page like the rest. */
@Composable
fun Card(
    modifier: Modifier = Modifier,
    onClick: (() -> Unit)? = null,
    @Suppress("UNUSED_PARAMETER") highlight: Color? = null,
    padding: PaddingValues = PaddingValues(vertical = 8.dp),
    content: @Composable ColumnScope.() -> Unit,
) {
    Column(
        modifier
            .fillMaxWidth()
            .then(if (onClick != null) Modifier.clickable(onClick = onClick) else Modifier)
            .padding(padding),
        content = content,
    )
}

/** A list of rows, flat on the page. */
@Composable
fun ListGroup(modifier: Modifier = Modifier, highlight: Color? = null, content: @Composable ColumnScope.() -> Unit) {
    Column(modifier.fillMaxWidth(), content = content)
}

@Composable
fun ListRow(
    title: String,
    modifier: Modifier = Modifier,
    subtitle: String? = null,
    onClick: (() -> Unit)? = null,
    leading: (@Composable () -> Unit)? = null,
    trailing: (@Composable RowScope.() -> Unit)? = null,
    titleColor: Color = Color.Unspecified,
    enabled: Boolean = true,
) {
    val c = Schmubble.colors
    Row(
        modifier
            .fillMaxWidth()
            .then(if (onClick != null) Modifier.clickable(enabled = enabled, onClick = onClick) else Modifier)
            .alpha(if (enabled) 1f else 0.5f)
            .heightIn(min = 56.dp)
            .padding(vertical = 8.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        leading?.invoke()
        Column(Modifier.weight(1f)) {
            Text(title, style = Schmubble.type.bodyStrong, color = titleColor, maxLines = 1)
            if (subtitle != null) Text(subtitle, style = Schmubble.type.small, color = c.fgMuted, maxLines = 2)
        }
        trailing?.invoke(this)
    }
}

/** Turns something on or off right away. [label] names it for screen readers. */
@Composable
fun Switch(on: Boolean, onChange: (Boolean) -> Unit, label: String, modifier: Modifier = Modifier, enabled: Boolean = true) {
    val c = Schmubble.colors
    val offset by animateDpAsState(if (on) 20.dp else 0.dp, Motion.bouncy(), label = "switch")
    val track by animateColorAsState(if (on) c.primary else c.line, Motion.tween(Motion.Fast), label = "track")
    Box(
        modifier
            .size(48.dp, 28.dp)
            .alpha(if (enabled) 1f else 0.5f)
            .clip(CircleShape)
            .background(track)
            .toggleable(on, enabled = enabled, role = Role.Switch, onValueChange = onChange)
            .semantics { contentDescription = label }
            .padding(4.dp),
    ) {
        Box(Modifier.offset(x = offset).size(20.dp).clip(CircleShape).background(Color.White))
    }
}

/** A row of options with an indicator that slides to the chosen one. */
@Composable
fun <T> Segmented(
    options: List<Pair<T, String>>,
    selected: T,
    onSelect: (T) -> Unit,
    modifier: Modifier = Modifier,
    height: Dp = 36.dp,
    /** Drawn before the label, for example a flag; gets whether the option is chosen. */
    leading: (@Composable (T, Boolean) -> Unit)? = null,
) {
    val c = Schmubble.colors
    val index = options.indexOfFirst { it.first == selected }.coerceAtLeast(0)
    BoxWithConstraints(
        modifier
            .fillMaxWidth()
            .height(height)
            .clip(Radii.Md)
            .background(c.surface2)
            .border(1.dp, c.line, Radii.Md)
            .padding(3.dp),
    ) {
        val width = maxWidth / options.size.coerceAtLeast(1)
        val offset by animateDpAsState(width * index, Motion.bouncy(), label = "segment")
        Box(
            Modifier
                .offset(x = offset)
                .width(width)
                .fillMaxHeight()
                .shadow(1.5.dp, RoundedCornerShape(6.dp))
                .clip(RoundedCornerShape(6.dp))
                .background(c.surface),
        )
        Row(Modifier.fillMaxWidth().fillMaxHeight()) {
            options.forEachIndexed { i, (value, label) ->
                val ink by animateColorAsState(if (i == index) c.fg else c.fgMuted, Motion.tween(Motion.Fast), label = "ink")
                Box(
                    Modifier
                        .weight(1f)
                        .fillMaxHeight()
                        .clip(RoundedCornerShape(6.dp))
                        .clickable { onSelect(value) },
                    contentAlignment = Alignment.Center,
                ) {
                    Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                        leading?.invoke(value, i == index)
                        if (label.isNotEmpty()) Text(label, style = Schmubble.type.label, color = ink, maxLines = 1, textAlign = TextAlign.Center)
                    }
                }
            }
        }
    }
}

/** A choice that can be on or off, like an opponent in the new game form. */
@Composable
fun Chip(
    label: String,
    selected: Boolean,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    leading: (@Composable () -> Unit)? = null,
    enabled: Boolean = true,
) {
    val c = Schmubble.colors
    val background by animateColorAsState(if (selected) c.primarySoft else c.surface, Motion.tween(Motion.Fast), label = "chip")
    val border by animateColorAsState(if (selected) c.primaryInk else c.line, Motion.tween(Motion.Fast), label = "chipBorder")
    val source = remember { MutableInteractionSource() }
    Row(
        modifier
            .pressScale(source, 0.95f)
            .alpha(if (enabled) 1f else 0.5f)
            .clip(CircleShape)
            .background(background)
            .border(BorderStroke(1.dp, border), CircleShape)
            .clickable(source, LocalIndication.current, enabled = enabled, onClick = onClick)
            .height(36.dp)
            .padding(start = if (leading != null) 4.dp else 14.dp, end = 14.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        leading?.invoke()
        Text(label, style = Schmubble.type.label, color = if (selected) c.onPrimarySoft else c.fg, maxLines = 1)
        if (selected) Icon(Icons.Check, size = 16.dp, color = c.primaryInk)
    }
}

/**
 * A card in a grid of choices, like a board or a skin: the chosen one is tinted, outlined and
 * carries a check in its corner, in the same language as a selected [Chip].
 */
@Composable
fun SelectableCard(
    selected: Boolean,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    enabled: Boolean = true,
    content: @Composable ColumnScope.() -> Unit,
) {
    val c = Schmubble.colors
    val background by animateColorAsState(if (selected) c.primarySoft else c.surface.copy(alpha = 0f), Motion.tween(Motion.Fast), label = "card")
    val border by animateColorAsState(if (selected) c.primaryInk else c.line, Motion.tween(Motion.Fast), label = "cardBorder")
    val width by animateDpAsState(if (selected) 2.dp else 1.dp, Motion.tween(Motion.Fast), label = "cardBorderWidth")
    val source = remember { MutableInteractionSource() }
    Box(modifier.pressScale(source)) {
        Column(
            Modifier
                .fillMaxWidth()
                .clip(Radii.Lg)
                .background(background)
                .border(width, border, Radii.Lg)
                .clickable(source, LocalIndication.current, enabled = enabled, onClick = onClick)
                .padding(vertical = 8.dp, horizontal = 4.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.spacedBy(4.dp),
            content = content,
        )
        SelectedBadge(selected, Modifier.align(Alignment.TopEnd).offset(x = 4.dp, y = (-4).dp))
    }
}

/** The check that marks the chosen one of several; it pops in when [selected] turns on. */
@Composable
fun SelectedBadge(selected: Boolean, modifier: Modifier = Modifier) {
    val c = Schmubble.colors
    val shown by animateFloatAsState(if (selected) 1f else 0f, Motion.bouncy(), label = "badge")
    if (shown <= 0.01f) return
    Box(
        modifier
            .graphicsLayer { scaleX = shown; scaleY = shown; alpha = shown.coerceIn(0f, 1f) }
            .size(20.dp)
            .clip(CircleShape)
            .background(c.primaryInk)
            .border(1.5.dp, c.bg, CircleShape),
        contentAlignment = Alignment.Center,
    ) {
        Icon(Icons.Check, size = 12.dp, color = c.bg)
    }
}

enum class Tone { Neutral, Primary, Danger }

@Composable
fun Badge(text: String, modifier: Modifier = Modifier, tone: Tone = Tone.Neutral) {
    val c = Schmubble.colors
    val (bg, ink) = when (tone) {
        Tone.Neutral -> c.surface2 to c.fgMuted
        Tone.Primary -> c.primarySoft to c.onPrimarySoft
        Tone.Danger -> c.dangerSoft to c.danger
    }
    Box(modifier.height(24.dp).clip(CircleShape).background(bg).padding(horizontal = 10.dp), contentAlignment = Alignment.Center) {
        Text(text, style = Schmubble.type.caption.copy(fontWeight = FontWeight.SemiBold), color = ink, maxLines = 1)
    }
}

@Composable
fun CountDot(count: Int, modifier: Modifier = Modifier) {
    val c = Schmubble.colors
    Box(
        modifier.defaultMinSize(16.dp, 16.dp).clip(CircleShape).background(c.primary).padding(horizontal = 4.dp),
        contentAlignment = Alignment.Center,
    ) {
        Text(if (count > 9) "9+" else count.toString(), style = Schmubble.type.caption.copy(fontSize = 10.sp, lineHeight = 12.sp, fontWeight = FontWeight.Bold), color = c.onPrimary)
    }
}

@Composable
fun PageTitle(text: String, modifier: Modifier = Modifier, subtitle: String? = null) {
    Column(modifier, verticalArrangement = Arrangement.spacedBy(4.dp)) {
        Text(text, style = Schmubble.type.pageTitle)
        if (subtitle != null) Text(subtitle, color = Schmubble.colors.fgMuted)
    }
}

@Composable
fun SectionTitle(text: String, modifier: Modifier = Modifier, count: Int? = null, trailing: (@Composable () -> Unit)? = null) {
    val c = Schmubble.colors
    Row(modifier.fillMaxWidth().padding(top = 8.dp, bottom = 2.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
        Text(text.uppercase(), style = Schmubble.type.overline, color = c.fgMuted)
        if (count != null && count > 0) {
            Box(Modifier.height(20.dp).clip(CircleShape).background(c.surface2).padding(horizontal = 7.dp), contentAlignment = Alignment.Center) {
                Text(count.toString(), style = Schmubble.type.caption.copy(fontWeight = FontWeight.SemiBold), color = c.fgMuted)
            }
        }
        Spacer(Modifier.weight(1f))
        trailing?.invoke()
    }
}

@Composable
fun EmptyState(title: String, modifier: Modifier = Modifier, text: String? = null, icon: ImageVector? = null, action: (@Composable () -> Unit)? = null) {
    val c = Schmubble.colors
    Column(
        modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 28.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        if (icon != null) {
            Box(Modifier.size(48.dp).clip(CircleShape).background(c.surface2), contentAlignment = Alignment.Center) {
                Icon(icon, size = 22.dp, color = c.fgMuted)
            }
        }
        Text(title, style = Schmubble.type.heading.copy(fontSize = 20.sp), textAlign = TextAlign.Center)
        if (text != null) Text(text, color = c.fgMuted, textAlign = TextAlign.Center)
        if (action != null) {
            Spacer(Modifier.height(4.dp))
            action()
        }
    }
}

/** A thin bar for progress between 0 and 1. */
@Composable
fun ProgressBar(progress: Float, modifier: Modifier = Modifier, color: Color = Schmubble.colors.primary) {
    val c = Schmubble.colors
    val animated by androidx.compose.animation.core.animateFloatAsState(progress.coerceIn(0f, 1f), Motion.tween(Motion.Slow), label = "progress")
    Box(modifier.fillMaxWidth().height(6.dp).clip(CircleShape).background(c.surface2)) {
        Box(Modifier.fillMaxWidth(animated).fillMaxHeight().clip(CircleShape).background(color))
    }
}
