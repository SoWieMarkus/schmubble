import { useQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import type { Placement, Preview } from '@/api/types'

/**
 * The best move in the header with its word, like "REGIEN · 6". A tap lays
 * it out on the board again, the same in the levels and the daily challenge.
 */
export function BestMoveButton({
  score,
  placements,
  queryKey,
  preview,
  icon,
  onShow,
}: {
  score: number
  placements: Placement[]
  /** Identifies the puzzle; the score is added, a new best loads its word again. */
  queryKey: readonly unknown[]
  preview: (placements: Placement[]) => Promise<Preview>
  icon?: ReactNode
  onShow: () => void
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
  const word = words.data?.[0]
  return (
    <button
      type="button"
      onClick={onShow}
      title={t('levels.showBest')}
      className="inline-flex min-w-0 cursor-pointer items-center gap-1.5 rounded-full px-2.5 py-1.5 text-sm text-fg-muted tabular transition-colors hover:bg-surface-2 hover:text-fg"
    >
      {icon}
      <span className="truncate">
        {word ? `${word.toUpperCase()} · ${score}` : t('levels.yourBest', { count: score })}
      </span>
    </button>
  )
}
