import { type Dispatch, useCallback, useEffect, useMemo, useRef, useState } from 'react'

import type { Placement, Tile } from '@/api/types'

import type { DraftTile } from './Board'

import type { Draft, DraftAction } from './draft'
import { CELL, type Layout, boardSize, cellAt, cellCenter, cellKey, parseKey } from './geometry'
import { rackIndexAt } from './rackIndex'
import { FOCUS_ZOOM, usePanZoom } from './usePanZoom'
import { type DragSource, type DropTarget, useTileDrag } from './useTileDrag'

/** Below this cell size on screen, placing a tile zooms in automatically. */
const AUTO_ZOOM_BELOW = 36
/** Distance from the board edge where a dragged tile scrolls the board. */
const EDGE = 36

export function vibrate() {
  try {
    navigator.vibrate(8)
  } catch {
    // Not supported, never mind.
  }
}

/** The tiles of the draft on the board and the placements they make. */
export function useDraftTiles(draft: Draft, rack: Tile[]) {
  const draftTiles: DraftTile[] = useMemo(
    () =>
      Object.entries(draft.placed).flatMap(([key, p]) => {
        const tile = rack[p.rack]
        if (!tile) return []
        const { row, col } = parseKey(key)
        return [{ key, row, col, rack: p.rack, tile, letter: p.letter }]
      }),
    [draft.placed, rack],
  )
  const placements: Placement[] = draftTiles.map((d) => ({
    row: d.row,
    column: d.col,
    letter: d.tile.isJoker ? (d.letter ?? '') : d.tile.letter,
    isJoker: d.tile.isJoker,
  }))
  const jokersOpen = draftTiles.some((d) => d.tile.isJoker && !d.letter)
  return { draftTiles, placements, jokersOpen }
}

interface Options {
  layout: Layout
  /** Keys of the cells that hold tiles already. */
  occupied: Set<string>
  rack: Tile[]
  draft: Draft
  dispatch: Dispatch<DraftAction>
}

/**
 * Everything that puts a move together on the board: pan and zoom, placing
 * tiles by tap or drag, scrolling the board while a tile is held near its
 * edge, and the joker letter that is still to be chosen. Used by games and
 * single player levels alike.
 */
export function useMoveBuilder({ layout, occupied, rack, draft, dispatch }: Options) {
  const size = boardSize(layout)
  const container = useRef<HTMLDivElement | null>(null)
  const rackRef = useRef<HTMLDivElement | null>(null)
  const [jokerKey, setJokerKey] = useState<string | null>(null)

  // The tap handler of the board needs place(), which needs the viewport.
  const placeRef = useRef<(rack: number, cell: { row: number; col: number }) => void>(
    () => undefined,
  )
  const onBoardTap = useCallback(
    (point: { x: number; y: number }) => {
      const cell = cellAt(layout, point.x, point.y)
      if (!cell || draft.selected === null) return
      const key = cellKey(cell.row, cell.col)
      if (occupied.has(key) || draft.placed[key]) return
      placeRef.current(draft.selected, cell)
    },
    [layout, draft.selected, draft.placed, occupied],
  )
  // A pinch cancels a tile drag. The drag is created below, hence the ref.
  const cancelDrag = useRef<() => void>(() => undefined)
  const onPinchStart = useCallback(() => cancelDrag.current(), [])
  const pz = usePanZoom(container, {
    width: size.width,
    height: size.height,
    onTap: onBoardTap,
    onPinchStart,
  })
  const { fit, view, focus, nudge, toBoard } = pz

  const place = useCallback(
    (index: number, cell: { row: number; col: number }) => {
      const key = cellKey(cell.row, cell.col)
      dispatch({ type: 'place', rack: index, key })
      vibrate()
      if (rack[index]?.isJoker) setJokerKey(key)
      // Small boards on phones zoom in to where the word grows.
      if (CELL * fit < AUTO_ZOOM_BELOW && view.scale < fit * 1.2) {
        focus(cellCenter(cell.row, cell.col), FOCUS_ZOOM)
      }
    },
    [dispatch, rack, fit, view.scale, focus],
  )
  useEffect(() => {
    placeRef.current = place
  }, [place])

  const resolve = useCallback(
    (x: number, y: number, source: DragSource): DropTarget => {
      const rackEl = rackRef.current
      if (rackEl) {
        const r = rackEl.getBoundingClientRect()
        if (y >= r.top - 24 && y <= r.bottom + 24 && x >= r.left && x <= r.right) {
          const dragged = source.kind === 'rack' ? source.rack : null
          return { kind: 'rack', index: rackIndexAt(rackEl, x, dragged) }
        }
      }
      const boardEl = container.current
      if (!boardEl) return null
      const r = boardEl.getBoundingClientRect()
      if (x < r.left || x > r.right || y < r.top || y > r.bottom) return null
      const p = toBoard(x, y)
      const cell = cellAt(layout, p.x, p.y)
      if (!cell) return null
      const key = cellKey(cell.row, cell.col)
      if (occupied.has(key)) return null
      if (draft.placed[key] && !(source.kind === 'board' && source.key === key)) return null
      return { kind: 'cell', key }
    },
    [layout, occupied, draft.placed, toBoard],
  )

  const onDrop = useCallback(
    (source: DragSource, target: DropTarget) => {
      if (!target) return
      if (source.kind === 'rack') {
        if (target.kind === 'cell') place(source.rack, parseKey(target.key))
        else dispatch({ type: 'reorder', rack: source.rack, index: target.index })
        return
      }
      if (target.kind === 'cell') {
        dispatch({ type: 'move', from: source.key, to: target.key })
        vibrate()
      } else {
        dispatch({ type: 'return', key: source.key, index: target.index })
      }
    },
    [place, dispatch],
  )

  const onTileTap = useCallback(
    (source: DragSource) => {
      if (source.kind === 'board') dispatch({ type: 'return', key: source.key })
      else dispatch({ type: 'select', rack: draft.selected === source.rack ? null : source.rack })
    },
    [dispatch, draft.selected],
  )

  const { drag, bind, refresh, cancel } = useTileDrag({ resolve, onDrop, onTap: onTileTap })
  useEffect(() => {
    cancelDrag.current = cancel
  }, [cancel])

  // Holding a tile near the edge of the board scrolls the board.
  const dragPoint = useRef<{ x: number; y: number } | null>(null)
  useEffect(() => {
    dragPoint.current = drag ? { x: drag.x, y: drag.y } : null
  }, [drag])
  const dragging = drag !== null
  useEffect(() => {
    if (!dragging) return undefined
    const id = setInterval(() => {
      const p = dragPoint.current
      const el = container.current
      if (!p || !el) return
      const r = el.getBoundingClientRect()
      if (p.x < r.left || p.x > r.right || p.y < r.top || p.y > r.bottom) return
      const dx = p.x < r.left + EDGE ? 7 : p.x > r.right - EDGE ? -7 : 0
      const dy = p.y < r.top + EDGE ? 7 : p.y > r.bottom - EDGE ? -7 : 0
      if (dx !== 0 || dy !== 0) {
        nudge(dx, dy)
        refresh()
      }
    }, 16)
    return () => clearInterval(id)
  }, [dragging, nudge, refresh])

  return { container, rackRef, pz, drag, bind, jokerKey, setJokerKey }
}
