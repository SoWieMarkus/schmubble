import { Sparkles } from 'lucide-react'
import { type CSSProperties, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'

import { useCurrentUser, useProgress } from '@/api/hooks'
import type { UnlockItem } from '@/api/types'
import { cn } from '@/lib/cn'
import { levelShare } from '@/lib/progress'
import { avatarUrl } from '@/lib/urls'

import { TileBack } from './Tile'

/** An XP amount with the sparkle icon, e.g. "+30 XP". */
export function XPAmount({
  amount,
  plus = true,
  className,
}: {
  amount: number
  plus?: boolean
  className?: string
}) {
  const { t } = useTranslation()
  return (
    <span className={cn('inline-flex items-center gap-1 font-semibold tabular', className)}>
      <Sparkles className="size-4 text-medal-gold" strokeWidth={2.25} aria-hidden />
      {t(plus ? 'progress.xpPlus' : 'progress.xp', { count: amount })}
    </span>
  )
}

/** Horizontal bar of the progress within the current level. */
export function XPBar({ share, className }: { share: number; className?: string }) {
  return (
    <div
      className={cn('h-2 overflow-hidden rounded-full bg-surface-3', className)}
      role="progressbar"
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={Math.round(share * 100)}
    >
      <div
        className="h-full rounded-full bg-medal-gold transition-[width] duration-500"
        style={{ width: `${share * 100}%` }}
      />
    </div>
  )
}

/** A skin or avatar that a level unlocks. */
export function UnlockPreview({ item, size }: { item: UnlockItem; size: 'sm' | 'lg' }) {
  if (item.kind === 'skin') {
    return <TileBack skin={item.name} className={size === 'lg' ? 'text-[88px]' : 'text-[44px]'} />
  }
  return (
    <img
      src={avatarUrl(item.name)}
      alt=""
      className={cn(
        'rounded-full bg-surface-2 object-cover',
        size === 'lg' ? 'size-24' : 'size-11',
      )}
      loading="lazy"
    />
  )
}

/**
 * The level in a ring that fills up towards the next level. [fill] runs a
 * full ring once (the level up), from empty; [pop] springs the number in.
 */
export function LevelRing({
  level,
  share,
  className,
  fill = false,
  pop = false,
}: {
  level: number
  share: number
  className?: string
  fill?: boolean
  pop?: boolean
}) {
  const r = 14
  const circumference = 2 * Math.PI * r
  return (
    <span className={cn('relative inline-flex items-center justify-center tabular', className)}>
      <svg viewBox="0 0 32 32" className="absolute inset-0 size-full -rotate-90" aria-hidden>
        <circle cx="16" cy="16" r={r} fill="none" strokeWidth="2.5" className="stroke-surface-3" />
        <circle
          cx="16"
          cy="16"
          r={r}
          fill="none"
          strokeWidth="2.5"
          strokeLinecap="round"
          className={cn(
            'stroke-medal-gold',
            fill ? 'animate-level-fill' : 'transition-[stroke-dashoffset] duration-500',
          )}
          style={{ '--ring': circumference, strokeDasharray: circumference } as CSSProperties}
          strokeDashoffset={fill ? 0 : circumference * (1 - share)}
        />
      </svg>
      <span key={level} className={cn('relative', pop && 'animate-level-pop')}>
        {level}
      </span>
    </span>
  )
}

/** The level of the logged in user in the header, links to the own profile. */
export function LevelBadge() {
  const { t } = useTranslation()
  const me = useCurrentUser()
  const progress = useProgress()
  const share = progress.data ? levelShare(progress.data) : 0
  const label = t('progress.levelOf', { level: me.level })
  // A new level makes the badge glow for a moment.
  const [glow, setGlow] = useState(0)
  const [previous, setPrevious] = useState(me.level)
  if (me.level !== previous) {
    setPrevious(me.level)
    if (me.level > previous) setGlow(glow + 1)
  }
  return (
    <Link
      key={glow}
      to={`/u/${me.username}`}
      title={label}
      aria-label={label}
      className={cn(
        'inline-flex size-8 items-center justify-center rounded-full bg-surface-2 text-sm font-semibold text-fg transition-colors hover:bg-surface-3',
        glow > 0 && 'animate-level-glow',
      )}
    >
      <LevelRing level={me.level} share={share} className="size-full" />
    </Link>
  )
}
