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

/** Corner radius of a tile in board units, as in Tile (0.14em). */
export const TILE_RADIUS = CELL * 0.14

/** A cell of a merged surface: its box and the radii of its corners. */
export interface MergedPiece {
  x: number
  y: number
  width: number
  height: number
  /** Top left, top right, bottom right, bottom left. */
  radii: [number, number, number, number]
}

/**
 * Played tiles grown together into one surface. Every cell reaches into the
 * gap towards a neighbour that belongs to the surface, a little past its
 * middle so the pieces overlap without a seam, and keeps a round corner only
 * where neither neighbour beside that corner belongs to it.
 */
export function mergedPieces(cells: Iterable<{ row: number; col: number }>): MergedPiece[] {
  const list = Array.from(cells)
  const keys = new Set(list.map((c) => cellKey(c.row, c.col)))
  const has = (row: number, col: number) => keys.has(cellKey(row, col))
  const reach = GAP / 2 + MERGE_OVERLAP
  return list.map(({ row, col }) => {
    const o = cellOrigin(row, col)
    const top = has(row - 1, col)
    const right = has(row, col + 1)
    const bottom = has(row + 1, col)
    const left = has(row, col - 1)
    const x = o.x - (left ? reach : 0)
    const y = o.y - (top ? reach : 0)
    return {
      x,
      y,
      width: o.x + CELL + (right ? reach : 0) - x,
      height: o.y + CELL + (bottom ? reach : 0) - y,
      radii: [corner(top, left), corner(top, right), corner(bottom, right), corner(bottom, left)],
    }
  })
}

/** A corner stays round only where neither neighbour beside it is merged. */
function corner(a: boolean, b: boolean): number {
  return a || b ? 0 : TILE_RADIUS
}

/** How far merged pieces overlap, so antialiasing leaves no hairline between them. */
const MERGE_OVERLAP = 0.5

/** The pieces as one SVG path, rounded rectangles with their own corner radii. */
export function mergedPath(pieces: MergedPiece[]): string {
  return pieces
    .map(({ x, y, width: w, height: h, radii: [tl, tr, br, bl] }) =>
      [
        `M${x + tl} ${y}`,
        `H${x + w - tr}`,
        tr ? `A${tr} ${tr} 0 0 1 ${x + w} ${y + tr}` : '',
        `V${y + h - br}`,
        br ? `A${br} ${br} 0 0 1 ${x + w - br} ${y + h}` : '',
        `H${x + bl}`,
        bl ? `A${bl} ${bl} 0 0 1 ${x} ${y + h - bl}` : '',
        `V${y + tl}`,
        tl ? `A${tl} ${tl} 0 0 1 ${x + tl} ${y}` : '',
        'Z',
      ].join(''),
    )
    .join('')
}

export function cellKey(row: number, col: number): string {
  return `${row}:${col}`
}

export function parseKey(key: string): { row: number; col: number } {
  const [r, c] = key.split(':')
  return { row: Number(r), col: Number(c) }
}
