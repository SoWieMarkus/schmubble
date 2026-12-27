import { useTranslation } from 'react-i18next'

import type { BoardPreset, GameMode } from '@/api/types'
import { type Premium, cellKey, parseLayout } from '@/game/geometry'
import { cn } from '@/lib/cn'

const known = ['default', 'diamond', 'crossroads', 'donut', 'islands', 'gates', 'duel'] as const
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

const modes: GameMode[] = ['classic', 'blitz', 'marathon']

/**
 * Chooses how long the game takes. The boards are drawn to the same scale, so
 * the cards show how much smaller or larger a mode is.
 */
export function ModePicker({
  boards,
  value,
  onChange,
}: {
  /** The board of every mode, for the classic one the board chosen now. */
  boards: Partial<Record<GameMode, BoardPreset>>
  value: GameMode
  onChange: (mode: GameMode) => void
}) {
  const { t } = useTranslation()
  const largest = Math.max(1, ...Object.values(boards).map((b) => Math.max(b.width, b.height)))
  return (
    <div>
      <ul className="grid grid-cols-3 gap-2">
        {modes.map((mode) => {
          const board = boards[mode]
          if (!board) return null
          const chosen = mode === value
          return (
            <li key={mode}>
              <button
                type="button"
                onClick={() => onChange(mode)}
                aria-pressed={chosen}
                className={cn(
                  'flex w-full cursor-pointer flex-col items-center rounded-md border p-2 transition-colors',
                  chosen ? 'border-primary-ink bg-primary-soft' : 'border-line hover:bg-surface-2',
                )}
              >
                <span className="mb-1.5 flex aspect-square w-full items-center justify-center">
                  <span
                    className="transition-[width]"
                    style={{ width: `${(board.width / largest) * 100}%` }}
                  >
                    <BoardThumbnail board={board} className="block w-full" />
                  </span>
                </span>
                <span className="text-sm font-medium">{t(`newGame.modes.${mode}.name`)}</span>
                <span className="text-xs text-fg-muted tabular">
                  {board.width}×{board.height}
                </span>
              </button>
            </li>
          )
        })}
      </ul>
      <p className="mt-2 text-sm text-fg-muted">{t(`newGame.modes.${value}.hint`)}</p>
    </div>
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
