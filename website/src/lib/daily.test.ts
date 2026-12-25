import { describe, expect, it } from 'vitest'

import { dayMonth, foundBest, isMonth, monthGrid, shiftMonth } from './daily'

const blanks = (grid: (string | null)[]) => grid.filter((d) => d === null).length

describe('monthGrid', () => {
  it('starts on Monday', () => {
    // 1 December 2026 is a Tuesday.
    const grid = monthGrid('2026-12')
    expect(grid.slice(0, 2)).toEqual([null, '2026-12-01'])
    expect(grid.at(-1)).toBe('2026-12-31')
    // 1 November 2026 is a Sunday, 1 June 2026 a Monday.
    expect(blanks(monthGrid('2026-11'))).toBe(6)
    expect(blanks(monthGrid('2026-06'))).toBe(0)
  })

  it('knows leap years', () => {
    expect(monthGrid('2028-02').at(-1)).toBe('2028-02-29')
    expect(monthGrid('2027-02').at(-1)).toBe('2027-02-28')
  })
})

describe('dayMonth', () => {
  it('names the UTC day', () => {
    expect(dayMonth('2027-01-01')).toMatch(/^(1 January|January 1|1\. Januar)$/)
  })

  it('keeps what is no date', () => {
    expect(dayMonth('soon')).toBe('soon')
  })
})

describe('shiftMonth', () => {
  it('crosses years', () => {
    expect(shiftMonth('2026-12', 1)).toBe('2027-01')
    expect(shiftMonth('2027-01', -1)).toBe('2026-12')
    expect(shiftMonth('2026-06', -1)).toBe('2026-05')
  })
})

describe('isMonth', () => {
  it('takes YYYY-MM only', () => {
    expect(isMonth('2026-12')).toBe(true)
    for (const s of [null, '', '2026-13', '2026-1', '2026-12-01']) expect(isMonth(s)).toBe(false)
  })
})

describe('foundBest', () => {
  const best = { score: 64, attempts: 1, placements: [], achievedAt: '' }
  it('needs the best score, which today does not tell', () => {
    expect(foundBest({ best, solutionScore: 64 })).toBe(true)
    expect(foundBest({ best, solutionScore: 65 })).toBe(false)
    expect(foundBest({ best })).toBe(false)
    expect(foundBest({ solutionScore: 64 })).toBe(false)
  })
})
