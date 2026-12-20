import { render, screen, within } from '@testing-library/react'
import { beforeAll, describe, expect, it } from 'vitest'

import i18n from '@/i18n'
import type { Game, Player } from '@/api/types'

import { PlayerList } from './Players'

function player(id: number, extra: Partial<Player> = {}): Player {
  return {
    id,
    seat: id,
    active: true,
    inviteStatus: 'accepted',
    score: 0,
    finalAdjustment: 0,
    rackCount: 0,
    won: false,
    skin: 'default',
    ...extra,
  }
}

const user = (id: number, name: string) => ({
  id,
  username: name,
  displayName: name,
  avatar: 'default',
  skin: 'default',
})

function game(state: Game['state']): Pick<Game, 'players' | 'myPlayerId' | 'state'> {
  return {
    state,
    myPlayerId: 1,
    players: [
      player(1, { user: user(1, 'Me'), online: true }),
      player(2, { user: user(2, 'Anna'), online: true }),
      player(3, { user: user(3, 'Ben'), online: false }),
      player(4, { bot: 'easy', botId: 'pip', botName: 'Pip' }),
    ],
  }
}

function row(name: string): HTMLElement {
  const li = screen.getByText(name).closest('li')
  if (!li) throw new Error(`no row for ${name}`)
  return li
}

describe('PlayerList', () => {
  beforeAll(() => i18n.changeLanguage('en'))

  it('shows who is online and marks bots', () => {
    render(<PlayerList game={game('in_progress')} />)
    expect(within(row('Anna')).getByRole('img', { name: 'online' })).toBeInTheDocument()
    expect(within(row('Ben')).getByRole('img', { name: 'offline' })).toBeInTheDocument()
    expect(
      within(row('Pip')).getByRole('img', { name: 'Bot, plays instantly' }),
    ).toBeInTheDocument()
    expect(within(row('Me')).queryByRole('img')).toBeNull()
  })

  it('shows the bot avatar of the game language', () => {
    render(<PlayerList game={{ ...game('in_progress'), language: 'fr' }} />)
    const img = row('Pip').querySelector('img')
    expect(img?.getAttribute('src')).toBe('/api/v1/bots/pip/avatar?language=fr')
  })

  it('shows nothing once the game is over', () => {
    render(<PlayerList game={game('completed')} />)
    expect(screen.queryAllByRole('img')).toHaveLength(0)
  })
})
