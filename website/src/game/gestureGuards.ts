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

/**
 * For the game pages: the board and the tiles take every touch. The page must
 * not bounce, reload or go back. iOS Safari only stops its swipe from the
 * left edge when touchstart is prevented, and Chrome reads overscroll-behavior
 * from the root element. Tile and board taps run on pointer events, so they
 * still work without the click a prevented touch would fire.
 */
export function useGameGestureGuards() {
  useEffect(() => {
    const root = document.documentElement.style
    const body = document.body.style
    const prev = { root: root.overscrollBehavior, body: body.overscrollBehavior }
    root.overscrollBehavior = 'none'
    body.overscrollBehavior = 'none'

    const onTouchStart = (e: TouchEvent) => {
      if (e.target instanceof Element && e.target.closest(GESTURE_TARGET)) e.preventDefault()
    }
    document.addEventListener('touchstart', onTouchStart, { passive: false })

    return () => {
      root.overscrollBehavior = prev.root
      body.overscrollBehavior = prev.body
      document.removeEventListener('touchstart', onTouchStart)
    }
  }, [])
}
