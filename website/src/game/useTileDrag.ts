import {
  type PointerEvent as ReactPointerEvent,
  useCallback,
  useEffect,
  useRef,
  useState,
} from 'react'

import type { Tile } from '@/api/types'

import { lockSelection } from './gestureGuards'

/** Where a dragged tile comes from. */
export type DragSource = { kind: 'rack'; rack: number } | { kind: 'board'; key: string }

/** Where a dragged tile would land. */
export type DropTarget = { kind: 'cell'; key: string } | { kind: 'rack'; index: number } | null

export interface DragState {
  source: DragSource
  tile: Tile
  /** Point the tile hovers at, in client coordinates. */
  x: number
  y: number
  touch: boolean
  target: DropTarget
}

interface Options {
  /** Finds the drop target under a client point. */
  resolve: (x: number, y: number, source: DragSource) => DropTarget
  onDrop: (source: DragSource, target: DropTarget) => void
  /** A press without movement. */
  onTap: (source: DragSource) => void
}

/** Movement before a press becomes a drag. */
const SLOP = { mouse: 4, touch: 6 }
/** On touch the tile floats a little above the finger so it stays visible. */
const TOUCH_LIFT = 28

/** The point a dragged tile hovers at: slightly above the finger on touch screens. */
function point(e: { clientX: number; clientY: number }, touch: boolean) {
  return { x: e.clientX, y: touch ? e.clientY - TOUCH_LIFT : e.clientY }
}

interface Pending {
  pointerId: number
  source: DragSource
  tile: Tile
  startX: number
  startY: number
  touch: boolean
  dragging: boolean
  /** Ends the press: lets the page select text again and stops listening. */
  release: () => void
}

/**
 * Drag and drop for tiles with pointer events, so mouse, pen and touch work
 * the same way. Each tile gets a pointerdown handler from bind() and captures
 * its press; the rest of the press is followed on the window. So a drag ends
 * even when its tile goes away meanwhile, as when a move of somebody else
 * takes the draft back: the tile would otherwise hang in the air.
 * Events still bubble to the board, which uses them to start a pinch when a
 * second finger comes down, and then cancels the drag.
 */
export function useTileDrag({ resolve, onDrop, onTap }: Options) {
  const [drag, setDrag] = useState<DragState | null>(null)
  const pending = useRef<Pending | null>(null)
  const latest = useRef({ resolve, onDrop, onTap })
  useEffect(() => {
    latest.current = { resolve, onDrop, onTap }
  })

  /** Drops a press or drag without placing the tile, when a pinch starts or the game moves on. */
  const cancel = useCallback(() => {
    pending.current?.release()
    pending.current = null
    setDrag(null)
  }, [])

  // A press still going when the page leaves.
  useEffect(() => cancel, [cancel])

  const bind = useCallback(
    (source: DragSource, tile: Tile) => ({
      onPointerDown: (e: ReactPointerEvent<HTMLElement>) => {
        if (e.pointerType === 'mouse' && e.button !== 0) return
        // A second finger belongs to a pinch of the board, not to a drag.
        if (pending.current) return
        // Without this a mouse drag selects the text it passes over.
        if (e.pointerType === 'mouse') e.preventDefault()
        e.currentTarget.setPointerCapture(e.pointerId)
        const pointerId = e.pointerId

        const onMove = (ev: PointerEvent) => {
          const p = pending.current
          if (!p || p.pointerId !== ev.pointerId) return
          if (!p.dragging) {
            const slop = p.touch ? SLOP.touch : SLOP.mouse
            if (Math.hypot(ev.clientX - p.startX, ev.clientY - p.startY) < slop) return
            p.dragging = true
          }
          const at = point(ev, p.touch)
          setDrag({
            source: p.source,
            tile: p.tile,
            ...at,
            touch: p.touch,
            target: latest.current.resolve(at.x, at.y, p.source),
          })
        }
        const onUp = (ev: PointerEvent) => {
          const p = pending.current
          if (!p || p.pointerId !== ev.pointerId) return
          pending.current = null
          p.release()
          setDrag(null)
          if (p.dragging) {
            const at = point(ev, p.touch)
            latest.current.onDrop(p.source, latest.current.resolve(at.x, at.y, p.source))
          } else {
            latest.current.onTap(p.source)
          }
        }
        const onCancel = (ev: PointerEvent) => {
          if (pending.current?.pointerId !== ev.pointerId) return
          cancel()
        }
        window.addEventListener('pointermove', onMove)
        window.addEventListener('pointerup', onUp)
        window.addEventListener('pointercancel', onCancel)
        const unlock = lockSelection()

        pending.current = {
          pointerId,
          source,
          tile,
          startX: e.clientX,
          startY: e.clientY,
          touch: e.pointerType !== 'mouse',
          dragging: false,
          release: () => {
            unlock()
            window.removeEventListener('pointermove', onMove)
            window.removeEventListener('pointerup', onUp)
            window.removeEventListener('pointercancel', onCancel)
          },
        }
      },
    }),
    [cancel],
  )

  return { drag, bind, cancel }
}

/** True when source is the tile currently being dragged. */
export function isDragged(drag: DragState | null, source: DragSource): boolean {
  if (!drag) return false
  if (drag.source.kind === 'rack' && source.kind === 'rack') return drag.source.rack === source.rack
  if (drag.source.kind === 'board' && source.kind === 'board') return drag.source.key === source.key
  return false
}
