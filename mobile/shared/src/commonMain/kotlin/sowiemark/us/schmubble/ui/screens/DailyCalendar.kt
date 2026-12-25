package sowiemark.us.schmubble.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.onClick
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import sowiemark.us.schmubble.api.DailyCalendarDto
import sowiemark.us.schmubble.api.DailyCardDto
import sowiemark.us.schmubble.ui.i18n.LocalTexts
import sowiemark.us.schmubble.ui.i18n.Texts
import sowiemark.us.schmubble.ui.longDate
import sowiemark.us.schmubble.ui.kit.Icon
import sowiemark.us.schmubble.ui.kit.IconButton
import sowiemark.us.schmubble.ui.kit.Icons
import sowiemark.us.schmubble.ui.kit.Schmubble
import sowiemark.us.schmubble.ui.kit.SectionTitle
import sowiemark.us.schmubble.ui.kit.Text

/** The month (YYYY-MM) some months after or before another. */
internal fun shiftMonth(month: String, by: Int): String {
    val (year, m) = month.split("-").map { it.toInt() }
    val months = year * 12 + (m - 1) + by
    return "${(months / 12).toString().padStart(4, '0')}-${(months % 12 + 1).toString().padStart(2, '0')}"
}

/**
 * The days of a month (YYYY-MM) as YYYY-MM-DD in weeks that start on Monday,
 * null for the cells before the first and after the last day.
 */
internal fun monthWeeks(month: String): List<List<String?>> {
    val (year, m) = month.split("-").map { it.toInt() }
    val length = when (m) {
        2 -> if (year % 4 == 0 && (year % 100 != 0 || year % 400 == 0)) 29 else 28
        4, 6, 9, 11 -> 30
        else -> 31
    }
    val days = (1..length).map { "$month-${it.toString().padStart(2, '0')}" }
    val cells = List(weekdayIndex(days.first())) { null } + days
    return cells.chunked(7).map { week -> week + List(7 - week.size) { null } }
}

/** "December 2026". */
internal fun monthTitle(t: Texts, month: String): String {
    val (year, m) = month.split("-")
    return "${t.months[m.toInt() - 1]} $year"
}

/** What a screen reader says for a day: "2 December 2026: 38 / 64 pts". */
internal fun calendarDayLabel(t: Texts, card: DailyCardDto): String {
    val status = when {
        card.best == null -> t.dailyNotPlayed
        // The best possible score of today is a secret until tomorrow.
        card.solutionScore == 0 -> t.dailyYourScore(card.best.score)
        card.foundBest -> "${t.dailyYesterdayScore(card.best.score, card.solutionScore)} · ${t.dailyFound}"
        else -> t.dailyYesterdayScore(card.best.score, card.solutionScore)
    }
    return "${longDate(t, card.date)}: $status"
}

/** A day of the grid. Without a challenge it is only a faint number. */
@Composable
private fun CalendarDay(date: String, card: DailyCardDto?, today: Boolean, onOpen: (DailyCardDto) -> Unit) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    val number = date.takeLast(2).trimStart('0')
    if (card == null) {
        Box(Modifier.size(40.dp).alpha(0.5f), contentAlignment = Alignment.Center) { Text(number, style = Schmubble.type.small, color = c.fgSubtle) }
        return
    }
    val label = calendarDayLabel(t, card)
    val fill = when {
        card.foundBest -> Modifier.background(c.gold.copy(alpha = 0.2f))
        card.best != null -> Modifier.background(c.primarySoft)
        else -> Modifier
    }
    Box(Modifier.size(40.dp), contentAlignment = Alignment.Center) {
        Box(
            Modifier
                .size(36.dp)
                .clip(CircleShape)
                .then(fill)
                .then(if (today) Modifier.border(2.dp, c.primaryInk, CircleShape) else Modifier)
                .clickable { onOpen(card) }
                .clearAndSetSemantics {
                    contentDescription = label
                    onClick { onOpen(card); true }
                },
            contentAlignment = Alignment.Center,
        ) {
            Text(
                number,
                style = if (card.best != null) Schmubble.type.label else Schmubble.type.small,
                color = if (card.best != null && !card.foundBest) c.onPrimarySoft else c.fg,
            )
        }
        if (card.foundBest) Icon(Icons.StarFilled, Modifier.align(Alignment.TopEnd), size = 14.dp, color = c.gold)
    }
}

/** The challenges of a language by month: which ones I played and where I found the best move. */
@Composable
internal fun DailyCalendar(
    /** The month shown, null while it loads. */
    calendar: DailyCalendarDto?,
    month: String,
    /** The month of the first challenge, null when not known yet. */
    firstMonth: String?,
    today: String,
    language: String?,
    error: String?,
    onMonth: (String) -> Unit,
    onOpen: (DailyCardDto) -> Unit,
) {
    val t = LocalTexts.current
    val c = Schmubble.colors
    val cards = calendar?.days.orEmpty().filter { it.language == language }.associateBy { it.date }
    SectionTitle(t.calendarTitle, trailing = {
        Row(verticalAlignment = Alignment.CenterVertically) {
            IconButton(
                Icons.ChevronLeft,
                { onMonth(shiftMonth(month, -1)) },
                Modifier.semantics { contentDescription = t.calendarPrevious },
                enabled = firstMonth != null && month > firstMonth,
            )
            Text(monthTitle(t, month), Modifier.widthIn(min = 120.dp), style = Schmubble.type.label, textAlign = TextAlign.Center, maxLines = 1)
            IconButton(
                Icons.ChevronRight,
                { onMonth(shiftMonth(month, 1)) },
                Modifier.semantics { contentDescription = t.calendarNext },
                enabled = month < today.take(7),
            )
        }
    })
    if (error != null) Text(error, style = Schmubble.type.small, color = c.danger)
    Column(Modifier.fillMaxWidth(), verticalArrangement = Arrangement.spacedBy(2.dp)) {
        Row(Modifier.fillMaxWidth().clearAndSetSemantics {}) {
            for (day in t.weekdaysShort) Text(day, Modifier.weight(1f), style = Schmubble.type.caption, color = c.fgSubtle, textAlign = TextAlign.Center)
        }
        for (week in monthWeeks(month)) {
            Row(Modifier.fillMaxWidth()) {
                for (date in week) {
                    Box(Modifier.weight(1f), contentAlignment = Alignment.Center) {
                        if (date != null) CalendarDay(date, cards[date], date == today, onOpen)
                    }
                }
            }
        }
    }
    Row(Modifier.padding(top = 4.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
        Icon(Icons.StarFilled, size = 14.dp, color = c.gold)
        Text(t.calendarFound, style = Schmubble.type.caption, color = c.fgMuted)
        Spacer(Modifier.size(8.dp))
        Box(Modifier.size(14.dp).clip(CircleShape).background(c.primarySoft))
        Text(t.dayPlayed, style = Schmubble.type.caption, color = c.fgMuted)
    }
}
