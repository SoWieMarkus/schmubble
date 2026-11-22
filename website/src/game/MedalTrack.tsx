import { useTranslation } from 'react-i18next'

import type { Level } from '@/api/types'
import { MedalBadge } from '@/components/Medal'
import { cn } from '@/lib/cn'
import { medalBg, medals } from '@/lib/medals'

/**
 * The points of the move being built on a scale up to the best possible
 * move, with a mark for every medal and for the player's best so far.
 */
export function MedalTrack({
  thresholds,
  score,
  best,
}: {
  thresholds: Level['thresholds']
  /** Score of the current draft, null without a legal draft. */
  score: number | null
  best: number | null
}) {
  const { t } = useTranslation()
  const max = thresholds.champion
  const at = (points: number) => `${Math.min(100, (points / max) * 100)}%`
  const shown = score ?? 0
  const reached = medals.findLast((m) => shown >= thresholds[m])

  return (
    <div className="px-5 pt-3 pb-1">
      <div className="relative h-2 rounded-full bg-surface-2">
        <div
          className={cn(
            'absolute inset-y-0 left-0 rounded-full transition-[width] duration-300 ease-out-quick',
            reached ? medalBg[reached] : 'bg-fg-subtle/50',
          )}
          style={{ width: at(shown) }}
        />
        {best !== null && best > 0 && (
          <div
            className="absolute -top-1 -bottom-1 w-0.5 -translate-x-1/2 rounded bg-fg"
            style={{ left: at(best) }}
            title={t('levels.yourBest', { count: best })}
          />
        )}
      </div>
      <div className="relative mt-1 h-8">
        {medals.map((m) => (
          <div
            key={m}
            className="absolute flex -translate-x-1/2 flex-col items-center text-[11px] leading-tight text-fg-muted tabular"
            style={{ left: m === 'champion' ? 'calc(100% - 10px)' : at(thresholds[m]) }}
          >
            <MedalBadge
              medal={shown >= thresholds[m] ? m : 'none'}
              className={cn('size-4', shown < thresholds[m] && 'text-fg-subtle')}
              label={false}
            />
            <span title={t(`levels.medals.${m}`)}>{thresholds[m]}</span>
          </div>
        ))}
      </div>
    </div>
  )
}
