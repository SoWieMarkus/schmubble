import type { TFunction } from 'i18next'
import { useEffect, useState } from 'react'

import type { DailyCard, DailyEventDay } from '@/api/types'
import { currentLocale } from '@/i18n'
import { longDate } from '@/lib/format'

/** "Advent #3" on event days, "Challenge of 3 December 2026" otherwise. */
export function challengeTitle(
  t: TFunction,
  date: string,
  event: DailyEventDay | undefined,
): string {
  if (event) {
    const name = currentLocale() === 'de' ? event.name.de : event.name.en
    return t('daily.eventTitle', { name, day: event.day })
  }
  return t('daily.dateTitle', { date: longDate(date) })
}

/** "24 December" in the UI language. Days are UTC days, whatever the time zone here. */
export function dayMonth(date: string): string {
  const day = new Date(date)
  // The date of the page comes from its URL.
  if (Number.isNaN(day.getTime())) return date
  return new Intl.DateTimeFormat(currentLocale(), {
    day: 'numeric',
    month: 'long',
    timeZone: 'UTC',
  }).format(day)
}

/** Whether I found the best possible move. Never known for today. */
export function foundBest(card: Pick<DailyCard, 'best' | 'solutionScore'>): boolean {
  const best = card.solutionScore ?? 0
  return !!card.best && best > 0 && card.best.score >= best
}

/** "Mo", "Tu" for a UTC day in the UI language. */
export function weekday(iso: string): string {
  const name = new Intl.DateTimeFormat(currentLocale(), {
    weekday: 'short',
    timeZone: 'UTC',
  }).format(new Date(iso))
  return name.replace('.', '').slice(0, 2)
}

const pad = (n: number, length = 2) => String(n).padStart(length, '0')

/** Whether a string is a month as YYYY-MM. */
export function isMonth(s: string | null): s is string {
  return !!s && /^\d{4}-(0[1-9]|1[0-2])$/.test(s)
}

/** The month (YYYY-MM) some months after or before another. */
export function shiftMonth(month: string, by: number): string {
  const [year = 0, m = 1] = month.split('-').map(Number)
  const months = year * 12 + (m - 1) + by
  return `${pad(Math.floor(months / 12), 4)}-${pad((months % 12) + 1)}`
}

/**
 * The days of a month (YYYY-MM) as YYYY-MM-DD for a grid of 7 columns that
 * starts on Monday: null for the cells before the first day.
 */
export function monthGrid(month: string): (string | null)[] {
  const first = new Date(`${month}-01`)
  const blanks = (first.getUTCDay() + 6) % 7
  const days = new Date(Date.UTC(first.getUTCFullYear(), first.getUTCMonth() + 1, 0)).getUTCDate()
  return [
    ...Array.from({ length: blanks }, () => null),
    ...Array.from({ length: days }, (_, i) => `${month}-${pad(i + 1)}`),
  ]
}

/** "5 h 12 min" until a point in time, updated every minute. */
export function useCountdown(until: string | undefined): string {
  const [now, setNow] = useState(Date.now)
  useEffect(() => {
    const id = setInterval(() => setNow(Date.now()), 60_000)
    return () => clearInterval(id)
  }, [])
  if (!until) return ''
  const minutes = Math.max(0, Math.ceil((new Date(until).getTime() - now) / 60_000))
  const h = Math.floor(minutes / 60)
  const m = minutes % 60
  return h > 0 ? `${h} h ${m} min` : `${m} min`
}
