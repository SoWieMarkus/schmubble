import type { GameSummary, Move, Player } from '@/api/types'

import { groupOf, isSixSeven, outcomeOf, seatedPlayers, showsPresence, withPresence } from './games'

function player(id: number, extra: Partial<Player> = {}): Player {
  return {
    id,
    seat: id,
    active: true,
    inviteStatus: 'accepted',
    score: 0,
    finalAdjustment: 0,
    rackCount: 7,
    won: false,
    skin: 'default',
    ...extra,
  }
}

function game(extra: Partial<GameSummary>): GameSummary {
  return {
    id: 1,
    language: 'de',
    state: 'in_progress',
    version: 1,
    createdAt: '2026-11-13T12:00:00Z',
    updatedAt: '2026-11-13T12:00:00Z',
    players: [player(1), player(2)],
    mode: 'classic',
    myPlayerId: 1,
    assists: { moveRating: false, noMove: false },
    ...extra,
  }
}

describe('groupOf', () => {
  it('sorts running games by whose turn it is', () => {
    expect(groupOf(game({ currentPlayerId: 1 }))).toBe('yourTurn')
    expect(groupOf(game({ currentPlayerId: 2 }))).toBe('theirTurn')
  })

  it('tells open invitations from games waiting for others', () => {
    const invited = game({
      state: 'waiting_for_players',
      players: [player(1, { inviteStatus: 'pending' }), player(2)],
    })
    expect(groupOf(invited)).toBe('invitation')
    expect(groupOf(game({ state: 'waiting_for_players' }))).toBe('waiting')
  })

  it('puts completed and abandoned games into finished', () => {
    expect(groupOf(game({ state: 'completed' }))).toBe('finished')
    expect(groupOf(game({ state: 'abandoned' }))).toBe('finished')
  })
})

describe('outcomeOf', () => {
  it('reports win, loss and draw from the viewer', () => {
    expect(
      outcomeOf(game({ state: 'completed', players: [player(1, { won: true }), player(2)] })),
    ).toBe('won')
    expect(
      outcomeOf(game({ state: 'completed', players: [player(1), player(2, { won: true })] })),
    ).toBe('lost')
    expect(
      outcomeOf(
        game({ state: 'completed', players: [player(1, { won: true }), player(2, { won: true })] }),
      ),
    ).toBe('draw')
  })

  it('has no outcome while running', () => {
    expect(outcomeOf(game({}))).toBeNull()
    expect(outcomeOf(game({ state: 'abandoned' }))).toBe('abandoned')
  })
})

it('leaves out players who declined', () => {
  const g = game({ players: [player(1), player(2, { inviteStatus: 'declined' }), player(3)] })
  expect(seatedPlayers(g).map((p) => p.id)).toEqual([1, 3])
})

function move(extra: Partial<Move> = {}): Move {
  return {
    createdAt: '2026-11-13T12:00:00Z',
    exchangedCount: 0,
    placements: [],
    playerId: 1,
    score: 10,
    timedOut: false,
    analyzable: false,
    turnNumber: 3,
    type: 'place',
    words: [],
    ...extra,
  }
}

describe('isSixSeven', () => {
  it('fires on a move worth exactly 67', () => {
    expect(isSixSeven({ lastMove: move({ score: 67 }), players: [player(1, { score: 80 })] })).toBe(
      true,
    )
  })

  it('fires when the mover reaches a total of exactly 67', () => {
    expect(isSixSeven({ lastMove: move({ score: 20 }), players: [player(1, { score: 67 })] })).toBe(
      true,
    )
  })

  it('ignores near misses and other players at 67', () => {
    const players = [player(1, { score: 68 }), player(2, { score: 67 })]
    expect(isSixSeven({ lastMove: move({ score: 66 }), players })).toBe(false)
    expect(isSixSeven({ lastMove: move({ score: 68 }), players })).toBe(false)
  })

  it('ignores moves that place no tiles', () => {
    expect(
      isSixSeven({
        lastMove: move({ type: 'pass', score: 0 }),
        players: [player(1, { score: 67 })],
      }),
    ).toBe(false)
    expect(isSixSeven({ lastMove: undefined, players: [player(1, { score: 67 })] })).toBe(false)
  })
})

describe('withPresence', () => {
  const anna = { id: 7, username: 'anna', displayName: 'Anna', avatar: 'a', skin: 'default' }
  const players = [player(1), player(2, { user: anna, online: false }), player(3, { bot: 'easy' })]

  it('sets the flag of the player of the user', () => {
    const patched = withPresence({ players }, 7, true)
    expect(patched.players[1]?.online).toBe(true)
    expect(patched.players[0]).toBe(players[0])
    expect(patched.players[2]).toBe(players[2])
  })

  it('keeps the game when nothing changes', () => {
    const g = { players }
    expect(withPresence(g, 7, false)).toBe(g)
    expect(withPresence(g, 99, true)).toBe(g)
  })
})

describe('showsPresence', () => {
  it('marks the other active players of open games only', () => {
    const running = game({})
    expect(showsPresence(running, player(1))).toBe(false)
    expect(showsPresence(running, player(2))).toBe(true)
    expect(showsPresence(running, player(2, { active: false }))).toBe(false)
    expect(showsPresence(running, player(2, { inviteStatus: 'declined' }))).toBe(false)
    expect(showsPresence(game({ state: 'completed' }), player(2))).toBe(false)
  })
})
