import { useTranslation } from 'react-i18next'

import type { Game } from '@/api/types'
import { Badge } from '@/components/ui'
import { cn } from '@/lib/cn'

/**
 * How close the move being built comes to the best possible move, as a bar
 * without numbers: the best score stays a secret, only the distance shows.
 */
export function MoveRating({
  score,
  best,
  label,
}: {
  score: number | null
  best: number
  /** Replaces the text, for finished games where the best score is no secret. */
  label?: string
}) {
  const { t } = useTranslation()
  const share = best > 0 && score !== null ? Math.min(1, score / best) : 0
  const top = share >= 1

  return (
    <div className="mx-auto flex max-w-xl items-center gap-3 px-4 pt-2">
      <div
        role="meter"
        aria-label={t('game.rating')}
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={Math.round(share * 100)}
        className="relative h-2 flex-1 rounded-full bg-surface-2"
      >
        <div
          className={cn(
            'absolute inset-y-0 left-0 rounded-full transition-[width] duration-300 ease-out-quick',
            top ? 'bg-primary' : 'bg-fg-subtle/50',
          )}
          style={{ width: `${share * 100}%` }}
        />
      </div>
      <span
        className={cn(
          'w-32 shrink-0 truncate text-right text-xs',
          top ? 'font-semibold text-primary-ink' : 'text-fg-muted',
        )}
      >
        {label ?? (top ? t('game.bestMove') : t('game.rating'))}
      </span>
    </div>
  )
}

/** The assists a game was created with, for everybody to see. */
/** The mode of a game that is not classic, and its assists. */
export function AssistBadges({ game, className }: { game: Game; className?: string }) {
  const { t } = useTranslation()
  const on = (['moveRating', 'noMove'] as const).filter((k) => game.assists[k])
  const special = game.mode !== 'classic'
  if (on.length === 0 && !special) return null
  return (
    <div className={cn('flex flex-wrap items-center gap-2', className)}>
      {special && <Badge>{t(`newGame.modes.${game.mode}.name`)}</Badge>}
      {on.length > 0 && <span className="text-sm text-fg-muted">{t('game.assists')}:</span>}
      {on.map((k) => (
        <Badge key={k} tone="primary">
          {t(`newGame.${k}.name`)}
        </Badge>
      ))}
    </div>
  )
}
