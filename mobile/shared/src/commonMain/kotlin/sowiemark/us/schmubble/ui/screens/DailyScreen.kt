package sowiemark.us.schmubble.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.RowScope
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.PathEffect
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import sowiemark.us.schmubble.AppGraph
import sowiemark.us.schmubble.api.DailyCardDto
import sowiemark.us.schmubble.api.DailyChallengeDto
import sowiemark.us.schmubble.api.DailyEventDto
import sowiemark.us.schmubble.api.DailyRankingDto
import sowiemark.us.schmubble.api.EventDayDto
import sowiemark.us.schmubble.api.EventStates
import sowiemark.us.schmubble.api.StreakDayDto
import sowiemark.us.schmubble.api.StreakDayStates
import sowiemark.us.schmubble.api.StreakDto
import sowiemark.us.schmubble.api.skinUrl
import sowiemark.us.schmubble.game.BoardLayout
import sowiemark.us.schmubble.game.Cell
import sowiemark.us.schmubble.online.OnlineGames
import sowiemark.us.schmubble.ui.Avatar
import sowiemark.us.schmubble.ui.DailyChallengeViewModel
import sowiemark.us.schmubble.ui.DailyViewModel
import sowiemark.us.schmubble.ui.LanguageFlag
import sowiemark.us.schmubble.ui.board.BoardState
import sowiemark.us.schmubble.ui.board.GamePlay
import sowiemark.us.schmubble.ui.board.JokerSheet
import sowiemark.us.schmubble.ui.i18n.LocalTexts
import sowiemark.us.schmubble.ui.i18n.Texts
import sowiemark.us.schmubble.ui.longDate
import sowiemark.us.schmubble.ui.kit.BestMovePill
import sowiemark.us.schmubble.ui.kit.Button
import sowiemark.us.schmubble.ui.kit.ButtonSize
import sowiemark.us.schmubble.ui.kit.ButtonVariant
import sowiemark.us.schmubble.ui.kit.Divider
import sowiemark.us.schmubble.ui.kit.EmptyState
import sowiemark.us.schmubble.ui.kit.Icon
import sowiemark.us.schmubble.ui.kit.IconButton
import sowiemark.us.schmubble.ui.kit.Icons
import sowiemark.us.schmubble.ui.kit.ListRow
import sowiemark.us.schmubble.ui.kit.LocalToaster
import sowiemark.us.schmubble.ui.kit.ProgressBar
import sowiemark.us.schmubble.ui.kit.Schmubble
import sowiemark.us.schmubble.ui.kit.SectionTitle
import sowiemark.us.schmubble.ui.kit.Segmented
import sowiemark.us.schmubble.ui.kit.Sheet
import sowiemark.us.schmubble.ui.kit.Skeleton
import sowiemark.us.schmubble.ui.kit.Text
import sowiemark.us.schmubble.ui.kit.TileBack
import sowiemark.us.schmubble.ui.kit.Tone
import sowiemark.us.schmubble.ui.shell.Page
import sowiemark.us.schmubble.ui.shell.TopBar

/** "Advent #3" on event days, "3 December 2026" otherwise. */
internal fun challengeTitle(t: Texts, date: String, event: EventDayDto?): String =
    if (event != null) t.dailyEventTitle(event.name.of(t.code), event.day) else longDate(t, date)

/** The bar of a challenge: its day first, so it is readable next to the best move, and the event below. */
@Composable
private fun ChallengeBar(challenge: DailyChallengeDto, onBack: () -> Unit, actions: @Composable RowScope.() -> Unit = {}) {
    val t = LocalTexts.current
    TopBar(
        longDate(t, challenge.date, year = false),
        onBack,
        actions = actions,
        subtitle = challenge.event?.let { t.dailyEventTitle(it.name.of(t.code), it.day) } ?: t.dailyTitle,
    )
}

/** Monday is 0. [date] is YYYY-MM-DD. */
internal fun weekdayIndex(date: String): Int {
    val parts = date.split("-")
    if (parts.size != 3) return 0
    var y = parts[0].toIntOrNull() ?: return 0
    val m = parts[1].toIntOrNull() ?: return 0
    val d = parts[2].toIntOrNull() ?: return 0
    // Sakamoto: 0 is Sunday.
    val offsets = intArrayOf(0, 3, 2, 5, 0, 3, 5, 1, 4, 6, 2, 4)
    if (m < 3) y -= 1
    val sunday = (y + y / 4 - y / 100 + y / 400 + offsets[(m - 1).coerceIn(0, 11)] + d) % 7
    return (sunday + 6) % 7
}

