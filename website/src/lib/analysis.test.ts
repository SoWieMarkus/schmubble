import { describe, expect, it } from 'vitest'

import type { Move, MoveAnalysis } from '@/api/types'

import { summarize, tilesBefore } from './analysis'

function move(
  turnNumber: number,
  playerId: number,
  score: number,
  extra: Partial<Move> = {},
): Move {
  return {
    turnNumber,
    playerId,
    type: 'place',
    score,
    words: [],
    createdAt: '',
    placements: [{ row: 7, column: turnNumber, letter: 'A', score: 1, isJoker: false, turnNumber }],
    exchangedCount: 0,
    timedOut: false,
    analyzable: true,
    ...extra,
  }
}

const best = (score: number): MoveAnalysis => ({
  rack: [],
  best: { score, words: [], placements: [] },
})

describe('tilesBefore', () => {
  it('leaves out the move itself and later ones', () => {
    const moves = [move(0, 1, 5), move(1, 2, 5), move(2, 1, 5)]
    expect(tilesBefore(moves, 1).map((t) => t.turnNumber)).toEqual([0])
    expect(tilesBefore(moves, 0)).toEqual([])
  })
})

describe('summarize', () => {
  it('adds up every player and finds the biggest miss', () => {
    const moves = [
      move(0, 1, 10),
      move(1, 2, 20),
      move(2, 1, 5),
      move(3, 2, 0, { type: 'pass', placements: [] }),
    ]
    const analyses = [best(20), best(20), best(40), { rack: [] }]
    expect(summarize(moves, (turn) => analyses[turn])).toEqual([
      { playerId: 1, played: 15, possible: 60, percent: 25, missed: { turn: 2, points: 35 } },
      { playerId: 2, played: 20, possible: 20, percent: 100, missed: null },
    ])
  })

  it('leaves out moves without an analysis', () => {
    const moves = [
      move(0, 1, 10, { analyzable: false }),
      move(1, 1, 0, { type: 'exchange' }),
      move(2, 2, 7),
    ]
    expect(summarize(moves, (turn) => (turn === 1 ? { rack: [] } : undefined))).toEqual([
      { playerId: 1, played: 0, possible: 0, percent: null, missed: null },
    ])
  })
})
