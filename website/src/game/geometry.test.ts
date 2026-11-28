import {
  CELL,
  GAP,
  TILE_RADIUS,
  badgePosition,
  cellOrigin,
  mergedPath,
  mergedPieces,
} from './geometry'

describe('badgePosition', () => {
  const badge = { width: 20, height: 20 }
  const view = { width: 300, height: 300 }

  it('sits on the top right corner of the tile', () => {
    expect(badgePosition({ x: 100, y: 100 }, { x: 140, y: 140 }, badge, view, 4)).toEqual({
      x: 130,
      y: 90,
    })
  })

  it('moves to the left corner at the right edge', () => {
    expect(badgePosition({ x: 260, y: 100 }, { x: 300, y: 140 }, badge, view, 4)).toEqual({
      x: 250,
      y: 90,
    })
  })

  it('moves to the bottom corner at the top edge', () => {
    expect(badgePosition({ x: 100, y: 0 }, { x: 140, y: 40 }, badge, view, 4)).toEqual({
      x: 130,
      y: 30,
    })
  })

  it('stays inside when the tile is out of view', () => {
    expect(badgePosition({ x: 400, y: -100 }, { x: 440, y: -60 }, badge, view, 4)).toEqual({
      x: 276,
      y: 4,
    })
  })
})

describe('mergedPieces', () => {
  it('keeps a lone tile round', () => {
    const [piece] = mergedPieces([{ row: 2, col: 3 }])
    const o = cellOrigin(2, 3)
    expect(piece).toEqual({
      x: o.x,
      y: o.y,
      width: CELL,
      height: CELL,
      radii: [TILE_RADIUS, TILE_RADIUS, TILE_RADIUS, TILE_RADIUS],
    })
  })

  it('bridges the gap between neighbours and squares the corners there', () => {
    const [left, right] = mergedPieces([
      { row: 0, col: 0 },
      { row: 0, col: 1 },
    ])
    expect(left?.radii).toEqual([TILE_RADIUS, 0, 0, TILE_RADIUS])
    expect(right?.radii).toEqual([0, TILE_RADIUS, TILE_RADIUS, 0])
    // The two pieces overlap across the gap.
    expect((left?.x ?? 0) + (left?.width ?? 0)).toBeGreaterThan(right?.x ?? Infinity)
    expect(left?.width).toBeGreaterThan(CELL + GAP / 2)
  })

  it('squares the inner corner of an L', () => {
    const pieces = mergedPieces([
      { row: 0, col: 0 },
      { row: 0, col: 1 },
      { row: 1, col: 0 },
    ])
    // Top right tile: its bottom left corner meets the L's inner corner.
    expect(pieces[1]?.radii).toEqual([0, TILE_RADIUS, TILE_RADIUS, 0])
    // Bottom tile: its top right corner as well.
    expect(pieces[2]?.radii).toEqual([0, 0, TILE_RADIUS, TILE_RADIUS])
  })
})

describe('mergedPath', () => {
  it('is empty without pieces', () => {
    expect(mergedPath([])).toBe('')
  })

  it('draws arcs only for round corners', () => {
    const path = mergedPath([{ x: 0, y: 0, width: 10, height: 10, radii: [2, 0, 0, 0] }])
    expect(path.match(/A/g)).toHaveLength(1)
    expect(path.startsWith('M2 0')).toBe(true)
  })
})
