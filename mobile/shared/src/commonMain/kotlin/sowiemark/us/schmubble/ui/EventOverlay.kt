package sowiemark.us.schmubble.ui

import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.MutableTransitionState
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.scaleIn
import androidx.compose.animation.scaleOut
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.requiredSize
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.ExperimentalComposeUiApi
import androidx.compose.ui.Modifier
import androidx.compose.ui.backhandler.BackHandler
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.drawscope.rotate
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import sowiemark.us.schmubble.AppGraph
import sowiemark.us.schmubble.api.DailyEventDto
import sowiemark.us.schmubble.api.skinUrl
import sowiemark.us.schmubble.ui.i18n.LocalTexts
import sowiemark.us.schmubble.ui.kit.Burst
import sowiemark.us.schmubble.ui.kit.Button
import sowiemark.us.schmubble.ui.kit.Icon
import sowiemark.us.schmubble.ui.kit.Icons
import sowiemark.us.schmubble.ui.kit.Motion
import sowiemark.us.schmubble.ui.kit.Overlay
import sowiemark.us.schmubble.ui.kit.Schmubble
import sowiemark.us.schmubble.ui.kit.Text
import sowiemark.us.schmubble.ui.kit.TileBack

/**
 * Celebrates a completed event: its days light up in a ring, then the icon
 * of the event turns into the skin it rewards, with confetti.
 */
@OptIn(ExperimentalComposeUiApi::class)
@Composable
fun EventOverlay(graph: AppGraph, event: DailyEventDto?, onDismiss: () -> Unit) {
    // Keeps the last event while the card fades out.
    var shown by remember { mutableStateOf<DailyEventDto?>(null) }
    val visible = remember { MutableTransitionState(false) }
    LaunchedEffect(event?.id) {
        visible.targetState = false
        if (event != null) {
            // Lets the animations of the move that completed the event come first.
            delay(1500)
            shown = event
            visible.targetState = true
        }
    }
    val current = shown ?: return
    if (!visible.currentState && !visible.targetState && visible.isIdle) return
    Overlay {
        val c = Schmubble.colors
        val t = LocalTexts.current
        if (visible.targetState) BackHandler(onBack = onDismiss)
        Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
            AnimatedVisibility(visible, enter = fadeIn(Motion.tween()), exit = fadeOut(Motion.tween(Motion.Fast))) {
                Box(Modifier.fillMaxSize().background(c.scrim).clickable(remember { MutableInteractionSource() }, null, onClick = onDismiss))
            }
            AnimatedVisibility(
                visible,
                enter = scaleIn(Motion.bouncy(), initialScale = 0.8f) + fadeIn(Motion.tween()),
                exit = scaleOut(Motion.tween(Motion.Fast), targetScale = 0.9f) + fadeOut(Motion.tween(Motion.Fast)),
            ) {
                Column(
                    Modifier
                        .padding(24.dp)
                        .widthIn(max = 360.dp)
                        .fillMaxWidth()
                        .shadow(24.dp, RoundedCornerShape(24.dp))
                        .clip(RoundedCornerShape(24.dp))
                        .background(c.surface)
                        .clickable(remember { MutableInteractionSource() }, null) {}
                        .padding(start = 24.dp, end = 24.dp, top = 36.dp, bottom = 28.dp),
                    horizontalAlignment = Alignment.CenterHorizontally,
                    verticalArrangement = Arrangement.spacedBy(12.dp),
                ) {
                    EventReveal(current, graph.account.api().skinUrl(current.skin))
                    Spacer(Modifier.height(4.dp))
                    Text(t.eventCompleted, style = Schmubble.type.pageTitle.copy(fontSize = 28.sp, lineHeight = 32.sp), textAlign = TextAlign.Center)
                    Text(t.eventAwarded(current.name.of(t.code)), style = Schmubble.type.body, color = c.primaryInk, textAlign = TextAlign.Center)
                    Text(t.eventProgress(current.played, current.total), style = Schmubble.type.small, color = c.fgMuted, textAlign = TextAlign.Center)
                    Spacer(Modifier.height(2.dp))
                    Button(t.levelUpContinue, onDismiss, modifier = Modifier.fillMaxWidth())
                }
            }
        }
    }
}

