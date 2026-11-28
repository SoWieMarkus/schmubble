import {
  type ReactNode,
  type RefObject,
  Suspense,
  lazy,
  memo,
  useEffect,
  useId,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
} from 'react'
import { useTranslation } from 'react-i18next'

import type { BoardTile, Tile as TileData } from '@/api/types'
import { FlipTile, Tile } from '@/components/Tile'
import { cn } from '@/lib/cn'

import {
  CELL,
  GAP,
  type Layout,
  PAD,
  type Premium,
  badgePosition,
  boardSize,
  cellKey,
  cellOrigin,
  mergedPath,
  mergedPieces,
} from './geometry'
import type { LandingFlip } from './useLandingFlip'
import type { View } from './usePanZoom'
import { type DragSource, type DragState, isDragged } from './useTileDrag'

const PlaceBurst3D = lazy(() => import('@/three/PlaceBurst'))

/** If the 3D tiles never land (lost WebGL context, say), show the move anyway. */
const BURST_TIMEOUT = 6000

const premiumStyle: Record<Premium, string> = {
  none: 'bg-cell',
  start: 'bg-cell-dw',
  dl: 'bg-cell-dl',
  tl: 'bg-cell-tl text-white/90',
  dw: 'bg-cell-dw',
  tw: 'bg-cell-tw text-white/90',
  hole: 'bg-transparent',
}

/** The empty grid. It only changes with the layout, so it is memoized. */
const Grid = memo(function Grid({ layout }: { layout: Layout }) {
  const { t } = useTranslation()
  return (
    <div
      className="absolute inset-0 grid"
      style={{
        gridTemplateColumns: `repeat(${layout.cols}, ${CELL}px)`,
        gridAutoRows: `${CELL}px`,
        gap: GAP,
        padding: PAD,
      }}
    >
      {layout.premium.flatMap((row, r) =>
        row.map((p, c) => (
          <div
            key={cellKey(r, c)}
            className={cn(
              'flex items-center justify-center rounded-[5px] text-center text-[10px] leading-none font-semibold text-cell-ink select-none',
              premiumStyle[p],
              p === 'start' && 'text-[20px]',
            )}
          >
            {p !== 'none' && p !== 'hole' && t(`game.premium.${p}`)}
          </div>
        )),
      )}
    </div>
  )
})

/** Seconds between the tiles of one move landing. */
const FLIP_STAGGER = 0.09

export interface DraftTile {
  key: string
  row: number
  col: number
  rack: number
  tile: TileData
  /** Letter chosen for a joker, null while open. */
  letter: string | null
}

interface Props {
  container: RefObject<HTMLDivElement | null>
  layout: Layout
  view: View
  animating: boolean
  handlers: Record<string, (e: React.PointerEvent<HTMLDivElement>) => void>
  tiles: BoardTile[]
  /** Turn number of the last move, its tiles are highlighted. */
  lastTurn: number | null
  /** A move that just came in: its tiles land skin up and flip over. */
  flip: LandingFlip | null
  draft: DraftTile[]
  drag: DragState | null
  bind: (
    source: DragSource,
    tile: TileData,
  ) => Record<string, (e: React.PointerEvent<HTMLElement>) => void>
  /** Floating score of the draft, shown next to its last tile. */
  badge: ReactNode
  badgeAt: { row: number; col: number } | null
  /** Rack tile chosen by a tap: empty cells invite to place it. */
  placing: boolean
}

function Positioned({
  row,
  col,
  children,
  className,
  z = row + 1,
}: {
  row: number
  col: number
  children: ReactNode
  className?: string
  /** Lower rows lie in front: their tiles cover the edge of the tile above. */
  z?: number
}) {
  const o = cellOrigin(row, col)
  return (
    <div
      // Flex, not inline: an inline tile would sit on the text baseline of the
      // 44px line and drop below the cell.
      className={cn('absolute flex', className)}
      style={{ left: o.x, top: o.y, width: CELL, height: CELL, fontSize: CELL, zIndex: z }}
    >
      {children}
    </div>
  )
}

/**
 * Played tiles of earlier moves as one wooden surface: a soft shadow, the
 * wooden edge below, and the face on top. Letters are drawn as bare tiles.
 */
