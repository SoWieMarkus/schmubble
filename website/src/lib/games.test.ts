import type { GameSummary, Player } from '@/api/types'

import { groupOf, outcomeOf, seatedPlayers } from './games'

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