private fun dayLabel(t: Texts, state: String): String = when (state) {
    StreakDayStates.PLAYED -> t.dayPlayed
    StreakDayStates.FROZEN -> t.dayFrozen
    StreakDayStates.MISSED -> t.dayMissed
    StreakDayStates.OPEN -> t.dayOpen
    else -> t.dayNone
}

/** A day in the streak strip: flame, snowflake, cross, dashed circle or a dot. */
@Composable
private fun DayIcon(state: String, eventPaths: List<String> = emptyList()) {
    val c = Schmubble.colors
    val base = Modifier.size(36.dp).clip(CircleShape)
    when (state) {
        StreakDayStates.PLAYED -> Box(base.background(c.gold.copy(alpha = 0.15f)), contentAlignment = Alignment.Center) { Icon(Icons.rememberEvent(eventPaths) ?: Icons.Flame, size = 20.dp, color = c.gold) }
        StreakDayStates.FROZEN -> Box(base.background(c.primarySoft), contentAlignment = Alignment.Center) { Icon(Icons.Snowflake, size = 20.dp, color = c.primaryInk) }
        StreakDayStates.MISSED -> Box(base.background(c.dangerSoft), contentAlignment = Alignment.Center) { Icon(Icons.X, size = 20.dp, color = c.danger) }
        StreakDayStates.OPEN -> Box(
            base.drawBehind {
                val stroke = 2.dp.toPx()
                drawCircle(c.lineStrong, radius = size.minDimension / 2 - stroke / 2, style = Stroke(stroke, pathEffect = PathEffect.dashPathEffect(floatArrayOf(5.dp.toPx(), 4.dp.toPx()))))
            },
        )
        else -> Box(base, contentAlignment = Alignment.Center) { Box(Modifier.size(6.dp).clip(CircleShape).background(c.lineStrong)) }
    }
}

/** The last 7 days, today last. */
@Composable
private fun StreakStrip(days: List<StreakDayDto>) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    Row(Modifier.fillMaxWidth()) {
        days.forEachIndexed { i, day ->
            val today = i == days.lastIndex
            Column(
                Modifier.weight(1f).semantics(mergeDescendants = true) { contentDescription = dayLabel(t, day.state) },
                horizontalAlignment = Alignment.CenterHorizontally,
                verticalArrangement = Arrangement.spacedBy(4.dp),
            ) {
                Text(t.weekdaysShort[weekdayIndex(day.date)], style = Schmubble.type.caption, color = if (today) c.fg else c.fgSubtle)
                DayIcon(day.state, day.iconPaths)
            }
        }
    }
}

@Composable
private fun StreakPanel(streak: StreakDto) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    Column(
        Modifier.fillMaxWidth().border(1.dp, c.line, RoundedCornerShape(12.dp)).padding(14.dp),
        verticalArrangement = Arrangement.spacedBy(14.dp),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(16.dp)) {
            Icon(Icons.Flame, size = 40.dp, color = if (streak.current > 0) c.gold else c.fgSubtle)
            Column(Modifier.weight(1f)) {
                Text(t.streakDays(streak.current), style = Schmubble.type.pageTitle)
                Text(t.streakLongest(streak.longest), style = Schmubble.type.small, color = c.fgMuted)
            }
        }
        if (streak.days.isNotEmpty()) StreakStrip(streak.days)
    }
}

/** The rules in a few lines and what the icons of the strip mean. */
@Composable
private fun DailyInfoSheet(open: Boolean, onDismiss: () -> Unit) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    Sheet(open = open, onDismiss = onDismiss, title = t.dailyInfoTitle) {
        for (line in listOf(t.dailyInfoBoard, t.dailyInfoStreak, t.dailyInfoScore, t.dailyInfoFreeze)) {
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                Text("•", color = c.fgMuted)
                Text(line)
            }
        }
        Spacer(Modifier.height(8.dp))
        for (pair in listOf(StreakDayStates.PLAYED, StreakDayStates.FROZEN, StreakDayStates.MISSED, StreakDayStates.OPEN).chunked(2)) {
            Row(Modifier.fillMaxWidth()) {
                for (state in pair) {
                    Row(Modifier.weight(1f), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        DayIcon(state)
                        Text(dayLabel(t, state), style = Schmubble.type.small, color = c.fgMuted)
                    }
                }
            }
        }
    }
}

