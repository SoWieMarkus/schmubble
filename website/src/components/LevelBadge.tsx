import { Sparkles } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'

import { useCurrentUser, useProgress } from '@/api/hooks'
import { cn } from '@/lib/cn'
import { levelShare } from '@/lib/progress'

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

/** The level of the logged in user in the header, links to the progress page. */
export function LevelBadge() {
  const { t } = useTranslation()
  const me = useCurrentUser()
  const progress = useProgress()
  const share = progress.data ? levelShare(progress.data) : 0
  // A ring around the level number fills up towards the next level.
  const r = 14
  const circumference = 2 * Math.PI * r
  const label = t('progress.levelOf', { level: me.level })
  return (
    <Link
      to="/progress"
      title={label}
      aria-label={label}
      className="relative inline-flex size-8 items-center justify-center rounded-full bg-surface-2 text-sm font-semibold text-fg tabular transition-colors hover:bg-surface-3"
    >
      <svg viewBox="0 0 32 32" className="absolute inset-0 size-full -rotate-90" aria-hidden>
        <circle cx="16" cy="16" r={r} fill="none" strokeWidth="2.5" className="stroke-surface-3" />
        <circle
          cx="16"
          cy="16"
          r={r}
          fill="none"
          strokeWidth="2.5"
          strokeLinecap="round"
          className="stroke-medal-gold transition-[stroke-dashoffset] duration-500"
          strokeDasharray={circumference}
          strokeDashoffset={circumference * (1 - share)}
        />
      </svg>
      <span className="relative">{me.level}</span>
    </Link>
  )
}
