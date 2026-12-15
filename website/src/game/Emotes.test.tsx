import { act, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import type { Game, Player } from '@/api/types'
import { emoteDuration } from '@/lib/emotes'

import { EmoteBurst } from './Emotes'
import { PlayerList } from './Players'
import { useEmotes } from './useEmotes'

type Listener = (e: { type: string; data: Record<string, unknown> }) => void
const listeners = new Set<Listener>()

vi.mock('@/api/realtime', () => ({
  onRealtimeEvent: (l: Listener) => {
    listeners.add(l)
    return () => listeners.delete(l)
  },
}))

function emit(gameId: number, playerId: number, emote: string) {
  act(() => {
    for (const l of listeners) l({ type: 'emote', data: { gameId, playerId, emote } })
  })
}

function player(id: number, name: string): Player {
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
    user: { id, username: name, displayName: name, avatar: 'default', skin: 'default' },
  }
}

const game: Pick<Game, 'players' | 'myPlayerId' | 'currentPlayerId' | 'state'> = {
  state: 'completed', // no presence dots, the only images are emotes
  myPlayerId: 1,
  players: [player(1, 'Me'), player(2, 'Anna')],
}

function Harness({ show }: { show?: (fn: (playerId: number, emote: string) => void) => void }) {
  const emotes = useEmotes(7)
  show?.(emotes.show)
  return <PlayerList game={game} emotes={emotes.shown} />
}

describe('EmoteBurst', () => {
  it('shows the emotes of the others big, but not my own', () => {
    const emotes = { 1: { emoji: '🔥', id: 1 }, 2: { emoji: '⏳', id: 2 } }
    render(<EmoteBurst game={game} emotes={emotes} />)
    expect(screen.getByRole('status')).toHaveTextContent('⏳Anna')
    expect(screen.queryByText('🔥')).toBeNull()
  })
})

describe('useEmotes', () => {
  beforeEach(() => vi.useFakeTimers())
  afterEach(() => {
    vi.useRealTimers()
    listeners.clear()
  })

  it('shows an emote of the game at the sender for a few seconds', () => {
    render(<Harness />)
    emit(7, 2, 'fire')
    const bubble = screen.getByRole('img', { name: '🔥' })
    expect(bubble.closest('li')).toHaveTextContent('Anna')

    act(() => {
      vi.advanceTimersByTime(emoteDuration)
    })
    expect(screen.queryByRole('img')).toBeNull()
  })

  it('ignores other games and unknown emotes', () => {
    render(<Harness />)
    emit(8, 2, 'fire')
    emit(7, 2, 'banana')
    expect(screen.queryByRole('img')).toBeNull()
  })

  it('replaces the emote of a player and restarts its time', () => {
    let show: ((playerId: number, emote: string) => void) | undefined
    render(<Harness show={(fn) => (show = fn)} />)
    act(() => show?.(1, 'clown'))
    act(() => {
      vi.advanceTimersByTime(emoteDuration - 100)
    })
    act(() => show?.(1, 'skull'))
    act(() => {
      vi.advanceTimersByTime(200)
    })
    expect(screen.getByRole('img', { name: '💀' })).toBeInTheDocument()
    expect(screen.queryByRole('img', { name: '🤡' })).toBeNull()
  })
})