const MergedSurface = memo(function MergedSurface({
  path,
  width,
  height,
}: {
  path: string
  width: number
  height: number
}) {
  // React ids carry characters that url(#…) does not take.
  const shadow = `merged-shadow-${useId().replace(/[^\w-]/g, '')}`
  if (!path) return null
  return (
    <svg
      className="pointer-events-none absolute inset-0 overflow-visible"
      width={width}
      height={height}
      viewBox={`0 0 ${width} ${height}`}
      aria-hidden
    >
      <defs>
        <filter id={shadow} x="-10%" y="-10%" width="120%" height="120%">
          <feGaussianBlur stdDeviation={CELL * 0.06} />
        </filter>
      </defs>
      <path
        d={path}
        transform={`translate(0 ${CELL * 0.1})`}
        filter={`url(#${shadow})`}
        className="fill-[rgb(40_25_10/0.25)]"
      />
      <path d={path} transform={`translate(0 ${CELL * 0.06})`} className="fill-tile-edge" />
      <path d={path} className="fill-[color-mix(in_oklab,var(--tile-top),var(--tile))]" />
    </svg>
  )
})

/**
 * The score of the draft at its last tile, outside the scaled board so it
 * keeps its size at every zoom and never leaves the visible part of the board.
 */
function ScoreBadge({
  container,
  view,
  animating,
  row,
  col,
  children,
}: {
  container: RefObject<HTMLDivElement | null>
  view: View
  animating: boolean
  row: number
  col: number
  children: ReactNode
}) {
  const ref = useRef<HTMLDivElement | null>(null)
  // Placed by hand after layout: it needs its own measured size.
  useLayoutEffect(() => {
    const el = ref.current
    const box = container.current
    if (!el || !box) return
    const o = cellOrigin(row, col)
    const p = badgePosition(
      { x: view.x + o.x * view.scale, y: view.y + o.y * view.scale },
      { x: view.x + (o.x + CELL) * view.scale, y: view.y + (o.y + CELL) * view.scale },
      { width: el.offsetWidth, height: el.offsetHeight },
      { width: box.clientWidth, height: box.clientHeight },
      BADGE_MARGIN,
    )
    el.style.transform = `translate3d(${p.x}px, ${p.y}px, 0)`
  })
  return (
    <div
      ref={ref}
      className={cn(
        'pointer-events-none absolute top-0 left-0 z-10',
        animating && 'transition-transform duration-[260ms] ease-out',
      )}
      style={{ fontSize: 13 }}
    >
      {children}
    </div>
  )
}

/** Distance of the score badge from the edges of the board view. */
const BADGE_MARGIN = 4

