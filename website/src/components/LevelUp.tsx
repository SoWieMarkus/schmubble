import { Dialog as RadixDialog } from 'radix-ui'
import { type CSSProperties, Suspense, lazy, useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'

import { useCurrentUser, useProgress } from '@/api/hooks'
import type { UnlockItem } from '@/api/types'
import { LevelRing, UnlockPreview } from '@/components/LevelBadge'
import { Button } from '@/components/ui'
import { itemLabel } from '@/lib/skins'
import { canAnimate3D } from '@/lib/webgl'

const TileRain = lazy(() => import('@/three/TileRain'))

interface LevelUp {
  from: number
  to: number
}

const storageKey = (userId: number) => `seenLevel:${userId}`

function readSeen(userId: number): number | null {
  try {
    const v = localStorage.getItem(storageKey(userId))
    return v === null ? null : Number(v)
  } catch {
    return null
  }
}

function writeSeen(userId: number, level: number) {
  try {
    localStorage.setItem(storageKey(userId), String(level))
  } catch {
    // Without storage a level up may show again next time, that is fine.
  }
}

/**
 * Celebrates every level the logged in user reaches, once, also when it was
 * reached on another device. The first level seen in this browser is no news.
 */
export function LevelUpCelebration() {
  const me = useCurrentUser()
  const [tracked, setTracked] = useState<{ id: number; level: number } | null>(null)
  const [levelUp, setLevelUp] = useState<LevelUp | null>(null)

  // A new user or level: adjust the state during render, React re-renders at once.
  if (tracked?.id !== me.id || tracked.level !== me.level) {
    setTracked({ id: me.id, level: me.level })
    const seen = readSeen(me.id)
    if (seen !== me.level) {
      writeSeen(me.id, me.level)
      if (seen !== null && !Number.isNaN(seen) && me.level > seen) {
        setLevelUp({ from: levelUp?.from ?? seen, to: me.level })
      }
    }
  }

  if (!levelUp) return null
  return <LevelUpDialog levelUp={levelUp} onClose={() => setLevelUp(null)} />
}

/** Sparks flying out of the ring once the new level pops in. */
const sparks = Array.from({ length: 18 }, (_, i) => ({
  angle: `${(360 / 18) * i + (i % 2) * 9}deg`,
  distance: `${70 + (i % 3) * 22}px`,
  color: ['var(--color-medal-gold)', 'var(--primary-ink)', 'var(--color-medal-gold)'][i % 3],
}))

function LevelUpDialog({ levelUp, onClose }: { levelUp: LevelUp; onClose: () => void }) {
  const { t } = useTranslation()
  const me = useCurrentUser()
  const progress = useProgress()
  // The ring fills at the old level, then the new one pops in.
  const [shown, setShown] = useState(levelUp.from)
  const [raining, setRaining] = useState(() => canAnimate3D())
  useEffect(() => {
    const timer = window.setTimeout(() => setShown(levelUp.to), 1100)
    return () => window.clearTimeout(timer)
  }, [levelUp.to])

  const unlocks: UnlockItem[] = (progress.data?.items ?? [])
    .filter((i) => i.level > levelUp.from && i.level <= levelUp.to)
    .toSorted((a, b) => a.level - b.level)

  return (
    <>
      {raining && (
        <Suspense fallback={null}>
          <TileRain letters={Array.from('LEVELUP')} onDone={() => setRaining(false)} />
        </Suspense>
      )}
      <RadixDialog.Root open onOpenChange={(open) => !open && onClose()}>
        <RadixDialog.Portal>
          <RadixDialog.Overlay className="fixed inset-0 z-40 bg-scrim" />
          <RadixDialog.Content className="fixed top-1/2 left-1/2 z-50 flex w-[min(400px,calc(100vw-32px))] -translate-x-1/2 -translate-y-1/2 animate-pop flex-col items-center rounded-2xl bg-surface px-6 pt-8 pb-6 text-center shadow-overlay outline-none">
            <div className="relative mb-4 size-32">
              {shown === levelUp.to &&
                sparks.map((s) => (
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
              <LevelRing
                level={shown}
                share={1}
                fill
                pop={shown === levelUp.to}
                className="size-full font-display text-5xl font-semibold text-fg"
              />
            </div>
            <RadixDialog.Title className="font-display text-3xl font-semibold">
              {t('progress.levelUp.title')}
            </RadixDialog.Title>
            <RadixDialog.Description className="mt-1 text-primary-ink">
              {t('progress.levelUp.reached', { level: levelUp.to })}
            </RadixDialog.Description>
            {unlocks.length > 0 && (
              <div className="mt-5 w-full">
                <div className="text-xs font-semibold tracking-wide text-fg-muted uppercase">
                  {t('progress.levelUp.unlocked')}
                </div>
                <ul className="mt-3 flex flex-wrap justify-center gap-4">
                  {unlocks.slice(0, 6).map((item) => (
                    <li
                      key={`${item.kind}-${item.name}`}
                      className="flex w-16 flex-col items-center gap-1.5"
                    >
                      <UnlockPreview item={item} size="sm" />
                      <span className="w-full truncate text-xs text-fg-muted">
                        {itemLabel(item.name)}
                      </span>
                    </li>
                  ))}
                </ul>
              </div>
            )}
            <div className="mt-6 flex w-full flex-col gap-2">
              <Button onClick={onClose} className="w-full">
                {t('progress.levelUp.continue')}
              </Button>
              {unlocks.length > 0 && (
                <Link
                  to={`/u/${me.username}`}
                  onClick={onClose}
                  className="text-sm font-medium text-primary-ink underline-offset-2 hover:underline"
                >
                  {t('progress.levelUp.toProfile')}
                </Link>
              )}
            </div>
          </RadixDialog.Content>
        </RadixDialog.Portal>
      </RadixDialog.Root>
    </>
  )
}