/** Progress in an event and the skin it rewards, flat below the streak. */
@Composable
private fun EventBanner(graph: AppGraph, event: DailyEventDto) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    val status = when (event.status) {
        EventStates.UPCOMING -> t.eventUpcoming(longDate(t, event.from, year = false))
        EventStates.COMPLETED -> t.eventCompleted
        EventStates.FAILED -> t.eventFailed
        else -> t.eventProgress(event.played, event.total) + if (event.missed > 0) " · ${t.eventMissed(event.missed)}" else ""
    }
    Row(Modifier.fillMaxWidth().padding(top = 4.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
        Icon(Icons.rememberEvent(event.iconPaths) ?: Icons.Gift, size = 24.dp, color = c.primaryInk)
        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(6.dp)) {
            // Below each other: next to the status there is no room for the name on a phone.
            Column {
                Text(event.name.of(t.code), style = Schmubble.type.heading, maxLines = 1)
                Text(status, style = Schmubble.type.small, color = c.fgMuted)
            }
            if (event.status != EventStates.UPCOMING) {
                ProgressBar(if (event.total > 0) event.played.toFloat() / event.total else 0f, color = c.gold)
            }
        }
        if (event.skin.isNotEmpty() && event.status != EventStates.FAILED) {
            Column(horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(2.dp)) {
                TileBack(36.dp, skinUrl = graph.account.api().skinUrl(event.skin))
                Text(if (event.awarded) t.eventRewardEarned else t.eventReward, style = Schmubble.type.caption, color = c.fgSubtle, maxLines = 1)
            }
        }
    }
}

/** Today's challenge of a language: title, score and a short button. */
@Composable
private fun TodayRow(card: DailyCardDto?, onOpen: () -> Unit) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    if (card == null || !card.available) {
        Text(t.dailyNotAvailable, color = c.fgSubtle, modifier = Modifier.padding(vertical = 8.dp))
        return
    }
    Row(Modifier.fillMaxWidth().padding(vertical = 4.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
        Column(Modifier.weight(1f)) {
            Text(challengeTitle(t, card.date, card.event), style = Schmubble.type.heading, maxLines = 1)
            Text(card.best?.let { t.dailyYourScore(it.score) } ?: t.dailyNotPlayed, style = Schmubble.type.small, color = c.fgMuted, maxLines = 1)
        }
        if (card.best != null) Button(t.dailyPlayAgain, onOpen, variant = ButtonVariant.Secondary, size = ButtonSize.Sm)
        else Button(t.dailyPlay, onOpen, size = ButtonSize.Sm)
    }
}

/** Yesterday's challenge of a language: my score against the best, opens the result. */
@Composable
private fun YesterdayRow(card: DailyCardDto, onOpen: () -> Unit) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    val best = card.solutionScore
    ListRow(
        challengeTitle(t, card.date, card.event),
        subtitle = (card.best?.let { t.dailyYesterdayScore(it.score, best) } ?: "${t.dailyNotPlayed} · ${t.dailyBest(best)}") +
            if (card.xpEarned > 0) " · ${t.xpGained(card.xpEarned)}" else "",
        onClick = onOpen,
        trailing = {
            if (card.foundBest) Icon(Icons.Check, color = c.primaryInk)
            Icon(Icons.ChevronRight, color = c.fgSubtle)
        },
    )
}

