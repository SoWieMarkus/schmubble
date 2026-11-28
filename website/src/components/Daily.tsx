import { CalendarCheck, ChevronRight, Flame, Gift, Snowflake } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'

import type { DailyCard, DailyEvent, DailyStreak } from '@/api/types'
import { TileBack } from '@/components/Tile'
import { XPBar } from '@/components/LevelBadge'
import { currentLocale } from '@/i18n'
import { cn } from '@/lib/cn'
import { challengeTitle } from '@/lib/daily'
import { longDate } from '@/lib/format'

/** The flame with the number of days, small enough for a header or a card. */
export function StreakFlame({ streak, className }: { streak: DailyStreak; className?: string }) {
  const { t } = useTranslation()
  const alive = streak.current > 0
  return (
    <span
      className={cn('inline-flex items-center gap-1 font-semibold tabular', className)}
      title={t('daily.streak.days', { count: streak.current })}
    >
      <Flame
        className={cn(
          'size-5',
          alive ? 'fill-medal-gold/30 text-medal-gold' : 'text-fg-subtle',
          alive && !streak.playedToday && 'opacity-60',
        )}
        aria-hidden
      />
      {streak.current}
    </span>
  )
}

/** The streak with longest streak, today and the forgiven day of this week. */
export function StreakPanel({ streak }: { streak: DailyStreak }) {
  const { t } = useTranslation()
  return (
    <div className="flex flex-wrap items-center gap-x-6 gap-y-3 py-2">
      <div className="flex items-center gap-3">
        <Flame
          className={cn(
            'size-10',
            streak.current > 0 ? 'fill-medal-gold/30 text-medal-gold' : 'text-fg-subtle',
          )}
          aria-hidden
        />
        <div>
          <div className="text-sm text-fg-muted">{t('daily.streak.title')}</div>
          <div className="font-display text-3xl font-semibold tabular">
            {t('daily.streak.days', { count: streak.current })}
          </div>
        </div>
      </div>
      <div className="flex flex-col gap-1 text-sm">
        <span className="text-fg-muted tabular">
          {t('daily.streak.longest', { count: streak.longest })}
        </span>
        <span
          className={cn(
            'inline-flex items-center gap-1.5',
            streak.playedToday ? 'text-online' : 'text-fg-muted',
          )}
        >
          <CalendarCheck className="size-4" aria-hidden />
          {streak.playedToday ? t('daily.streak.playedToday') : t('daily.streak.notToday')}
        </span>
        <span className="inline-flex items-center gap-1.5 text-fg-muted">
          <Snowflake
            className={cn('size-4', streak.freezeUsedThisWeek ? 'text-fg-subtle' : 'text-primary')}
            aria-hidden
          />
          {streak.freezeUsedThisWeek ? t('daily.streak.freeUsed') : t('daily.streak.freeAvailable')}
        </span>
      </div>
    </div>
  )
}

/** Progress in an event and the skin it rewards. */
export function EventBanner({ event }: { event: DailyEvent }) {
  const { t } = useTranslation()
  const name = currentLocale() === 'de' ? event.name.de : event.name.en
  let status: string
  switch (event.status) {
    case 'upcoming':
      status = t('daily.event.upcoming', { date: longDate(event.from) })
      break
    case 'completed':
      status = t('daily.event.completed')
      break
    case 'failed':
      status = t('daily.event.failed')
      break
    case 'active':
      status = t('daily.event.progress', { played: event.played, total: event.total })
  }
  return (
    <div className="my-4 rounded-lg border border-line bg-surface-2 p-4">
      <div className="flex items-start gap-3">
        <Gift className="mt-0.5 size-6 shrink-0 text-primary-ink" aria-hidden />
        <div className="min-w-0 flex-1">
          <div className="flex flex-wrap items-baseline justify-between gap-x-4">
            <h2 className="font-display text-xl font-semibold">{name}</h2>
            <span className="text-sm text-fg-muted tabular">{status}</span>
          </div>
          {event.status !== 'upcoming' && (
            <div className="mt-2">
              <XPBar share={event.total > 0 ? event.played / event.total : 0} />
              {event.missed > 0 && (
                <div className="mt-1 text-xs text-fg-subtle">
                  {t('daily.event.missed', { count: event.missed })}
                </div>
              )}
            </div>
          )}
          {event.skin && event.status !== 'failed' && (
            <div className="mt-3 flex items-center gap-3 text-sm text-fg-muted">
              <span className="flex-1">
                {event.awarded ? t('daily.event.rewardEarned') : t('daily.event.reward')}
              </span>
              <TileBack skin={event.skin} className="text-[44px]" />
            </div>
          )}
        </div>
      </div>
    </div>
  )
}

/** A challenge of today or yesterday with a link to play or to its result. */
export function ChallengeCard({ card, revealed }: { card: DailyCard; revealed: boolean }) {
  const { t } = useTranslation()
  const title = challengeTitle(t, card.date, card.event)
  const language = t(`common.languages.${card.language}`, { defaultValue: card.language })
  let detail: string
  if (!card.available) detail = t('daily.notAvailable')
  else if (card.best) detail = t('daily.yourScore', { count: card.best.score })
  else detail = t('daily.notPlayed')
  let action = ''
  if (card.available) {
    if (revealed) action = t('daily.reveal')
    else action = card.best ? t('daily.playAgain') : t('daily.play')
  }
  const body = (
    <>
      <div className="min-w-0 flex-1">
        <div className="text-xs font-semibold tracking-wide text-fg-muted uppercase">
          {language}
        </div>
        <div className="truncate font-display text-lg font-semibold">{title}</div>
        <div className="text-sm text-fg-muted tabular">
          {detail}
          {revealed && card.available && card.solutionScore ? (
            <> · {t('daily.best', { count: card.solutionScore })}</>
          ) : null}
        </div>
      </div>
      {action && (
        <span className="inline-flex shrink-0 items-center gap-1 text-sm font-medium text-primary-ink">
          {action}
          <ChevronRight className="size-4" />
        </span>
      )}
    </>
  )
  const className =
    'flex min-w-0 items-center gap-3 rounded-lg border border-line bg-surface px-4 py-3 transition-colors'
  if (!card.available) return <div className={cn(className, 'opacity-60')}>{body}</div>
  return (
    <Link
      to={`/daily/${card.language}/${card.date}`}
      className={cn(className, 'hover:border-line-strong hover:bg-surface-2')}
    >
      {body}
    </Link>
  )
}

/** The daily challenge on the dashboard: streak, today's title and whether it is played. */
export function DailyTeaser({ streak, today }: { streak: DailyStreak; today: DailyCard[] }) {
  const { t } = useTranslation()
  const first = today.find((c) => c.available)
  if (!first) return null
  const played = today.some((c) => c.best)
  return (
    <Link
      to="/daily"
      className="mb-8 flex items-center gap-3 rounded-lg border border-line bg-surface px-4 py-3 transition-colors hover:border-line-strong hover:bg-surface-2"
    >
      <StreakFlame streak={streak} className="text-xl" />
      <div className="min-w-0 flex-1">
        <div className="font-display text-lg font-semibold">{t('daily.title')}</div>
        <div className="truncate text-sm text-fg-muted">
          {challengeTitle(t, first.date, first.event)} ·{' '}
          {played ? t('daily.streak.playedToday') : t('daily.streak.notToday')}
        </div>
      </div>
      <span className="inline-flex shrink-0 items-center gap-1 text-sm font-medium text-primary-ink">
        {played ? t('daily.playAgain') : t('daily.play')}
        <ChevronRight className="size-4" />
      </span>
    </Link>
  )
}
