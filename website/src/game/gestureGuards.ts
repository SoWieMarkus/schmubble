import { useEffect } from 'react'

let locks = 0
let previous = { userSelect: '', webkitUserSelect: '' }

function preventSelect(e: Event) {
  e.preventDefault()
}

/**
 * Keeps the browser from selecting text while a tile is dragged or the board
 * is panned: the pointer leaves the select-none board and passes over the
 * header and the scores. Returns the unlock function. Locks are counted, so a
 * drag and a pan at the same time do not undo each other.
 */
export function lockSelection(): () => void {
  if (locks === 0) {
    const style = document.documentElement.style
    previous = { userSelect: style.userSelect, webkitUserSelect: style.webkitUserSelect }
    style.userSelect = 'none'
    style.webkitUserSelect = 'none'
    document.addEventListener('selectstart', preventSelect)
    window.getSelection()?.removeAllRanges()
  }
  locks++
  let released = false
  return () => {
    if (released) return
    released = true
    locks--
    if (locks > 0) return
    const style = document.documentElement.style
    style.userSelect = previous.userSelect
    style.webkitUserSelect = previous.webkitUserSelect
    document.removeEventListener('selectstart', preventSelect)
  }
}

/** Touches on these take part in tile drags or board gestures. */
const GESTURE_TARGET = '[data-draggable], [data-gesture-surface]'

/** Viewport of the game pages: the board zooms, the page never does. */
const GAME_VIEWPORT =
  'width=device-width, initial-scale=1, maximum-scale=1, user-scalable=no, viewport-fit=cover'

function preventGesture(e: Event) {
  e.preventDefault()
}

/**
 * For the game pages: the board and the tiles take every touch. The page must
 * not bounce, reload, go back or zoom. iOS Safari only stops its swipe from
 * the left edge when touchstart is prevented, and Chrome reads
 * overscroll-behavior from the root element. Tile and board taps run on
 * pointer events, so they still work without the click a prevented touch
 * would fire.
 *
 * A page zoomed by a pinch next to the board is hard to undo, since the board
 * then fills the screen and takes the pinch itself. Chrome honours
 * user-scalable=no, Safari ignores it but lets its gesture events be
 * prevented. Other pages keep their zoom.
 */
export function useGameGestureGuards() {
  useEffect(() => {
    const root = document.documentElement.style
    const body = document.body.style
    const viewport = document.querySelector<HTMLMetaElement>('meta[name="viewport"]')
    const prev = {
      root: root.overscrollBehavior,
      body: body.overscrollBehavior,
      touchAction: root.touchAction,
      viewport: viewport?.content,
    }
    root.overscrollBehavior = 'none'
    body.overscrollBehavior = 'none'
    // No double tap zoom on the page.
    root.touchAction = 'manipulation'
    if (viewport) viewport.content = GAME_VIEWPORT

    const onTouchStart = (e: TouchEvent) => {
      if (e.target instanceof Element && e.target.closest(GESTURE_TARGET)) e.preventDefault()
    }
    document.addEventListener('touchstart', onTouchStart, { passive: false })
    document.addEventListener('gesturestart', preventGesture, { passive: false })
    document.addEventListener('gesturechange', preventGesture, { passive: false })

    return () => {
      root.overscrollBehavior = prev.root
      body.overscrollBehavior = prev.body
      root.touchAction = prev.touchAction
      if (viewport && prev.viewport !== undefined) viewport.content = prev.viewport
      document.removeEventListener('touchstart', onTouchStart)
      document.removeEventListener('gesturestart', preventGesture)
      document.removeEventListener('gesturechange', preventGesture)
    }
  }, [])
}
