import { ChevronLeft, ChevronRight, Star } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'

import { useDailyCalendar } from '@/api/hooks'
import type { DailyCard } from '@/api/types'
import { IconButton, SectionTitle } from '@/components/ui'
import { currentLocale, errorMessage } from '@/i18n'
import { cn } from '@/lib/cn'
import { foundBest, monthGrid, shiftMonth, weekday } from '@/lib/daily'

/** A date in the UI language. Days are UTC days, whatever the time zone here. */
function format(iso: string, options: Intl.DateTimeFormatOptions): string {
  return new Intl.DateTimeFormat(currentLocale(), { ...options, timeZone: 'UTC' }).format(
    new Date(iso),
  )
}

const CIRCLE = 'relative flex size-9 items-center justify-center rounded-full tabular'
const PLAYED = 'bg-primary-soft font-semibold text-on-primary-soft'
const FOUND = 'bg-medal-gold/20 font-semibold text-fg'

function FoundStar() {
  return (
    <Star
      className="absolute -top-0.5 -right-0.5 size-3.5 fill-medal-gold text-medal-gold"
      aria-hidden
    />
  )
}

/** A day with a challenge. It opens the challenge of today or the result of a day that is over. */
function Day({ card, today }: { card: DailyCard; today: boolean }) {
  const { t } = useTranslation()
  const found = foundBest(card)
  let status = t('daily.notPlayed')
  if (card.best) {
    // The best possible score of today is a secret until tomorrow.
    status = card.solutionScore
      ? t('daily.yesterdayScore', { mine: card.best.score, best: card.solutionScore })
      : t('daily.yourScore', { count: card.best.score })
    if (found) status += ` · ${t('daily.result.found')}`
  }
  const label = `${format(card.date, { dateStyle: 'long' })}: ${status}`
  return (
    <Link
      to={`/daily/${card.language}/${card.date}`}
      aria-label={label}
      aria-current={today ? 'date' : undefined}
      title={label}
      className={cn(
        CIRCLE,
        'transition-shadow hover:ring-2 hover:ring-line-strong',
        card.best && (found ? FOUND : PLAYED),
        today && 'ring-2 ring-primary-ink hover:ring-primary-ink',
      )}
    >
      {Number(card.date.slice(8))}
      {found && <FoundStar />}
    </Link>
  )
}

/** The challenges of a language by month: which ones I played and where I found the best move. */
export function DailyCalendar({
  language,
  today,
  month,
  onMonth,
}: {
  language: string
  /** Today as YYYY-MM-DD, UTC. */
  today: string
  /** The month to show as YYYY-MM. */
  month: string
  onMonth: (month: string) => void
}) {
  const { t } = useTranslation()
  const calendar = useDailyCalendar(month)
  const cards = new Map<string, DailyCard>()
  for (const c of calendar.data?.days ?? []) if (c.language === language) cards.set(c.date, c)
  const first = calendar.data?.first.slice(0, 7)
  const grid = monthGrid(month)
  const days = grid.filter((d) => d !== null)
  const blanks = grid.length - days.length
  // The first full week names the columns.
  const monday = (7 - blanks) % 7

  return (
    <section>
      <div className="flex items-center justify-between gap-3">
        <SectionTitle>{t('daily.calendar.title')}</SectionTitle>
        <div className="-mt-3 flex items-center">
          <IconButton
            label={t('daily.calendar.previous')}
            disabled={!first || month <= first}
            onClick={() => onMonth(shiftMonth(month, -1))}
          >
            <ChevronLeft className="size-5" />
          </IconButton>
          <span className="min-w-32 text-center text-sm font-medium" aria-live="polite">
            {format(`${month}-01`, { month: 'long', year: 'numeric' })}
          </span>
          <IconButton
            label={t('daily.calendar.next')}
            disabled={month >= today.slice(0, 7)}
            onClick={() => onMonth(shiftMonth(month, 1))}
          >
            <ChevronRight className="size-5" />
          </IconButton>
        </div>
      </div>
      {calendar.isError ? (
        <p className="py-2 text-sm text-danger">{errorMessage(calendar.error)}</p>
      ) : (
        <>
          <div className="grid grid-cols-7 justify-items-center gap-y-1 text-sm">
            {days.slice(monday, monday + 7).map((d) => (
              <span key={d} className="pb-1 text-xs font-medium text-fg-subtle" aria-hidden>
                {weekday(d)}
              </span>
            ))}
            {blanks > 0 && <span style={{ gridColumn: `span ${blanks}` }} />}
            {days.map((date) => {
              const card = cards.get(date)
              if (card) return <Day key={date} card={card} today={date === today} />
              return (
                <span key={date} className={cn(CIRCLE, 'text-fg-subtle opacity-50')}>
                  {Number(date.slice(8))}
                </span>
              )
            })}
          </div>
          <div className="mt-3 flex flex-wrap gap-x-5 gap-y-2 text-xs text-fg-muted">
            <span className="flex items-center gap-2">
              <span className={cn('relative size-4 rounded-full', FOUND)}>
                <Star
                  className="absolute -top-1 -right-1 size-2.5 fill-medal-gold text-medal-gold"
                  aria-hidden
                />
              </span>
              {t('daily.calendar.found')}
            </span>
            <span className="flex items-center gap-2">
              <span className={cn('size-4 rounded-full', PLAYED)} />
              {t('daily.day.played')}
            </span>
          </div>
        </>
      )}
    </section>
  )
}