export function Board({
  container,
  layout,
  view,
  animating,
  handlers,
  tiles,
  lastTurn,
  flip,
  draft,
  drag,
  bind,
  badge,
  badgeAt,
  placing,
}: Props) {
  const size = boardSize(layout)
  const flipTiles = useMemo(
    () =>
      flip
        ? tiles
            .filter((t) => t.turnNumber === flip.turn)
            .toSorted((a, b) => a.row - b.row || a.column - b.column)
        : [],
    [tiles, flip],
  )
  const flipOrder = useMemo(
    () => new Map(flipTiles.map((t, i) => [cellKey(t.row, t.column), i])),
    [flipTiles],
  )
  // Earlier moves grow together into one wooden surface; the last move (and
  // one still landing) stays separate tiles that glow and flip.
  const flipTurn = flip?.turn
  const merged = useMemo(
    () => tiles.filter((t) => t.turnNumber !== lastTurn && t.turnNumber !== flipTurn),
    [tiles, lastTurn, flipTurn],
  )
  const mergedSurface = useMemo(
    () => mergedPath(mergedPieces(merged.map((t) => ({ row: t.row, col: t.column })))),
    [merged],
  )
  const isMerged = (t: BoardTile) => t.turnNumber !== lastTurn && t.turnNumber !== flipTurn

  // The 3D overlay follows panning and zooming while it plays.
  const viewRef = useRef(view)
  useEffect(() => {
    viewRef.current = view
  })
  // Turn whose 3D tiles have landed, and whose overlay has faded out.
  const [landed, setLanded] = useState<number | null>(null)
  const [gone, setGone] = useState<number | null>(null)
  const in3D = flip?.in3D === true
  const flying = in3D && landed !== flip.turn
  const burst = in3D && gone !== flip.turn
  useEffect(() => {
    if (!flip?.in3D) return undefined
    const id = setTimeout(() => {
      setLanded(flip.turn)
      setGone(flip.turn)
    }, BURST_TIMEOUT)
    return () => clearTimeout(id)
  }, [flip])
  const target = drag?.target?.kind === 'cell' ? drag.target.key : null
  const targetPos = target ? target.split(':').map(Number) : null

  return (
    <div
      ref={container}
      className={cn(
        'relative h-full w-full touch-none overflow-hidden select-none',
        placing && 'cursor-crosshair',
      )}
      {...handlers}
    >
      <div
        className={cn(
          'absolute top-0 left-0 origin-top-left rounded-xl bg-board shadow-overlay',
          animating && 'transition-transform duration-[260ms] ease-out',
        )}
        style={{
          width: size.width,
          height: size.height,
          transform: `translate3d(${view.x}px, ${view.y}px, 0) scale(${view.scale})`,
        }}
      >
        <Grid layout={layout} />
        <MergedSurface path={mergedSurface} width={size.width} height={size.height} />

        {tiles.map((t) => {
          const key = cellKey(t.row, t.column)
          if (isMerged(t)) {
            return (
              <Positioned key={key} row={t.row} col={t.column}>
                <Tile
                  bare
                  letter={t.letter}
                  score={t.isJoker ? undefined : t.score}
                  isJoker={t.isJoker}
                />
              </Positioned>
            )
          }
          const order = flipOrder.get(key)
          // Tiles of the incoming move hide while their 3D twins fly in. Once
          // those landed they show at once, right under the 3D tiles, and the
          // canvas fades out on top; a crossfade would dip in between.
          const hidden = order !== undefined && flying
          const props = {
            letter: t.letter,
            score: t.isJoker ? undefined : t.score,
            isJoker: t.isJoker,
            className: cn(
              t.turnNumber === lastTurn &&
                !hidden &&
                'animate-glow ring-[0.05em] ring-primary-ink/70',
              hidden && 'opacity-0',
            ),
          }
          return (
            <Positioned key={key} row={t.row} col={t.column}>
              {order === undefined || in3D ? (
                <Tile {...props} />
              ) : (
                <FlipTile {...props} skin={flip?.skin} delay={order * FLIP_STAGGER} />
              )}
            </Positioned>
          )
        })}

        {targetPos && (
          <Positioned row={targetPos[0] ?? 0} col={targetPos[1] ?? 0}>
            <div className="size-full rounded-[6px] bg-primary/25 ring-2 ring-primary-ink" />
          </Positioned>
        )}

        {draft.map((d) => {
          const source: DragSource = { kind: 'board', key: d.key }
          return (
            // Keyed by the rack tile, not the cell: a tile moved to another
            // cell keeps its element and does not pop in again.
            <Positioned key={`rack-${d.rack}`} row={d.row} col={d.col}>
              <div
                {...bind(source, d.tile)}
                data-draggable
                className={cn(
                  'flex size-full cursor-grab touch-none',
                  isDragged(drag, source) && 'opacity-30',
                )}
              >
                <Tile
                  letter={d.tile.isJoker ? (d.letter ?? '?') : d.tile.letter}
                  score={d.tile.isJoker ? undefined : d.tile.score}
                  isJoker={d.tile.isJoker}
                  className="animate-pop ring-[0.06em] ring-primary-ink"
                />
              </div>
            </Positioned>
          )
        })}
      </div>

      {badgeAt && badge && (
        <ScoreBadge
          container={container}
          view={view}
          animating={animating}
          row={badgeAt.row}
          col={badgeAt.col}
        >
          {badge}
        </ScoreBadge>
      )}

      {burst && (
        <Suspense fallback={null}>
          <PlaceBurst3D
            key={flip.turn}
            tiles={flipTiles.map((t) => ({
              id: cellKey(t.row, t.column),
              row: t.row,
              col: t.column,
              letter: t.letter,
              score: t.isJoker ? undefined : t.score,
            }))}
            skin={flip.skin}
            view={viewRef}
            onLanded={() => setLanded(flip.turn)}
            onDone={() => setGone(flip.turn)}
          />
        </Suspense>
      )}
    </div>
  )
}
