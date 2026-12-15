import { fireEvent, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { beforeAll, describe, expect, it, vi } from 'vitest'

import type { DailyChallenge, DailyRanking } from '@/api/types'
import i18n from '@/i18n'

import { DailyResults, type ShownMove } from './DailyResults'

const user = (id: number, name: string) => ({
  id,
  username: name,
  displayName: name,
  avatar: 'default',
  skin: 'default',
})

const tile = { row: 7, column: 7, letter: 'A', score: 1, isJoker: false }

const row = (rank: number, id: number, name: string, word: string, score: number) =>
  ({
    rank,
    user: user(id, name),
    score,
    words: [word],
    placements: [tile],
    achievedAt: '',
    me: id === 1,
  }) satisfies DailyRanking

const challenge: DailyChallenge = {
  language: 'de',
  date: '2026-12-01',
  board: { width: 1, height: 1, layout: ['S'], tiles: [] },
  rack: [],
  revealed: true,
  players: 120,
  solution: { score: 64, words: ['quarz'], placements: [tile] },
  best: { score: 38, attempts: 2, placements: [tile], achievedAt: '' },
  result: { rank: 3, betterThan: 87 },
}

const anna = row(1, 2, 'Anna', 'zaren', 64)
const mine = row(2, 1, 'Me', 'regien', 38)
const ranking = [anna, mine, row(3, 3, 'Ben', 'regen', 21)]

function show(c: DailyChallenge, r: DailyRanking[] | undefined) {
  const onSelect = vi.fn<(move: ShownMove) => void>()
  render(
    <MemoryRouter>
      <DailyResults
        challenge={c}
        ranking={r}
        me={user(1, 'Me')}
        selected="best"
        onSelect={onSelect}
      />
    </MemoryRouter>,
  )
  return onSelect
}

describe('DailyResults', () => {
  beforeAll(() => i18n.changeLanguage('en'))

  it('lists the best move, mine and then my friends with their words', () => {
    show(challenge, ranking)
    const rows = screen.getAllByRole('button').map((b) => b.textContent)
    expect(rows).toHaveLength(4)
    expect(rows[0]).toContain('QUARZ')
    expect(rows[1]).toContain('You')
    expect(rows[1]).toContain('REGIEN')
    expect(rows[2]).toContain('ZAREN')
    expect(rows[3]).toContain('REGEN')
    expect(screen.getByText('Rank 3 of 120 · Better than 87 % of players')).toBeInTheDocument()
    // Only Anna found the best move.
    expect(screen.getAllByLabelText('Best possible move')).toHaveLength(1)
  })

  it('praises the best move instead of a rank', () => {
    const top = {
      ...challenge,
      best: { score: 64, attempts: 1, placements: [tile], achievedAt: '' },
    }
    // Everybody found it, so nobody is worse.
    show({ ...top, result: { rank: 1, betterThan: 0, foundBest: 100 } }, ranking)
    expect(screen.getByText('Best move found! 100 % of all players found it.')).toBeInTheDocument()
    expect(screen.queryByText(/Rank|Better than/)).not.toBeInTheDocument()
  })

  it('praises the only player without a percentage', () => {
    const top = {
      ...challenge,
      best: { score: 64, attempts: 1, placements: [tile], achievedAt: '' },
    }
    show({ ...top, players: 1, result: { rank: 1, betterThan: 100 } }, ranking)
    expect(screen.getByText('Best move found!')).toBeInTheDocument()
  })

  it('never says better than 0 %', () => {
    show({ ...challenge, players: 4, result: { rank: 4, betterThan: 0 } }, ranking)
    expect(screen.getByText('Rank 4 of 4')).toBeInTheDocument()
  })

  it('shows the move of a tapped row', () => {
    const onSelect = show(challenge, ranking)
    fireEvent.click(screen.getByRole('button', { name: /ZAREN/ }))
    expect(onSelect).toHaveBeenCalledWith(2)
    fireEvent.click(screen.getByRole('button', { name: /REGIEN/ }))
    expect(onSelect).toHaveBeenCalledWith(1)
    expect(screen.getByRole('button', { name: /QUARZ/ })).toHaveAttribute('aria-pressed', 'true')
  })

  it('has nothing to show for me when I did not play', () => {
    show({ ...challenge, best: undefined, result: undefined }, [anna])
    expect(screen.getByRole('button', { name: /Not played/ })).toBeDisabled()
    expect(screen.getByText('120 players')).toBeInTheDocument()
  })

  it('points to the friends page when no friend played', () => {
    show(challenge, [mine])
    expect(screen.getByRole('link', { name: 'Find friends' })).toHaveAttribute('href', '/friends')
  })
})
