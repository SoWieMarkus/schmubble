import {
  type PointerEvent as ReactPointerEvent,
  type RefObject,
  useCallback,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from 'react'

import { CELL } from './geometry'
import { lockSelection } from './gestureGuards'

export interface View {
  x: number
  y: number
  scale: number
}

interface Options {
  /** Size of the board in board units. */
  width: number
  height: number
  /** Called for a short tap that was no gesture, with the point in board units. */
  onTap: (point: { x: number; y: number }) => void
  /** Called when a second finger turns a touch into a pinch. */
  onPinchStart?: () => void
}

/**
 * The width of a cell on screen when zoomed in, like in the app. That is the
 * only zoom besides the whole board: double tap, pinch, the wheel and the
 * automatic zoom when placing a tile all switch between these two levels,
 * there is nothing in between. A board that already shows its cells about
 * that large still zooms in a little.
 */
export const ZOOMED_CELL = 40
/** The least zoom in, relative to the whole board. */
const MIN_ZOOM_IN = 1.25
/** Spreading or closing the fingers by this factor switches the level. */
const PINCH_STEP = 1.15
/** Wheel events within this time count as one step. */
const WHEEL_LOCK_MS = 350

const TAP_SLOP = 8
const TAP_TIME = 300
const DOUBLE_TAP_TIME = 300
const ANIMATION_MS = 260

type Gesture =
  | { kind: 'none' }
  | { kind: 'pan'; startX: number; startY: number; view: View; moved: boolean; time: number }
  | { kind: 'pinch'; distance: number; midX: number; midY: number; view: View; switched: boolean }

/**
 * Pan and zoom for the board with two levels, the whole board and
 * ZOOMED_CELL wide cells. Pinch, wheel and double tap switch between them; one finger,
 * two fingers or a mouse drag pan. The view never leaves the board.
 */
export function usePanZoom(
  container: RefObject<HTMLDivElement | null>,
  { width, height, onTap, onPinchStart }: Options,
) {
  const [size, setSize] = useState({ w: 0, h: 0 })
  const [view, setViewState] = useState<View>({ x: 0, y: 0, scale: 1 })
  const [animating, setAnimating] = useState(false)
  const viewRef = useRef(view)
  const pointers = useRef(new Map<number, { x: number; y: number }>())
  const gesture = useRef<Gesture>({ kind: 'none' })
  const lastTap = useRef<{ time: number; x: number; y: number } | null>(null)
  /** Lets the page select text again once no pointer is down. */
  const unlockSelection = useRef<(() => void) | null>(null)
  const animationTimer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined)
  const onTapRef = useRef(onTap)
  const onPinchStartRef = useRef(onPinchStart)
  useEffect(() => {
    onTapRef.current = onTap
    onPinchStartRef.current = onPinchStart
  }, [onTap, onPinchStart])

  const fit = size.w > 0 && size.h > 0 ? Math.min(size.w / width, size.h / height) : 1
  const zoomed = Math.max(ZOOMED_CELL / CELL, fit * MIN_ZOOM_IN)

  const clamp = useCallback(
    (v: View): View => {
      // Snap to one of the two levels.
      const scale = v.scale > (fit + zoomed) / 2 ? zoomed : fit
      const w = width * scale
      const h = height * scale
      const x = w <= size.w ? (size.w - w) / 2 : Math.min(0, Math.max(size.w - w, v.x))
      const y = h <= size.h ? (size.h - h) / 2 : Math.min(0, Math.max(size.h - h, v.y))
      return { x, y, scale }
    },
    [fit, zoomed, width, height, size.w, size.h],
  )

  const setView = useCallback(
    (v: View, animate = false) => {
      const next = clamp(v)
      viewRef.current = next
      setViewState(next)
      clearTimeout(animationTimer.current)
      setAnimating(animate)
      if (animate) animationTimer.current = setTimeout(() => setAnimating(false), ANIMATION_MS)
    },
    [clamp],
  )

  // Track the container size and keep the view valid when it changes.
  useLayoutEffect(() => {
    const el = container.current
    if (!el) return undefined
    const observer = new ResizeObserver(([entry]) => {
      if (!entry) return
      setSize({ w: entry.contentRect.width, h: entry.contentRect.height })
    })
    observer.observe(el)
    return () => observer.disconnect()
  }, [container])

  const fitted = useRef(false)
  useLayoutEffect(() => {
    if (size.w === 0) return
    const v = fitted.current ? viewRef.current : { x: 0, y: 0, scale: fit }
    fitted.current = true
    const next = clamp(v)
    viewRef.current = next
    setViewState(next)
  }, [size.w, fit, clamp])

  /** Converts a point on screen into board units. */
  const toBoard = useCallback(
    (clientX: number, clientY: number) => {
      const rect = container.current?.getBoundingClientRect()
      const v = viewRef.current
      if (!rect) return { x: -1, y: -1 }
      return { x: (clientX - rect.left - v.x) / v.scale, y: (clientY - rect.top - v.y) / v.scale }
    },
    [container],
  )

  /** Zooms in so that a board point is centered, animated. */
  const focus = useCallback(
    (point: { x: number; y: number }) => {
      const scale = zoomed
      setView({ x: size.w / 2 - point.x * scale, y: size.h / 2 - point.y * scale, scale }, true)
    },
    [zoomed, size.w, size.h, setView],
  )

  const showAll = useCallback(() => setView({ x: 0, y: 0, scale: fit }, true), [fit, setView])

  const zoomedIn = useCallback(() => viewRef.current.scale > fit * 1.08, [fit])

  /** Zooms in keeping the board point under (px, py) in place. */
  const zoomInAt = useCallback(
    (px: number, py: number) => {
      const v = viewRef.current
      const scale = zoomed
      const bx = (px - v.x) / v.scale
      const by = (py - v.y) / v.scale
      setView({ x: px - bx * scale, y: py - by * scale, scale }, true)
    },
    [zoomed, setView],
  )

  // Wheel zoom needs a non-passive listener to stop the page from scrolling.
  // One turn of the wheel switches the level once.
  const wheelLock = useRef(0)
  useEffect(() => {
    const el = container.current
    if (!el) return undefined
    const onWheel = (e: WheelEvent) => {
      e.preventDefault()
      const now = Date.now()
      if (now - wheelLock.current < WHEEL_LOCK_MS || e.deltaY === 0) return
      wheelLock.current = now
      const rect = el.getBoundingClientRect()
      if (e.deltaY < 0 && !zoomedIn()) zoomInAt(e.clientX - rect.left, e.clientY - rect.top)
      else if (e.deltaY > 0 && zoomedIn()) showAll()
    }
    el.addEventListener('wheel', onWheel, { passive: false })
    return () => el.removeEventListener('wheel', onWheel)
  }, [container, zoomedIn, zoomInAt, showAll])

  const local = (e: { clientX: number; clientY: number }) => {
    const rect = container.current?.getBoundingClientRect()
    return { x: e.clientX - (rect?.left ?? 0), y: e.clientY - (rect?.top ?? 0) }
  }

  const startPinch = () => {
    const [a, b] = [...pointers.current.values()]
    if (!a || !b) return
    gesture.current = {
      kind: 'pinch',
      distance: Math.hypot(a.x - b.x, a.y - b.y),
      midX: (a.x + b.x) / 2,
      midY: (a.y + b.y) / 2,
      view: viewRef.current,
      switched: false,
    }
  }

  const startPan = (x: number, y: number, moved: boolean) => {
    gesture.current = {
      kind: 'pan',
      startX: x,
      startY: y,
      view: viewRef.current,
      moved,
      time: Date.now(),
    }
  }

  const onPointerDown = (e: ReactPointerEvent<HTMLDivElement>) => {
    if (e.pointerType === 'mouse' && e.button !== 0) return
    // Presses on tiles belong to the tile drag. They still count as a finger
    // for pinching, but they never pan the board.
    const onTile = e.target instanceof Element && e.target.closest('[data-draggable]') !== null
    if (!onTile) e.currentTarget.setPointerCapture(e.pointerId)
    const p = local(e)
    unlockSelection.current ??= lockSelection()
    pointers.current.set(e.pointerId, p)
    setAnimating(false)
    if (pointers.current.size === 2) {
      startPinch()
      onPinchStartRef.current?.()
    } else if (pointers.current.size === 1) {
      if (onTile) gesture.current = { kind: 'none' }
      else startPan(p.x, p.y, false)
    }
  }

  const onPointerMove = (e: ReactPointerEvent<HTMLDivElement>) => {
    if (!pointers.current.has(e.pointerId)) return
    const p = local(e)
    pointers.current.set(e.pointerId, p)
    const g = gesture.current
    if (g.kind === 'pinch') {
      const [a, b] = [...pointers.current.values()]
      if (!a || !b) return
      // After a switch the fingers only finish the gesture.
      if (g.switched) return
      const ratio = Math.hypot(a.x - b.x, a.y - b.y) / g.distance
      const midX = (a.x + b.x) / 2
      const midY = (a.y + b.y) / 2
      if (ratio > PINCH_STEP && !zoomedIn()) {
        g.switched = true
        zoomInAt(g.midX, g.midY)
      } else if (ratio < 1 / PINCH_STEP && zoomedIn()) {
        g.switched = true
        showAll()
      } else {
        // Two fingers that neither spread nor close pan the board.
        setView({ ...g.view, x: g.view.x + midX - g.midX, y: g.view.y + midY - g.midY })
      }
    } else if (g.kind === 'pan') {
      const dx = p.x - g.startX
      const dy = p.y - g.startY
      if (!g.moved && Math.hypot(dx, dy) < TAP_SLOP) return
      g.moved = true
      setView({ ...g.view, x: g.view.x + dx, y: g.view.y + dy })
    }
  }

  const onPointerUp = (e: ReactPointerEvent<HTMLDivElement>) => {
    if (!pointers.current.has(e.pointerId)) return
    const g = gesture.current
    const p = local(e)
    pointers.current.delete(e.pointerId)
    if (pointers.current.size === 0) {
      unlockSelection.current?.()
      unlockSelection.current = null
    }

    if (g.kind === 'pinch') {
      // One finger stays down: continue as a pan without a tap at the end.
      const rest = [...pointers.current.values()][0]
      if (rest) startPan(rest.x, rest.y, true)
      else gesture.current = { kind: 'none' }
      return
    }
    gesture.current = { kind: 'none' }
    if (g.kind !== 'pan' || g.moved || Date.now() - g.time > TAP_TIME || e.type === 'pointercancel')
      return

    const now = Date.now()
    const last = lastTap.current
    if (last && now - last.time < DOUBLE_TAP_TIME && Math.hypot(p.x - last.x, p.y - last.y) < 30) {
      lastTap.current = null
      if (zoomedIn()) showAll()
      else zoomInAt(p.x, p.y)
      return
    }
    lastTap.current = { time: now, x: p.x, y: p.y }
    const v = viewRef.current
    onTapRef.current({ x: (p.x - v.x) / v.scale, y: (p.y - v.y) / v.scale })
  }

  return {
    view,
    fit,
    animating,
    toBoard,
    focus,
    showAll,
    zoomed,
    size,
    handlers: {
      onPointerDown,
      onPointerMove,
      onPointerUp,
      onPointerCancel: onPointerUp,
    },
  }
}