/** The daily challenges of today and yesterday with the streak. Online only. */
@Composable
fun DailyScreen(graph: AppGraph, viewModel: DailyViewModel, onChallenge: (String, String) -> Unit, onBack: () -> Unit) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    val state by viewModel.state.collectAsStateWithLifecycle()
    LaunchedEffect(Unit) { viewModel.refresh() }
    val thisMonth = state.overview?.today?.take(7)
    val month = state.month ?: thisMonth
    LaunchedEffect(month, state.overview?.today) { month?.let(viewModel::loadMonth) }
    var info by remember { mutableStateOf(false) }
    Page(t.dailyTitle, onBack = onBack, tabbed = false, header = { IconButton(Icons.Info, { info = true }) }) {
        state.error?.let { Text(it(t), color = c.danger, style = Schmubble.type.small) }
        val overview = state.overview
        if (overview == null) {
            if (state.loading) repeat(3) { Skeleton(Modifier.fillMaxWidth().height(56.dp)) }
            return@Page
        }
        StreakPanel(overview.streak)
        for (event in overview.events) EventBanner(graph, event)
        // One language at a time: the one picked, else the one played today, else the UI language.
        val codes = overview.challenges.map { it.language }
        val language = listOfNotNull(state.picked, overview.challenges.firstOrNull { it.best != null }?.language, t.code, codes.firstOrNull())
            .firstOrNull { it in codes }
        if (codes.size > 1 && language != null) {
            Spacer(Modifier.height(4.dp))
            Segmented(
                codes.map { it to "" },
                language,
                viewModel::select,
                leading = { code, chosen -> LanguageFlag(graph, code, Modifier.alpha(if (chosen) 1f else 0.45f)) },
            )
        }
        val today = overview.challenges.firstOrNull { it.language == language }
        SectionTitle(t.dailyToday)
        TodayRow(today) { today?.let { onChallenge(it.language, it.date) } }
        overview.yesterday.firstOrNull { it.language == language && it.available }?.let { card ->
            Divider()
            SectionTitle(t.dailyYesterday)
            YesterdayRow(card) { onChallenge(card.language, card.date) }
        }
        // Nothing loaded yet, or a server that does not know the calendar: the rest of the page works without it.
        if (month != null && state.calendars.isNotEmpty()) {
            Divider()
            DailyCalendar(
                state.calendars[month],
                month,
                state.calendars.values.first().first.take(7),
                overview.today,
                language,
                state.calendarError?.invoke(t),
                onMonth = { viewModel.showMonth(it.takeIf { m -> m != thisMonth }) },
                onOpen = { onChallenge(it.language, it.date) },
            )
        }
    }
    DailyInfoSheet(info) { info = false }
}

/** The daily challenge on the play tab: the streak and a way in. */
@Composable
fun DailyTeaser(streak: StreakDto, today: List<DailyCardDto>, onOpen: () -> Unit, modifier: Modifier = Modifier) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    val first = today.firstOrNull { it.available } ?: return
    val played = today.any { it.best != null }
    Row(
        modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(12.dp))
            .border(1.dp, c.line, RoundedCornerShape(12.dp))
            .clickable(onClick = onOpen)
            .padding(horizontal = 14.dp, vertical = 12.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(4.dp)) {
            Icon(Icons.Flame, size = 22.dp, color = if (streak.current > 0) c.gold else c.fgSubtle)
            Text(streak.current.toString(), style = Schmubble.type.heading)
        }
        Column(Modifier.weight(1f)) {
            Text(t.dailyTitle, style = Schmubble.type.heading, maxLines = 1)
            Text(
                // Always about today, so the date would only push the status out of the line.
                listOfNotNull(first.event?.let { challengeTitle(t, first.date, it) }, if (played) t.streakPlayedToday else t.streakNotToday).joinToString(" · "),
                style = Schmubble.type.small,
                color = c.fgMuted,
                maxLines = 2,
            )
        }
        Icon(Icons.ChevronRight, color = c.fgSubtle)
    }
}

/** Plays the challenge of today, or shows the result of a day that is over. */
@Composable
fun DailyChallengeScreen(graph: AppGraph, viewModel: DailyChallengeViewModel, onBack: () -> Unit) {
    val t = LocalTexts.current
    val state by viewModel.state.collectAsStateWithLifecycle()
    val challenge = state.challenge
    if (challenge == null) {
        Column(Modifier.fillMaxSize()) {
            TopBar(null, onBack)
            state.error?.let { EmptyState(it(t)) }
        }
        return
    }
    if (challenge.revealed) DailyReveal(graph, challenge, state.shownUser, state.ranking, state.error?.invoke(t), viewModel::showMove, onBack)
    else DailyPlay(challenge, viewModel, onBack)
}

