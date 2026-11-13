import { useState } from 'react'

import type { Game } from '@/api/types'
import { isBingo } from '@/lib/games'
import { canAnimate3D } from '@/lib/webgl'

export interface LandingFlip {
  turn: number
  skin: string | undefined
  /** WebGL tiles fly in; otherwise (or with reduced motion) the CSS flip. */
  in3D: boolean
}

/**
 * Another player's placed move that came in while the page was open, so its
 * tiles can land showing that player's skin. Moves already on the board when
 * the page opened stay quiet, so do your own moves (you just laid those
 * tiles), and a bingo is left to BingoBurst, which flips its own.
 */
export function useLandingFlip(game: Game): LandingFlip | null {
  const last = game.lastMove
  const [seen, setSeen] = useState(last?.turnNumber ?? -1)
  const [flip, setFlip] = useState<LandingFlip | null>(null)

  // A new move arrived: adjust the state during render, React re-renders at once.
  if (last && last.turnNumber > seen) {
    const { turnNumber, playerId } = last
    setSeen(turnNumber)
    setFlip(
      last.type === 'place' && !isBingo(last) && playerId !== game.myPlayerId
        ? {
            turn: turnNumber,
            skin: game.players.find((p) => p.id === playerId)?.skin,
            in3D: canAnimate3D(),
          }
        : null,
    )
  }
  return flip
}
