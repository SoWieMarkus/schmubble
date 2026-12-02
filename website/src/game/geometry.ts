// Geometry and layout of the board. The board is drawn in "board units":
// every cell is CELL pixels wide at scale 1, the viewport scales it.

export const CELL = 44
export const GAP = 2
export const PAD = 4

export type Premium = 'none' | 'start' | 'dl' | 'tl' | 'dw' | 'tw' | 'hole'

const codes: Record<string, Premium> = {
  '.': 'none',
  S: 'start',
  '1': 'dl',
  '2': 'tl',
  '3': 'dw',
  '4': 'tw',
  '#': 'hole',
}

export interface Layout {
  rows: number
  cols: number
  premium: Premium[][]
}

/** Parses the layout strings of the API ('#', '.', 'S', '1'…'4'). */
export function parseLayout(lines: string[], width: number, height: number): Layout {
  const premium: Premium[][] = []
  for (let r = 0; r < height; r++) {
    const line = lines[r] ?? ''
    const row: Premium[] = []
    for (let c = 0; c < width; c++) row.push(codes[line[c] ?? '#'] ?? 'hole')
    premium.push(row)
  }
  return { rows: height, cols: width, premium }
}

export function boardSize(layout: Layout): { width: number; height: number } {
  return {
    width: layout.cols * CELL + (layout.cols - 1) * GAP + 2 * PAD,
    height: layout.rows * CELL + (layout.rows - 1) * GAP + 2 * PAD,
  }
}

/** Top left corner of a cell in board units. */
export function cellOrigin(row: number, col: number): { x: number; y: number } {
  return { x: PAD + col * (CELL + GAP), y: PAD + row * (CELL + GAP) }
}

/** Center of a cell in board units. */
export function cellCenter(row: number, col: number): { x: number; y: number } {
  const o = cellOrigin(row, col)
  return { x: o.x + CELL / 2, y: o.y + CELL / 2 }
}

/** The cell under a point given in board units, or null outside. */
export function cellAt(layout: Layout, x: number, y: number): { row: number; col: number } | null {
  const col = Math.floor((x - PAD + GAP / 2) / (CELL + GAP))
  const row = Math.floor((y - PAD + GAP / 2) / (CELL + GAP))
  if (row < 0 || col < 0 || row >= layout.rows || col >= layout.cols) return null
  if (layout.premium[row]?.[col] === 'hole') return null
  return { row, col }
}

interface Point {
  x: number
  y: number
}

interface Extent {
  width: number
  height: number
}

/**
 * Where the score badge goes, in view pixels: centred on the top right corner
 * of the tile between topLeft and bottomRight. Past the right edge of the view
 * it moves to the left corner, past the top to the bottom one, and it always
 * stays margin inside.
 */
export function badgePosition(
  topLeft: Point,
  bottomRight: Point,
  badge: Extent,
  view: Extent,
  margin: number,
): Point {
  let x = bottomRight.x - badge.width / 2
  let y = topLeft.y - badge.height / 2
  if (x + badge.width > view.width - margin) x = topLeft.x - badge.width / 2
  if (y < margin) y = bottomRight.y - badge.height / 2
  const maxX = Math.max(margin, view.width - badge.width - margin)
  const maxY = Math.max(margin, view.height - badge.height - margin)
  return { x: Math.min(maxX, Math.max(margin, x)), y: Math.min(maxY, Math.max(margin, y)) }
}

export function cellKey(row: number, col: number): string {
  return `${row}:${col}`
}

export function parseKey(key: string): { row: number; col: number } {
  const [r, c] = key.split(':')
  return { row: Number(r), col: Number(c) }
}
