import type { Tile } from '@/api/types'

import { draftReducer, emptyDraft, rackSignature } from './draft'
import { CELL, GAP, PAD, cellAt, cellCenter, parseLayout } from './geometry'

const rack: Tile[] = [
  { letter: 'H', score: 2, isJoker: false },
  { letter: 'A', score: 1, isJoker: false },
  { letter: '*', score: 0, isJoker: true },
]

describe('draftReducer', () => {
  it('places, moves and returns tiles', () => {
    let d = emptyDraft(rack)
    d = draftReducer(d, { type: 'place', rack: 0, key: '7:7' })
    expect(d.order).toEqual([1, 2])
    expect(d.placed['7:7']).toEqual({ rack: 0, letter: null })

    // A taken cell is not overwritten.
    expect(draftReducer(d, { type: 'place', rack: 1, key: '7:7' })).toBe(d)

    d = draftReducer(d, { type: 'move', from: '7:7', to: '7:8' })
    expect(Object.keys(d.placed)).toEqual(['7:8'])

    d = draftReducer(d, { type: 'return', key: '7:8', index: 0 })
    expect(d.placed).toEqual({})
    expect(d.order).toEqual([0, 1, 2])
  })

  it('remembers the letter of a joker', () => {
    let d = draftReducer(emptyDraft(rack), { type: 'place', rack: 2, key: '1:1' })
    d = draftReducer(d, { type: 'joker', key: '1:1', letter: 'Q' })
    expect(d.placed['1:1']).toEqual({ rack: 2, letter: 'Q' })
  })

  it('recalls everything and drops cells taken by others', () => {
    let d = emptyDraft(rack)
    d = draftReducer(d, { type: 'place', rack: 0, key: '0:0' })
    d = draftReducer(d, { type: 'place', rack: 1, key: '0:1' })
    const dropped = draftReducer(d, { type: 'drop', keys: ['0:1'] })
    expect(Object.keys(dropped.placed)).toEqual(['0:0'])
    expect(dropped.order).toContain(1)

    const recalled = draftReducer(d, { type: 'recall' })
    expect(recalled.placed).toEqual({})
    expect([...recalled.order].toSorted((a, b) => a - b)).toEqual([0, 1, 2])
  })

  it('reorders and shuffles without losing tiles', () => {
    let d = draftReducer(emptyDraft(rack), { type: 'reorder', rack: 2, index: 0 })
    expect(d.order).toEqual([2, 0, 1])
    d = draftReducer(d, { type: 'shuffle' })
    expect([...d.order].toSorted((a, b) => a - b)).toEqual([0, 1, 2])
  })

  it('marks jokers in the signature', () => {
    expect(rackSignature(rack)).toBe('HA*')
  })
})

describe('geometry', () => {
  const layout = parseLayout(['#..', '.S.', '...'], 3, 3)

  it('finds the cell under a point and skips holes', () => {
    const center = cellCenter(1, 2)
    expect(cellAt(layout, center.x, center.y)).toEqual({ row: 1, col: 2 })
    expect(cellAt(layout, PAD + 1, PAD + 1)).toBeNull()
    expect(cellAt(layout, -10, 5)).toBeNull()
    expect(cellAt(layout, PAD + 3 * (CELL + GAP) + 5, 30)).toBeNull()
    expect(layout.premium[1]?.[1]).toBe('start')
  })
})