@Composable
private fun DailyPlay(challenge: DailyChallengeDto, viewModel: DailyChallengeViewModel, onBack: () -> Unit) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    val state by viewModel.state.collectAsStateWithLifecycle()
    val builder = state.builder
    val board = remember { BoardState() }
    val tiles = remember(challenge) { OnlineGames.tiles(challenge.board.tiles) }
    val (status, tone) = previewText(t, state.preview)
    var showResult by remember { mutableStateOf(false) }
    val toaster = LocalToaster.current
    LaunchedEffect(state.result) {
        val result = state.result
        showResult = result != null
        if (result != null) {
            // A new best celebrates in the top bar; else a short toast down by the rack,
            // like after a level. How good the move is stays a secret until tomorrow.
            if (!result.newBest) {
                toaster.show(
                    t.dailyPlayed(result.score, result.newBest, result.best.score),
                    Tone.Primary,
                    icon = Icons.Sparkles,
                    iconColor = c.fgMuted,
                    group = "daily-result",
                    bottom = true,
                )
            }
            board.viewport.showAll()
        }
    }
    LaunchedEffect(builder.draft.isEmpty) { if (!builder.draft.isEmpty) showResult = false }
    val shown = state.result?.takeIf { showResult && builder.draft.isEmpty }

    GamePlay(
        layout = remember(challenge) { BoardLayout(challenge.board.layout.joinToString("\n")) },
        tiles = tiles,
        builder = builder,
        onChange = viewModel::update,
        board = board,
        preview = state.preview,
        checking = state.checking,
        topBar = {
            ChallengeBar(
                challenge,
                onBack,
                actions = {
                    // The best move with its word; a tap lays it out on the board again, like in the levels.
                    // A new best makes it pop and count up.
                    challenge.best?.let { best ->
                        val word = state.bestWords.firstOrNull()
                        BestMovePill(
                            score = best.score,
                            label = { score -> if (word != null) "${word.uppercase()} · $score" else t.dailyYourScore(score) },
                            onClick = viewModel::showBest,
                            celebrate = state.result?.takeIf { it.newBest },
                            modifier = Modifier.padding(end = 8.dp),
                            maxWidth = 160.dp,
                        )
                    }
                },
            )
        },
        panelTop = {},
        overlay = { PuzzleOverlays(state.plays, state.result?.score, state.playedTiles) },
        status = {
            if (shown != null) Text(t.dailyTomorrow, style = Schmubble.type.small, color = c.fgMuted, maxLines = 1)
            else StatusLine(if (builder.draft.isEmpty && state.preview == null) t.dailyHint else status, tone)
            state.error?.let { Text(it(t), style = Schmubble.type.small, color = c.danger, maxLines = 1) }
        },
        actions = {
            RecallOrShuffle(builder, true, viewModel::update)
            Spacer(Modifier.width(4.dp))
            PlayButton(state.preview, true, false, viewModel::play)
        },
    )
    JokerSheet(builder.pendingJoker != null, state.alphabet, { l -> viewModel.update { it.chooseJoker(l) } }, { viewModel.update { it.cancelJoker() } })
}

/** A row of the result: who played it, the word and its points. The chosen one is on the board. */
@Composable
private fun ResultRow(
    rank: Int?,
    name: String,
    word: String?,
    /** Null when the player did not play. */
    score: Int?,
    selected: Boolean,
    /** Null when there is no move to show. */
    onClick: (() -> Unit)?,
    found: Boolean = false,
    avatar: @Composable () -> Unit,
) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    val ink = if (selected) c.onPrimarySoft else c.fg
    val muted = if (selected) c.onPrimarySoft else c.fgMuted
    Row(
        Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(8.dp))
            .background(if (selected) c.primarySoft else Color.Transparent)
            .then(if (onClick != null) Modifier.selectable(selected, onClick = onClick) else Modifier)
            .heightIn(min = 48.dp)
            .padding(horizontal = 8.dp, vertical = 4.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        Text(rank?.let { "$it." }.orEmpty(), Modifier.width(24.dp), style = Schmubble.type.label, color = muted, textAlign = TextAlign.End, maxLines = 1)
        avatar()
        Column(Modifier.weight(1f)) {
            Text(name, style = Schmubble.type.small, color = muted, maxLines = 1)
            if (score == null) Text(t.dailyNotPlayed, color = c.fgSubtle, maxLines = 1)
            else Text(word?.uppercase() ?: "–", style = Schmubble.type.bodyStrong, color = ink, maxLines = 1)
        }
        if (found) Icon(Icons.Check, Modifier.semantics { contentDescription = t.dailySolution }, size = 18.dp, color = c.primaryInk)
        if (score != null) Text(score.toString(), style = Schmubble.type.score, color = ink, maxLines = 1)
    }
}

/**
 * The result of a day that is over, in one list: the best possible move, mine
 * and those of my friends, best first. A tap on a row shows its move on the board.
 */