/** The ring of days fills around the icon, then the icon turns into the skin. */
@Composable
private fun EventReveal(event: DailyEventDto, skinUrl: String) {
    val c = Schmubble.colors
    val haptics = LocalHapticFeedback.current
    val days = event.total.coerceAtLeast(1)
    // How many days are lit, the last one partly.
    val lit = remember(event.id) { Animatable(0f) }
    val icon = remember(event.id) { Animatable(0.8f) }
    val turn = remember(event.id) { Animatable(-270f) }
    val scale = remember(event.id) { Animatable(0.4f) }
    val glow = remember(event.id) { Animatable(0f) }
    var revealed by remember(event.id) { mutableStateOf(false) }
    LaunchedEffect(event.id) {
        delay(250)
        launch { icon.animateTo(1.15f, tween(1000, easing = LinearEasing)) }
        lit.animateTo(days.toFloat(), tween(1000, easing = LinearEasing))
        icon.animateTo(0f, Motion.tween(Motion.Fast))
        revealed = true
        haptics.performHapticFeedback(HapticFeedbackType.LongPress)
        launch { glow.animateTo(1f, Motion.tween(600)) }
        launch { scale.animateTo(1f, Motion.bouncy()) }
        turn.animateTo(0f, Motion.tween(800))
    }
    Box(Modifier.size(150.dp), contentAlignment = Alignment.Center) {
        if (revealed) {
            Rays({ glow.value }, Modifier.requiredSize(340.dp))
            Burst(event.id, Modifier.requiredSize(340.dp), count = 44)
        }
        Canvas(Modifier.fillMaxSize()) {
            val stroke = 7.dp.toPx()
            val inset = stroke
            val arc = Size(size.width - inset * 2, size.height - inset * 2)
            val step = 360f / days
            val gap = if (days > 1) step * 0.25f else 0f
            for (day in 0 until days) {
                val start = -90f + step * day + gap / 2
                drawArc(c.line, start, step - gap, useCenter = false, topLeft = Offset(inset, inset), size = arc, style = Stroke(stroke))
                val on = (lit.value - day).coerceIn(0f, 1f)
                if (on > 0f) drawArc(c.gold.copy(alpha = on), start, step - gap, useCenter = false, topLeft = Offset(inset, inset), size = arc, style = Stroke(stroke))
            }
        }
        if (revealed) {
            TileBack(
                80.dp,
                Modifier.graphicsLayer {
                    rotationY = turn.value
                    scaleX = scale.value
                    scaleY = scale.value
                    cameraDistance = 12f * density
                },
                skinUrl = skinUrl,
            )
        } else {
            Icon(
                Icons.rememberEvent(event.iconPaths) ?: Icons.Gift,
                Modifier.graphicsLayer { scaleX = icon.value; scaleY = icon.value },
                size = 60.dp,
                color = c.gold,
            )
        }
    }
}

/** Rays of light turning slowly behind the skin. */
@Composable
private fun Rays(alpha: () -> Float, modifier: Modifier = Modifier) {
    val gold = Schmubble.colors.gold
    val angle by rememberInfiniteTransition(label = "rays").animateFloat(0f, 360f, infiniteRepeatable(tween(24_000, easing = LinearEasing)), label = "angle")
    Canvas(modifier) {
        val brush = Brush.radialGradient(0.25f to gold.copy(alpha = 0.3f * alpha()), 1f to Color.Transparent)
        rotate(angle) {
            for (ray in 0 until 12) drawArc(brush, ray * 30f, 12f, useCenter = true)
        }
    }
}
