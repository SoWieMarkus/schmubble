import type { TFunction } from 'i18next'
import { useEffect, useState } from 'react'

import type { DailyEventDay } from '@/api/types'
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
