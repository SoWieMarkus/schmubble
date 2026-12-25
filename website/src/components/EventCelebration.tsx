import { Dialog as RadixDialog } from 'radix-ui'
import { type CSSProperties, Suspense, lazy, useEffect, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'

import { useCachedDaily, useCurrentUser } from '@/api/hooks'
import type { DailyEvent } from '@/api/types'
import { EventIcon } from '@/components/Daily'
import { TileBack } from '@/components/Tile'
import { Button } from '@/components/ui'
import { currentLocale } from '@/i18n'
import { canAnimate3D } from '@/lib/webgl'

const TileRain = lazy(() => import('@/three/TileRain'))

/** Lets the animations of the move that completed the event come first. */
const OPEN_DELAY = 1500
/** How long the days take to light up, as long as the icon charges (animate-event-charge). */
const DAYS_DURATION = 1300

/**
 * Celebrates every event the player just completed, one after another. It only
 * watches the daily overview other pages load, so it works on all of them.
 */
export function EventCelebration() {
  const daily = useCachedDaily()
  const [seen, setSeen] = useState<string[]>([])
  const [queue, setQueue] = useState<DailyEvent[]>([])

  // Newly completed events: adjust the state during render, the next load of
  // the overview does not report them as just awarded anymore.
  const fresh = (daily.data?.events ?? []).filter((e) => e.justAwarded && !seen.includes(e.id))
  if (fresh.length > 0) {
    setSeen([...seen, ...fresh.map((e) => e.id)])
    setQueue([...queue, ...fresh])
  }

  const event = queue[0]
  if (!event) return null
  return <Delayed key={event.id} event={event} onClose={() => setQueue((q) => q.slice(1))} />
}

function Delayed({ event, onClose }: { event: DailyEvent; onClose: () => void }) {
  const [open, setOpen] = useState(false)
  useEffect(() => {
    const timer = window.setTimeout(() => setOpen(true), OPEN_DELAY)
    return () => window.clearTimeout(timer)
  }, [])
  return open ? <EventDialog event={event} onClose={onClose} /> : null
}

/** Sparks flying out of the ring once the skin is revealed. */
const sparks = Array.from({ length: 24 }, (_, i) => ({
  angle: `${(360 / 24) * i + (i % 2) * 7}deg`,
  distance: `${95 + (i % 3) * 26}px`,
  color: i % 3 === 1 ? 'var(--primary-ink)' : 'var(--color-medal-gold)',
}))

/** A ring with one segment per day of the event, lighting up one after another. */
function DayRing({ days }: { days: number }) {
  const gap = days > 1 ? 0.25 : 0
  return (
    <svg viewBox="0 0 100 100" className="absolute inset-0 size-full -rotate-90" aria-hidden>
      {Array.from({ length: days }, (_, i) => i).map((day) => (
        <g
          key={day}
          fill="none"
          strokeWidth={5}
          strokeDasharray={`${1 - gap} ${days - 1 + gap}`}
          strokeDashoffset={-day}
        >
          <circle cx={50} cy={50} r={46} pathLength={days} className="stroke-line" />
          <circle
            cx={50}
            cy={50}
            r={46}
            pathLength={days}
            className="animate-event-day stroke-medal-gold"
            style={{ animationDelay: `${200 + ((DAYS_DURATION - 400) / days) * day}ms` }}
          />
        </g>
      ))}
    </svg>
  )
}

function EventDialog({ event, onClose }: { event: DailyEvent; onClose: () => void }) {
  const { t } = useTranslation()
  const me = useCurrentUser()
  const name = currentLocale() === 'de' ? event.name.de : event.name.en
  // The days light up first, then the icon turns into the skin.
  const [revealed, setRevealed] = useState(false)
  const [raining, setRaining] = useState(() => canAnimate3D())
  // Stable, new letters would restart the rain.
  const letters = useMemo(() => Array.from(name.toUpperCase().replace(/[^\p{L}]/gu, '')), [name])

  return (
    <>
      {revealed && raining && (
        <Suspense fallback={null}>
          <TileRain letters={letters} onDone={() => setRaining(false)} />
        </Suspense>
      )}
      <RadixDialog.Root open onOpenChange={(open) => !open && onClose()}>
        <RadixDialog.Portal>
          <RadixDialog.Overlay className="fixed inset-0 z-40 bg-scrim" />
          <RadixDialog.Content className="fixed top-1/2 left-1/2 z-50 flex w-[min(400px,calc(100vw-32px))] -translate-x-1/2 -translate-y-1/2 animate-pop flex-col items-center overflow-hidden rounded-2xl bg-surface px-6 pt-10 pb-6 text-center shadow-overlay outline-none">
            <div className="relative mb-6 flex size-40 items-center justify-center">
              {revealed && (
                <>
                  <span className="pointer-events-none absolute -inset-24 event-rays" aria-hidden />
                  {sparks.map((s) => (
                    <span
                      key={s.angle}
                      className="pointer-events-none absolute top-1/2 left-1/2 size-2 animate-level-spark rounded-full"
                      style={
                        {
                          '--angle': s.angle,
                          '--distance': s.distance,
                          background: s.color,
                        } as CSSProperties
                      }
                      aria-hidden
                    />
                  ))}
                </>
              )}
              <DayRing days={Math.max(event.total, 1)} />
              {revealed ? (
                <span className="relative inline-flex animate-event-reveal">
                  <TileBack skin={event.skin} className="text-[84px]" />
                </span>
              ) : (
                <span
                  className="relative inline-flex animate-event-charge text-medal-gold"
                  onAnimationEnd={() => setRevealed(true)}
                >
                  <EventIcon paths={event.iconPaths} className="size-16" />
                </span>
              )}
            </div>
            <RadixDialog.Title className="relative font-display text-3xl font-semibold">
              {t('daily.event.completed')}
            </RadixDialog.Title>
            <RadixDialog.Description className="relative mt-1 text-primary-ink">
              {t('daily.event.awarded', { name })}
            </RadixDialog.Description>
            <div className="relative mt-2 text-sm text-fg-muted tabular">
              {t('daily.event.progress', { played: event.played, total: event.total })}
            </div>
            <div className="relative mt-6 flex w-full flex-col gap-2">
              <Button onClick={onClose} className="w-full">
                {t('progress.levelUp.continue')}
              </Button>
              <Link
                to={`/u/${me.username}`}
                onClick={onClose}
                className="text-sm font-medium text-primary-ink underline-offset-2 hover:underline"
              >
                {t('progress.levelUp.toProfile')}
              </Link>
            </div>
          </RadixDialog.Content>
        </RadixDialog.Portal>
      </RadixDialog.Root>
    </>
  )
}
