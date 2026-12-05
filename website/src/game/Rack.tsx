import { type RefObject, Fragment } from 'react'

import type { Tile as TileData } from '@/api/types'
import { Tile } from '@/components/Tile'
import { cn } from '@/lib/cn'

import { type DragSource, type DragState, isDragged } from './useTileDrag'

/** Tile edge on the rack: as large as fits seven tiles, at most 54px. */
export const RACK_TILE = 'min(54px, calc((100vw - 32px - 6 * 6px) / 7))'

interface Props {
  rackRef: RefObject<HTMLDivElement | null>
  rack: TileData[]
  order: number[]
  selected: number | null
  /** Rack indices just drawn from the bag: they rise in one after another. */
  drawn?: number[]
  drag: DragState | null
  bind: (
    source: DragSource,
    tile: TileData,
  ) => Record<string, (e: React.PointerEvent<HTMLElement>) => void>
}

/** Milliseconds before the first drawn tile rises, after the move landed. */
const DRAW_DELAY = 150
/** Milliseconds between drawn tiles. */
const DRAW_STAGGER = 80

function Gap() {
  return (
    <span className="size-[1em] shrink-0 rounded-[0.14em] border-2 border-dashed border-primary/50" />
  )
}

/**
 * The player's tiles. While a tile is dragged over the rack, a gap shows
 * where it will be inserted.
 */
export function Rack({ rackRef, rack, order, selected, drawn, drag, bind }: Props) {
  const gapAt = drag?.target?.kind === 'rack' ? drag.target.index : null
  const visible = order.filter((i) => !isDragged(drag, { kind: 'rack', rack: i }))
  // Position among the visible tiles, the dragged tile does not count.
  const positions = new Map(visible.map((rackIndex, position) => [rackIndex, position]))

  return (
    <div
      ref={rackRef}
      className="relative flex min-h-[calc(min(54px,(100vw-68px)/7)+20px)] items-center justify-center gap-1.5 px-4 py-2.5"
      style={{ fontSize: RACK_TILE }}
    >
      {order.map((i) => {
        const tile = rack[i]
        if (!tile) return null
        const source: DragSource = { kind: 'rack', rack: i }
        const dragged = isDragged(drag, source)
        const drawnAt = drawn?.indexOf(i) ?? -1
        return (
          <Fragment key={i}>
            {!dragged && gapAt === positions.get(i) && <Gap />}
            <span
              {...bind(source, tile)}
              data-rack-slot={i}
              data-draggable
              className={cn(
                'inline-flex cursor-grab touch-none transition-transform duration-150 [-webkit-touch-callout:none]',
                selected === i && '-translate-y-[0.18em]',
                // The dragged tile stays mounted: it holds the pointer capture.
                dragged && 'absolute opacity-0',
              )}
            >
              <Tile
                letter={tile.isJoker ? '' : tile.letter}
                score={tile.score}
                isJoker={tile.isJoker}
                className={cn(
                  selected === i && 'ring-[0.05em] ring-primary-ink',
                  drawnAt >= 0 && 'animate-draw',
                )}
                style={
                  drawnAt >= 0
                    ? { animationDelay: `${DRAW_DELAY + drawnAt * DRAW_STAGGER}ms` }
                    : undefined
                }
              />
            </span>
          </Fragment>
        )
      })}
      {gapAt !== null && gapAt >= visible.length && <Gap />}
      {drag?.source.kind === 'rack' && gapAt === null && visible.length < order.length && (
        <span className="size-[1em] shrink-0 rounded-[0.14em] bg-surface-3/60" />
      )}
    </div>
  )
}
