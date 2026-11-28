import type { Medal } from '@/api/types'

import { medalProgress } from './medals'

const levels = (...m: Medal[]) => m.map((medal) => ({ medal }))

describe('medalProgress', () => {
  it('is 0 without levels', () => {
    expect(medalProgress([])).toBe(0)
  })

  it('is 0 without any medal', () => {
    expect(medalProgress(levels('none', 'none'))).toBe(0)
  })

  it('is 1 with champion everywhere', () => {
    expect(medalProgress(levels('champion', 'champion', 'champion'))).toBe(1)
  })

  it('counts 1 to 4 points per level out of 4 per level', () => {
    // 1 + 2 + 3 + 4 + 0 = 10 of 20 points
    expect(medalProgress(levels('bronze', 'silver', 'gold', 'champion', 'none'))).toBe(0.5)
    // 1 of 8 points
    expect(medalProgress(levels('bronze', 'none'))).toBe(0.125)
  })
})
