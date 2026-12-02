import {
  ChevronRight,
  createLucideIcon,
  Flame,
  Gift,
  Info,
  type LucideIcon,
  Snowflake,
  X,
} from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'

import type { DailyCard, DailyEvent, DailyStreak, DailyStreakDay } from '@/api/types'
import { ResponsiveDialog } from '@/components/Dialog'
import { TileBack } from '@/components/Tile'
import { XPBar } from '@/components/LevelBadge'
import { IconButton } from '@/components/ui'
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

/** "Mo", "Tu" for a UTC day in the UI language. */
function weekday(iso: string): string {
  const name = new Intl.DateTimeFormat(currentLocale(), {
    weekday: 'short',
    timeZone: 'UTC',
  }).format(new Date(iso))
  return name.replace('.', '').slice(0, 2)
}

/** Drawn like the lucide icons: 24 px grid, 2 px round strokes. */
const SantaHat = createLucideIcon('santa-hat', [
  ['path', { d: 'M5 16h14a2 2 0 0 1 0 4H5a2 2 0 0 1 0-4Z', key: 'brim' }],
  ['path', { d: 'M6 16c0-6 3-11 8-12 3-.5 5 1.5 5 5', key: 'top' }],
  ['path', { d: 'M18 16c0-3-1-6-3-8', key: 'side' }],
  ['path', { d: 'M17 11a2 2 0 1 0 4 0a2 2 0 1 0-4 0', key: 'pompom' }],
])

/** The icon of an event, shown instead of the flame on its played days. */
const EVENT_ICONS: Record<NonNullable<DailyStreakDay['icon']>, LucideIcon> = {
  'santa-hat': SantaHat,
}

const DAY_ICONS: Record<DailyStreakDay['state'], { icon?: typeof Flame; className: string }> = {
  played: {
    icon: Flame,
    className: 'bg-medal-gold/15 [&>svg]:fill-medal-gold/30 [&>svg]:text-medal-gold',
  },
  frozen: { icon: Snowflake, className: 'bg-primary-soft [&>svg]:text-primary-ink' },
  missed: { icon: X, className: 'bg-danger-soft [&>svg]:text-danger' },
  open: { className: 'border-2 border-dashed border-line-strong' },
  none: { className: '' },
}

/** The icon of a day in the streak strip. */
function DayIcon({
  state,
  event,
}: {
  state: DailyStreakDay['state']
  event?: DailyStreakDay['icon']
}) {
  const { className } = DAY_ICONS[state]
  const Icon = state === 'played' && event ? EVENT_ICONS[event] : DAY_ICONS[state].icon
  return (
    <span
      className={cn('flex size-9 shrink-0 items-center justify-center rounded-full', className)}
      aria-hidden
    >
      {Icon ? (
        <Icon className="size-5" />
      ) : (
        state === 'none' && <span className="size-1.5 rounded-full bg-line-strong" />
      )}
    </span>
  )
}

/** The last 7 days: played, forgiven, missed. Today is the last one. */
function StreakStrip({ days }: { days: DailyStreakDay[] }) {
  const { t } = useTranslation()
  return (
    <ol className="grid grid-cols-7 gap-1">
      {days.map((d, i) => {
        const today = i === days.length - 1
        const label = `${longDate(d.date)}: ${t(`daily.day.${d.state}`)}`
        return (
          <li
            key={d.date}
            className="flex flex-col items-center gap-1"
            title={label}
            aria-label={label}
          >
            <span className={cn('text-xs font-medium', today ? 'text-fg' : 'text-fg-subtle')}>
              {weekday(d.date)}
            </span>
            <DayIcon state={d.state} event={d.icon} />
          </li>
        )
      })}
    </ol>
  )
}

/** The running and longest streak with the last 7 days. */
export function StreakPanel({ streak }: { streak: DailyStreak }) {
  const { t } = useTranslation()
  return (
    <div className="rounded-lg border border-line bg-surface p-4">
      <div className="mb-4 flex items-center gap-3">
        <Flame
          className={cn(
            'size-10',
            streak.current > 0 ? 'fill-medal-gold/30 text-medal-gold' : 'text-fg-subtle',
          )}
          aria-hidden
        />
        <div>
          <div className="font-display text-3xl font-semibold tabular">
            {t('daily.streak.days', { count: streak.current })}
          </div>
          <div className="text-sm text-fg-muted tabular">
            {t('daily.streak.longest', { count: streak.longest })}
          </div>
        </div>
      </div>
      <StreakStrip days={streak.days} />
    </div>
  )
}

/** The (i) next to the title: the rules in a few lines and what the icons mean. */
export function DailyInfo() {
  const { t } = useTranslation()
  const [open, setOpen] = useState(false)
  const legend: DailyStreakDay['state'][] = ['played', 'frozen', 'missed', 'open']
  return (
    <>
      <IconButton label={t('daily.info.title')} onClick={() => setOpen(true)}>
        <Info className="size-5" />
      </IconButton>
      <ResponsiveDialog open={open} onOpenChange={setOpen} title={t('daily.info.title')}>
        <ul className="flex list-disc flex-col gap-2 pl-5">
          <li>{t('daily.info.board')}</li>
          <li>{t('daily.info.streak')}</li>
          <li>{t('daily.info.score')}</li>
          <li>{t('daily.info.freeze')}</li>
        </ul>
        <div className="mt-5 grid grid-cols-2 gap-3 text-sm text-fg-muted">
          {legend.map((state) => (
            <div key={state} className="flex items-center gap-2">
              <DayIcon state={state} />
              {t(`daily.day.${state}`)}
            </div>
          ))}
        </div>
      </ResponsiveDialog>
    </>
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
      if (event.missed > 0) status += ` · ${t('daily.event.missed', { count: event.missed })}`
  }
  const Icon = event.icon ? EVENT_ICONS[event.icon] : Gift
  return (
    <div className="mt-3 rounded-lg border border-line bg-surface-2 p-4">
      <div className="flex items-start gap-3">
        <Icon className="mt-0.5 size-6 shrink-0 text-primary-ink" aria-hidden />
        <div className="min-w-0 flex-1">
          <div className="flex flex-wrap items-baseline justify-between gap-x-4">
            <h2 className="font-display text-xl font-semibold">{name}</h2>
            <span className="text-sm text-fg-muted tabular">{status}</span>
          </div>
          {event.status !== 'upcoming' && (
            <div className="mt-2">
              <XPBar share={event.total > 0 ? event.played / event.total : 0} />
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
