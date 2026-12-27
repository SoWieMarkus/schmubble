import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { beforeAll, describe, expect, it } from 'vitest'

import type { DailyCard, DailyStreak, GameSummary, Player } from '@/api/types'
import { Scoreboard } from '@/game/Players'
import i18n from '@/i18n'

import { DailyTeaser } from './Daily'
import { GameCard } from './GameCard'

const player = (id: number, name: string, extra: Partial<Player> = {}): Player => ({
  id,
  seat: id,
  active: true,
  inviteStatus: 'accepted',
  score: 0,
  finalAdjustment: 0,
  rackCount: 7,
  won: false,
  skin: 'default',
  user: { id, username: name, displayName: name, avatar: 'default', skin: 'default' },
  ...extra,
})

const hours = (n: number) => new Date(Date.now() + n * 3600_000 + 60_000).toISOString()

const game = (extra: Partial<GameSummary> = {}): GameSummary => ({
  id: 7,
  language: 'de',
  state: 'in_progress',
  version: 1,
  createdAt: hours(-5),
  updatedAt: hours(-1),
  mode: 'classic',
  myPlayerId: 1,
  currentPlayerId: 1,
  assists: { moveRating: false, noMove: false },
  players: [player(1, 'Me', { score: 20 }), player(2, 'Anna', { score: 12 })],
  ...extra,
})

function show(g: GameSummary) {
  render(
    <QueryClientProvider client={new QueryClient()}>
      <MemoryRouter>
        <GameCard game={g} />
      </MemoryRouter>
    </QueryClientProvider>,
  )
}

beforeAll(() => i18n.changeLanguage('en'))

describe('GameCard', () => {
  it('warns when a game is about to be given up', () => {
    show(game({ forfeitAt: hours(5) }))
    expect(screen.getByText('Your turn · 5 h left')).toBeInTheDocument()
  })

  it('stays quiet while the deadline is far away', () => {
    show(game({ forfeitAt: hours(48), currentPlayerId: 2 }))
    expect(screen.getByText("Anna's turn")).toBeInTheDocument()
  })
})

describe('Scoreboard', () => {
  it('shows score, name and rack of everybody and who is on turn', () => {
    const declined = player(3, 'Ben', { inviteStatus: 'declined' })
    const g = game()
    const { container } = render(<Scoreboard game={{ ...g, players: [...g.players, declined] }} />)
    const rows = screen.getAllByRole('listitem')
    expect(rows).toHaveLength(2)
    expect(rows[0]).toHaveTextContent('20you')
    expect(rows[0]).toHaveAttribute('aria-current', 'true')
    expect(rows[1]).toHaveTextContent('12Anna')
    expect(rows[1]).not.toHaveAttribute('aria-current')
    expect(container.querySelectorAll('[data-skin]')).toHaveLength(14)
  })
})

describe('DailyTeaser', () => {
  it('says whether today is played without repeating the date', () => {
    const streak: DailyStreak = {
      current: 3,
      longest: 3,
      playedToday: true,
      freezeAvailable: true,
      days: [],
    }
    const card: DailyCard = {
      language: 'de',
      date: '2026-12-27',
      available: true,
      best: { score: 30, attempts: 1, achievedAt: '2026-12-27T10:00:00Z', placements: [] },
    }
    render(
      <MemoryRouter>
        <DailyTeaser streak={streak} today={[card]} />
      </MemoryRouter>,
    )
    expect(screen.getByText('Played today')).toBeInTheDocument()
    expect(screen.queryByText(/2026/)).toBeNull()
  })
})
