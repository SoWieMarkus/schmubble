import { useTranslation } from 'react-i18next'

import type { BoardPreset } from '@/api/types'
import { type Premium, cellKey, parseLayout } from '@/game/geometry'
import { cn } from '@/lib/cn'

const known = [
  'default',
  'diamond',
  'crossroads',
  'donut',
  'islands',
  'pinwheel',
  'blitz',
  'duel',
] as const
type KnownBoard = (typeof known)[number]
const isKnown = (id: string): id is KnownBoard => (known as readonly string[]).includes(id)

const premiumFill: Record<Exclude<Premium, 'hole'>, string> = {
  none: 'fill-cell',
  start: 'fill-primary-ink',
  dl: 'fill-cell-dl',
  tl: 'fill-cell-tl',
  dw: 'fill-cell-dw',
  tw: 'fill-cell-tw',
}

/** A tiny drawing of a board layout, scaled to its box. */
export function BoardThumbnail({ board, className }: { board: BoardPreset; className?: string }) {
  const layout = parseLayout(board.layout, board.width, board.height)
  return (
    <svg
      viewBox={`0 0 ${board.width * 10} ${board.height * 10}`}
      className={className}
      aria-hidden="true"
    >
      {layout.premium.flatMap((row, r) =>
        row.map((p, c) =>
          p === 'hole' ? null : (
            <rect
              key={cellKey(r, c)}
              x={c * 10 + 0.75}
              y={r * 10 + 0.75}
              width={8.5}
              height={8.5}
              rx={1.5}
              className={premiumFill[p]}
            />
          ),
        ),
      )}
    </svg>
  )
}

export function BoardPicker({
  boards,
  value,
  onChange,
}: {
  boards: BoardPreset[]
  value: string
  onChange: (id: string) => void
}) {
  const { t } = useTranslation()
  const name = (id: string) => (isKnown(id) ? t(`newGame.boards.${id}.name`) : id)
  const selected = boards.find((b) => b.id === value)
  return (
    <div>
      <ul className="grid grid-cols-4 gap-2">
        {boards.map((b) => {
          const chosen = b.id === value
          return (
            <li key={b.id}>
              <button
                type="button"
                onClick={() => onChange(b.id)}
                aria-pressed={chosen}
                className={cn(
                  'flex w-full cursor-pointer flex-col items-center gap-1.5 rounded-md border p-2 transition-colors',
                  chosen ? 'border-primary-ink bg-primary-soft' : 'border-line hover:bg-surface-2',
                )}
              >
                <BoardThumbnail board={b} className="aspect-square w-full" />
                <span className="w-full truncate text-center text-xs font-medium">
                  {name(b.id)}
                </span>
              </button>
            </li>
          )
        })}
      </ul>
      {selected && isKnown(selected.id) && (
        <p className="mt-2 text-sm text-fg-muted">
          <span className="text-fg-subtle tabular">
            {selected.width}×{selected.height}
          </span>{' '}
          · {t(`newGame.boards.${selected.id}.hint`)}
        </p>
      )}
    </div>
  )
}
