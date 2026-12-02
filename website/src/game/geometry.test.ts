import { badgePosition } from './geometry'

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
