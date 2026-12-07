import type { Medal } from '@/api/types'

import { medalProgress, sortLevels } from './medals'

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

const level = (number: number, medal: Medal, played = true) => ({
  number,
  medal,
  best: played ? { score: 0 } : undefined,
})
const numbers = (sorted: { number: number }[]) => sorted.map((l) => l.number)

describe('sortLevels', () => {
  // 1 gold, 2 not played, 3 played without medal, 4 bronze, 5 champion, 6 gold
  const all = [
    level(4, 'bronze'),
    level(1, 'gold'),
    level(6, 'gold'),
    level(2, 'none', false),
    level(5, 'champion'),
    level(3, 'none'),
  ]

  it('sorts by number', () => {
    expect(numbers(sortLevels(all, 'number'))).toEqual([1, 2, 3, 4, 5, 6])
  })

  it('puts the best medals first', () => {
    expect(numbers(sortLevels(all, 'best'))).toEqual([5, 1, 6, 4, 2, 3])
  })

  it('puts the worst played levels first and levels not played last', () => {
    expect(numbers(sortLevels(all, 'worst'))).toEqual([3, 4, 1, 6, 5, 2])
  })

  it('leaves the input alone', () => {
    sortLevels(all, 'number')
    expect(numbers(all)).toEqual([4, 1, 6, 2, 5, 3])
  })
})
