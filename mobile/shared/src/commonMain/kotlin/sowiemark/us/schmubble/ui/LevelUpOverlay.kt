package sowiemark.us.schmubble.ui

import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.MutableTransitionState
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.scaleIn
import androidx.compose.animation.scaleOut
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.backhandler.BackHandler
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.ExperimentalComposeUiApi
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import kotlinx.coroutines.delay
import sowiemark.us.schmubble.AppGraph
import sowiemark.us.schmubble.account.LevelUp
import sowiemark.us.schmubble.api.UnlockKinds
import sowiemark.us.schmubble.api.skinUrl
import sowiemark.us.schmubble.ui.i18n.LocalTexts
import sowiemark.us.schmubble.ui.kit.Burst
import sowiemark.us.schmubble.ui.kit.Button
import sowiemark.us.schmubble.ui.kit.LevelRing
import sowiemark.us.schmubble.ui.kit.Motion
import sowiemark.us.schmubble.ui.kit.Overlay
import sowiemark.us.schmubble.ui.kit.Schmubble
import sowiemark.us.schmubble.ui.kit.Text
import sowiemark.us.schmubble.ui.kit.TileBack

/**
 * Celebrates a new level: the ring fills up, the number jumps to the new
 * level with confetti, and the skins and avatars it unlocked show below.
 */
@OptIn(ExperimentalComposeUiApi::class)
@Composable
fun LevelUpOverlay(graph: AppGraph, levelUp: LevelUp?, onDismiss: () -> Unit) {
    // Keeps the last level up while the card fades out.
    var shown by remember { mutableStateOf<LevelUp?>(null) }
    val visible = remember { MutableTransitionState(false) }
    LaunchedEffect(levelUp) {
        if (levelUp != null) {
            // Lets the toast of the result that earned the XP come first.
            delay(600)
            shown = levelUp
        }
        visible.targetState = levelUp != null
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
                        .padding(horizontal = 24.dp, vertical = 28.dp),
                    horizontalAlignment = Alignment.CenterHorizontally,
                    verticalArrangement = Arrangement.spacedBy(14.dp),
                ) {
                    LevelBurst(current)
                    Text(t.levelUpTitle, style = Schmubble.type.pageTitle.copy(fontSize = 28.sp, lineHeight = 32.sp), textAlign = TextAlign.Center)
                    Text(t.levelOf(current.to), style = Schmubble.type.body, color = c.primaryInk, textAlign = TextAlign.Center)
                    if (current.unlocks.isNotEmpty()) {
                        Text(t.levelUpUnlocked.uppercase(), style = Schmubble.type.small, color = c.fgMuted)
                        Row(horizontalArrangement = Arrangement.spacedBy(12.dp, Alignment.CenterHorizontally), modifier = Modifier.fillMaxWidth()) {
                            for (item in current.unlocks.take(4)) {
                                Column(horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(4.dp)) {
                                    if (item.kind == UnlockKinds.SKIN) TileBack(44.dp, skinUrl = graph.account.api().skinUrl(item.name))
                                    else Avatar(graph, item.name, item.name, size = 44.dp)
                                    Text(item.name.replaceFirstChar { it.uppercase() }, style = Schmubble.type.caption, color = c.fgMuted, maxLines = 1)
                                }
                            }
                        }
                    }
                    Spacer(Modifier.height(2.dp))
                    Button(t.levelUpContinue, onDismiss, modifier = Modifier.fillMaxWidth())
                }
            }
        }
    }
}

/** The ring fills up at the old level, then the new level pops in with confetti. */
@Composable
private fun LevelBurst(levelUp: LevelUp) {
    val fill = remember(levelUp) { Animatable(0f) }
    val pop = remember(levelUp) { Animatable(1f) }
    var level by remember(levelUp) { mutableIntStateOf(levelUp.from) }
    var burst by remember(levelUp) { mutableStateOf<Any?>(null) }
    LaunchedEffect(levelUp) {
        delay(250)
        fill.animateTo(1f, Motion.tween(700))
        level = levelUp.to
        burst = levelUp
        fill.snapTo(0f)
        pop.snapTo(1.35f)
        pop.animateTo(1f, Motion.bouncy())
    }
    Box(Modifier.size(150.dp), contentAlignment = Alignment.Center) {
        Burst(burst, Modifier.size(260.dp))
        LevelRing(
            level,
            fill.value,
            size = 112.dp,
            animate = false,
            modifier = Modifier.graphicsLayer { scaleX = pop.value; scaleY = pop.value },
        )
    }
}
