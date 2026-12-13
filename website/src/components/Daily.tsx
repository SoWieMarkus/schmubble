import {
  Check,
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
import { XPAmount, XPBar } from '@/components/LevelBadge'
import { IconButton } from '@/components/ui'
import { currentLocale } from '@/i18n'
import { cn } from '@/lib/cn'
import { challengeTitle } from '@/lib/daily'
import { longDate } from '@/lib/format'
import { flagUrl } from '@/lib/urls'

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

/** A burst with a dotted trail, drawn like the lucide icons for the New Year event. */
const Fireworks = createLucideIcon('fireworks', [
  ['path', { d: 'M12 2v3', key: 'ray-n' }],
  ['path', { d: 'M5 9h3', key: 'ray-w' }],
  ['path', { d: 'M16 9h3', key: 'ray-e' }],
  ['path', { d: 'm7 4 2 2', key: 'ray-nw' }],
  ['path', { d: 'm17 4-2 2', key: 'ray-ne' }],
  ['path', { d: 'm7 14 2-2', key: 'ray-sw' }],
  ['path', { d: 'm17 14-2-2', key: 'ray-se' }],
  ['path', { d: 'M12 9h.01', key: 'center' }],
  ['path', { d: 'M12 13v2', key: 'trail' }],
  ['path', { d: 'M12 18v1', key: 'trail-2' }],
  ['path', { d: 'M12 22h.01', key: 'trail-3' }],
])

/** The icon of an event, shown instead of the flame on its played days. */
const EVENT_ICONS: Record<NonNullable<DailyStreakDay['icon']>, LucideIcon> = {
  'santa-hat': SantaHat,
  fireworks: Fireworks,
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

/** Progress in an event and the skin it rewards, flat below the streak. */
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
    <div className="mt-5 flex items-center gap-3">
      <Icon className="size-6 shrink-0 text-primary-ink" aria-hidden />
      <div className="min-w-0 flex-1">
        <div className="flex flex-wrap items-baseline justify-between gap-x-3">
          <h2 className="font-display text-lg font-semibold">{name}</h2>
          <span className="text-sm text-fg-muted tabular">{status}</span>
        </div>
        {event.status !== 'upcoming' && (
          <div className="mt-1.5">
            <XPBar share={event.total > 0 ? event.played / event.total : 0} />
          </div>
        )}
      </div>
      {event.skin && event.status !== 'failed' && (
        <div className="flex shrink-0 flex-col items-center gap-0.5">
          <TileBack skin={event.skin} className="text-[36px]" />
          <span className="text-[11px] text-fg-subtle">
            {event.awarded ? t('daily.event.rewardEarned') : t('daily.event.reward')}
          </span>
        </div>
      )}
    </div>
  )
}

/** One flag per language, like the language toggle of the levels. */
export function LanguageTabs({
  codes,
  value,
  onChange,
}: {
  codes: string[]
  value: string
  onChange: (code: string) => void
}) {
  const { t } = useTranslation()
  if (codes.length < 2) return null
  return (
    <div className="inline-flex rounded-md border border-line bg-surface p-0.5" role="tablist">
      {codes.map((code) => {
        const name = t(`common.languages.${code}`, { defaultValue: code })
        return (
          <button
            key={code}
            type="button"
            role="tab"
            onClick={() => onChange(code)}
            aria-selected={value === code}
            aria-label={name}
            title={name}
            className={cn(
              'flex h-8 w-14 cursor-pointer items-center justify-center rounded transition-colors',
              value === code ? 'bg-surface-2' : 'opacity-50 grayscale hover:opacity-80',
            )}
          >
            <img src={flagUrl(code)} alt="" className="h-4 w-6 rounded-[2px] object-cover" />
          </button>
        )
      })}
    </div>
  )
}

/** Today's challenge of a language: title, score and a short button. */
export function TodayRow({ card }: { card: DailyCard | undefined }) {
  const { t } = useTranslation()
  if (!card?.available) return <p className="py-2 text-fg-subtle">{t('daily.notAvailable')}</p>
  const played = !!card.best
  return (
    <div className="flex items-center gap-3 py-2">
      <div className="min-w-0 flex-1">
        <div className="truncate font-display text-lg font-semibold">
          {challengeTitle(t, card.date, card.event)}
        </div>
        <div className="text-sm text-fg-muted tabular">
          {card.best ? t('daily.yourScore', { count: card.best.score }) : t('daily.notPlayed')}
        </div>
      </div>
      <Link
        to={`/daily/${card.language}/${card.date}`}
        className={cn(
          'inline-flex h-9 shrink-0 items-center rounded-md px-4 text-sm font-medium whitespace-nowrap transition-colors',
          played
            ? 'bg-surface-2 text-fg hover:bg-line'
            : 'bg-primary text-on-primary shadow-sm hover:bg-primary-hover',
        )}
      >
        {played ? t('daily.playAgain') : t('daily.play')}
      </Link>
    </div>
  )
}

/** Yesterday's challenge of a language: my score against the best, opens the result. */
export function YesterdayRow({ card }: { card: DailyCard }) {
  const { t } = useTranslation()
  const best = card.solutionScore ?? 0
  const found = card.best && best > 0 && card.best.score >= best
  return (
    <Link
      to={`/daily/${card.language}/${card.date}`}
      className="group flex items-center gap-3 py-2"
    >
      <div className="min-w-0 flex-1">
        <div className="truncate font-display text-lg font-semibold group-hover:text-primary-ink">
          {challengeTitle(t, card.date, card.event)}
        </div>
        <div className="flex items-center gap-1.5 text-sm text-fg-muted tabular">
          {card.best
            ? t('daily.yesterdayScore', { mine: card.best.score, best })
            : `${t('daily.notPlayed')} · ${t('daily.best', { count: best })}`}
          {found && (
            <Check className="size-4 text-primary-ink" aria-label={t('daily.result.found')} />
          )}
          {(card.xpEarned ?? 0) > 0 && (
            <XPAmount amount={card.xpEarned ?? 0} className="ml-1 text-fg" />
          )}
        </div>
      </div>
      <ChevronRight className="size-5 shrink-0 text-fg-subtle group-hover:text-fg" aria-hidden />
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