@Composable
private fun DailyResults(
    graph: AppGraph,
    challenge: DailyChallengeDto,
    ranking: List<DailyRankingDto>?,
    error: String?,
    shownUser: Long?,
    onShow: (Long?) -> Unit,
) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    val solution = challenge.solution
    val result = challenge.result
    val best = challenge.best
    val me = graph.account.user
    val mine = ranking?.firstOrNull { it.me }
    val friends = ranking?.filter { !it.me }
    fun found(score: Int) = solution != null && score >= solution.score
    val foundBest = best != null && found(best.score)
    val standing = when {
        // How rare that was says more than a rank shared with everyone who found it.
        foundBest -> listOfNotNull(t.dailyFound, result?.foundBest?.let(t::dailyFoundBy)).joinToString(" ")
        result == null -> t.dailyPlayers(challenge.players)
        // "Better than 0 %" helps nobody.
        else -> listOfNotNull(
            t.dailyRank(result.rank, challenge.players),
            result.betterThan.takeIf { it > 0 }?.let(t::dailyBetterThan),
        ).joinToString(" · ")
    }
    Column(Modifier.fillMaxWidth()) {
        Text(
            standing,
            Modifier.padding(start = 8.dp, end = 8.dp, bottom = 6.dp),
            style = Schmubble.type.small,
            color = if (foundBest) c.primaryInk else c.fgMuted,
            maxLines = 2,
        )
        // Five rows and a half, so it shows that there is more; the board keeps the rest of the screen.
        Column(Modifier.fillMaxWidth().heightIn(max = 264.dp).verticalScroll(rememberScrollState())) {
            if (solution != null) {
                ResultRow(null, t.dailySolution, solution.words.firstOrNull(), solution.score, shownUser == null, { onShow(null) }) {
                    Box(Modifier.size(32.dp).clip(CircleShape).background(c.gold.copy(alpha = 0.15f)), contentAlignment = Alignment.Center) {
                        Icon(Icons.Star, size = 18.dp, color = c.gold)
                    }
                }
            }
            if (me != null) {
                ResultRow(
                    mine?.rank,
                    t.you,
                    mine?.words?.firstOrNull(),
                    best?.score,
                    selected = shownUser == me.id,
                    onClick = if (best != null) ({ onShow(me.id) }) else null,
                    found = foundBest,
                ) { Avatar(graph, me.avatar, me.displayName, size = 32.dp) }
            }
            for (row in friends.orEmpty()) {
                ResultRow(
                    row.rank,
                    row.user.displayName,
                    row.words.firstOrNull(),
                    row.score,
                    selected = shownUser == row.user.id,
                    onClick = if (row.placements.isNotEmpty()) ({ onShow(row.user.id) }) else null,
                    found = found(row.score),
                ) { Avatar(graph, row.user.avatar, row.user.displayName, size = 32.dp) }
            }
            when {
                friends == null && error != null -> Text(error, Modifier.padding(8.dp), style = Schmubble.type.small, color = c.danger)
                friends == null -> Skeleton(Modifier.fillMaxWidth().height(48.dp))
                friends.isEmpty() -> Text(t.dailyFriendsEmpty, Modifier.padding(8.dp), style = Schmubble.type.small, color = c.fgMuted)
            }
        }
    }
}

@Composable
private fun DailyReveal(
    graph: AppGraph,
    challenge: DailyChallengeDto,
    shownUser: Long?,
    ranking: List<DailyRankingDto>?,
    error: String?,
    onShow: (Long?) -> Unit,
    onBack: () -> Unit,
) {
    val t = LocalTexts.current
    val move = when (shownUser) {
        null -> challenge.solution?.placements
        graph.account.user?.id -> challenge.best?.placements
        else -> ranking?.firstOrNull { it.user.id == shownUser }?.placements
    }.orEmpty()
    val base = remember(challenge) { OnlineGames.tiles(challenge.board.tiles) }
    val tiles = remember(base, move) { base + OnlineGames.tiles(move) }
    val highlighted = remember(move) { move.map { Cell(it.row, it.column) }.toSet() }
    val builder = remember(challenge) { sowiemark.us.schmubble.game.MoveBuilder(emptyList()) }

    // Other tiles on the board also zoom it out, so the chosen word is always in view.
    GamePlay(
        layout = remember(challenge) { BoardLayout(challenge.board.layout.joinToString("\n")) },
        tiles = tiles,
        builder = builder,
        onChange = {},
        interactive = false,
        showRack = false,
        highlighted = highlighted,
        topBar = { ChallengeBar(challenge, onBack) },
        panelTop = { DailyResults(graph, challenge, ranking, error, shownUser, onShow) },
        status = null,
        actions = {},
    )
}
