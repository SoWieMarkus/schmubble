import { useQuery } from '@tanstack/react-query'
import { type CSSProperties, type ReactNode, useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'

import type { Placement, Preview } from '@/api/types'
import { cn } from '@/lib/cn'

const SPARKS = 10
const COUNT_MS = 700

/** A new best counts up from the old one; without a [key] it is the score as is. */
function useCountUp(to: number, from: number | undefined, key: number | undefined): number {
  const [progress, setProgress] = useState<{ key: number; p: number } | null>(null)
  useEffect(() => {
    let frame = 0
    if (key !== undefined) {
      const start = performance.now()
      frame = requestAnimationFrame(function step(now) {
        const p = Math.min(1, (now - start) / COUNT_MS)
        setProgress({ key, p })
        if (p < 1) frame = requestAnimationFrame(step)
      })
    }
    return () => cancelAnimationFrame(frame)
  }, [key])
  if (key === undefined || from === undefined || from >= to) return to
  const p = progress?.key === key ? progress.p : 0
  const eased = 1 - (1 - p) ** 3
  return Math.round(from + (to - from) * eased)
}

/**
 * The best move in the header with its word, like "REGIEN · 6". A tap lays
 * it out on the board again, the same in the levels and the daily challenge.
 * A new [celebrate] key makes it pop, glow and count up from [from].
 */
export function BestMoveButton({
  score,
  placements,
  queryKey,
  preview,
  icon,
  onShow,
  celebrate,
  from,
  extra,
  announce,
}: {
  score: number
  placements: Placement[]
  /** Identifies the puzzle; the score is added, a new best loads its word again. */
  queryKey: readonly unknown[]
  preview: (placements: Placement[]) => Promise<Preview>
  icon?: ReactNode
  onShow: () => void
  /** Changes once for every new best, to celebrate it. */
  celebrate?: number
  /** The best before the new one, the count starts there. */
  from?: number
  /** Pops out under the pill with a new best and fades away, like the XP it earned. */
  extra?: ReactNode
  /** Read out with a new best, what the toast said before, like "7 pts · New best". */
  announce?: string
}) {
  const { t } = useTranslation()
  // The best move comes as tiles only; scoring it again gives its words.
  const words = useQuery({
    queryKey: [...queryKey, 'best-words', score],
    // Saved tiles carry their points too, which the preview does not take.
    queryFn: () =>
      preview(
        placements.map(({ row, column, letter, isJoker }) => ({ row, column, letter, isJoker })),
      ),
    enabled: placements.length > 0,
    staleTime: Infinity,
    select: (p) => p.words.map((w) => w.word),
  })
  const shown = useCountUp(score, from, celebrate)
  const counting = celebrate !== undefined && shown < score
  const word = words.data?.[0]
  const label = (n: number) =>
    word ? `${word.toUpperCase()} · ${n}` : t('levels.yourBest', { count: n })
  return (
    <span className="relative inline-flex min-w-0">
      <button
        // A new key starts the animation again for every new best.
        key={`best-${celebrate ?? 'still'}`}
        type="button"
        onClick={onShow}
        title={t('levels.showBest')}
        className={cn(
          'inline-flex min-w-0 cursor-pointer items-center gap-1.5 rounded-full px-2.5 py-1.5 text-sm text-fg-muted tabular transition-colors hover:bg-surface-2 hover:text-fg',
          celebrate !== undefined && 'animate-best',
          counting && 'text-medal-gold',
        )}
      >
        {icon &&
          (celebrate === undefined ? (
            icon
          ) : (
            // A new medal springs in.
            <span key={`icon-${celebrate}`} className="animate-medal-in">
              {icon}
            </span>
          ))}
        {/* The final score holds the width, so the pill does not grow while it counts up. */}
        <span className="grid min-w-0">
          <span aria-hidden className="invisible col-start-1 row-start-1 truncate">
            {label(score)}
          </span>
          <span className="col-start-1 row-start-1 truncate">{label(shown)}</span>
        </span>
      </button>
      {celebrate !== undefined && (
        <span
          key={`sparks-${celebrate}`}
          aria-hidden
          className="pointer-events-none absolute inset-0"
        >
          {Array.from({ length: SPARKS }, (_, i) => (
            <span
              key={i}
              className="absolute top-1/2 left-1/2 size-1.5 animate-best-spark rounded-full"
              style={
                {
                  '--angle': `${(360 / SPARKS) * i + 18}deg`,
                  '--distance': `${34 + (i % 3) * 10}px`,
                  background: i % 2 ? 'var(--color-medal-gold)' : 'var(--primary-ink)',
                  animationDelay: `${0.1 + (i % 4) * 0.03}s`,
                } as CSSProperties
              }
            />
          ))}
        </span>
      )}
      {celebrate !== undefined && extra && (
        <span
          key={`extra-${celebrate}`}
          aria-hidden
          className="pointer-events-none absolute top-full left-1/2 z-10 mt-1 -translate-x-1/2"
        >
          <span className="inline-flex animate-best-chip rounded-full bg-medal-gold/15 px-2 py-0.5 text-xs whitespace-nowrap text-fg shadow-overlay">
            {extra}
          </span>
        </span>
      )}
      <span role="status" className="sr-only">
        {celebrate !== undefined ? announce : ''}
      </span>
    </span>
  )
}
