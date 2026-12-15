import { fireEvent, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { beforeAll, beforeEach, describe, expect, it, vi } from 'vitest'

import type { useDailyCalendar as Hook } from '@/api/hooks'
import type { DailyCalendar as Calendar, DailyCard } from '@/api/types'
import i18n from '@/i18n'

import { DailyCalendar } from './DailyCalendar'

const useDailyCalendar = vi.hoisted(() =>
  vi.fn<(month: string) => Partial<ReturnType<typeof Hook>>>(),
)
vi.mock('@/api/hooks', () => ({ useDailyCalendar }))

const card = (
  date: string,
  score?: number,
  solutionScore?: number,
  language = 'de',
): DailyCard => ({
  language,
  date,
  available: true,
  best: score ? { score, attempts: 1, placements: [], achievedAt: '' } : undefined,
  solutionScore,
})

const data: Calendar = {
  month: '2026-12',
  first: '2026-11-28',
  days: [
    card('2026-12-01', 64, 64),
    card('2026-12-02', 38, 64),
    card('2026-12-03', undefined, 50),
    card('2026-12-03', 12, 50, 'en'),
    card('2026-12-04', 41),
  ],
}

function show(month = '2026-12', language = 'de') {
  const onMonth = vi.fn<(month: string) => void>()
  render(
    <MemoryRouter>
      <DailyCalendar language={language} today="2026-12-04" month={month} onMonth={onMonth} />
    </MemoryRouter>,
  )
  return onMonth
}

const day = (n: number) =>
  screen.getByRole('link', { name: new RegExp(`December ${n}, |^${n} December`) })

describe('DailyCalendar', () => {
  beforeAll(async () => {
    await i18n.changeLanguage('en')
  })
  beforeEach(() => useDailyCalendar.mockReturnValue({ data, isError: false }))

  it('tells how every day went', () => {
    show()
    expect(day(1)).toHaveAccessibleName(/64 \/ 64 pts · Best move found!/)
    expect(day(2)).toHaveAccessibleName(/38 \/ 64 pts$/)
    expect(day(3)).toHaveAccessibleName(/Not played$/)
    // Today keeps the best move a secret.
    expect(day(4)).toHaveAccessibleName(/Your best: 41 pts$/)
    expect(day(4)).toHaveAttribute('aria-current', 'date')
    expect(day(2)).toHaveAttribute('href', '/daily/de/2026-12-02')
  })

  it('only links days with a challenge in the language', () => {
    show('2026-12', 'en')
    expect(screen.getAllByRole('link')).toHaveLength(1)
    expect(day(3)).toHaveAttribute('href', '/daily/en/2026-12-03')
  })

  it('stays between the first challenge and today', () => {
    const onMonth = show()
    expect(screen.getByRole('button', { name: 'Next month' })).toBeDisabled()
    fireEvent.click(screen.getByRole('button', { name: 'Previous month' }))
    expect(onMonth).toHaveBeenCalledWith('2026-11')
  })

  it('stops at the month of the first challenge', () => {
    const onMonth = show('2026-11')
    expect(screen.getByRole('button', { name: 'Previous month' })).toBeDisabled()
    fireEvent.click(screen.getByRole('button', { name: 'Next month' }))
    expect(onMonth).toHaveBeenCalledWith('2026-12')
  })
})
