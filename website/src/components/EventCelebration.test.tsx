import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { act, fireEvent, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest'

import { keys } from '@/api/hooks'
import type { DailyEvent, DailyOverview } from '@/api/types'
import i18n from '@/i18n'

import { EventCelebration } from './EventCelebration'

vi.mock('@/lib/webgl', () => ({ canAnimate3D: () => false }))

const event = (id: string, justAwarded: boolean): DailyEvent => ({
  id,
  name: { en: id, de: id },
  from: '2026-12-01',
  to: '2026-12-24',
  skin: `skin-${id}`,
  icon: undefined,
  iconPaths: [],
  status: 'completed',
  played: 23,
  total: 24,
  missed: 1,
  awarded: true,
  justAwarded,
})

const overview = (...events: DailyEvent[]): DailyOverview => ({
  today: '2026-12-24',
  nextAt: '2026-12-25T00:00:00Z',
  challenges: [],
  yesterday: [],
  streak: { current: 1, longest: 1, playedToday: true, freezeAvailable: true, days: [] },
  events,
})

function show() {
  const qc = new QueryClient()
  qc.setQueryData(keys.me, { id: 1, username: 'anna' })
  render(
    <QueryClientProvider client={qc}>
      <MemoryRouter>
        <EventCelebration />
      </MemoryRouter>
    </QueryClientProvider>,
  )
  const load = (...events: DailyEvent[]) =>
    act(async () => {
      qc.setQueryData(keys.dailyOverview, overview(...events))
      await vi.advanceTimersByTimeAsync(1600)
    })
  return load
}

describe('EventCelebration', () => {
  beforeAll(async () => {
    await i18n.changeLanguage('en')
  })
  beforeEach(() => void vi.useFakeTimers())
  afterEach(() => void vi.useRealTimers())

  it('stays quiet for events completed before', async () => {
    const load = show()
    await load(event('Advent', false))
    expect(screen.queryByRole('dialog')).toBeNull()
  })

  it('celebrates an event once, also after the overview loaded again', async () => {
    const load = show()
    await load(event('Advent', true))
    expect(screen.getByRole('dialog')).toHaveTextContent('You completed Advent')
    await load(event('Advent', false))
    expect(screen.getByRole('dialog')).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: 'Continue' }))
    await load(event('Advent', true))
    expect(screen.queryByRole('dialog')).toBeNull()
  })

  it('celebrates several events one after another', async () => {
    const load = show()
    await load(event('Advent', true), event('Winter', true))
    expect(screen.getByRole('dialog')).toHaveTextContent('Advent')
    fireEvent.click(screen.getByRole('button', { name: 'Continue' }))
    await act(() => vi.advanceTimersByTimeAsync(1600))
    expect(screen.getByRole('dialog')).toHaveTextContent('Winter')
  })
})
