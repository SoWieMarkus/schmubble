import { useTranslation } from 'react-i18next'

import { useMe } from '@/api/hooks'
import type { Placement, Tile } from '@/api/types'
import { BINGO_TILES, SIX_SEVEN } from '@/lib/games'

import { BingoOverlay } from './Bingo'
import { SixSevenOverlay } from './SixSeven'

/** A move just played in a level or a daily challenge. */
export interface PuzzleMove {
  /** Changes for every move, restarts the animation. */
  at: number
  placements: Placement[]
  score: number
}

/**
 * The bingo and 67 celebrations of a one move puzzle, like in a game: a 67
 * wins over a bingo. A puzzle is a single move, so 67 means the move scored 67.
 */
export function PuzzleBurst({
  move,
  rack,
  onDone,
}: {
  move: PuzzleMove | null
  rack: Tile[]
  onDone: () => void
}) {
  const { t } = useTranslation()
  const me = useMe()
  if (!move) return null
  if (move.score === SIX_SEVEN)
    return <SixSevenOverlay key={move.at} detail={t('game.sixSevenMoveYou')} onDone={onDone} />
  if (move.placements.length !== BINGO_TILES) return null
  const tiles = move.placements.map((p) => ({
    ...p,
    // Placements carry no points: those of a rack tile with the same letter, a joker has none.
    score: p.isJoker ? 0 : (rack.find((x) => !x.isJoker && x.letter === p.letter)?.score ?? 0),
  }))
  return (
    <BingoOverlay
      key={move.at}
      show={{ id: move.at, tiles, skin: me.data?.skin, by: null }}
      onDone={onDone}
    />
  )
}
