import { cn } from '@/lib/cn'

import { Tile } from './Tile'

const SCORES: Record<string, number> = { S: 1, C: 3, H: 4, M: 3, U: 1, B: 3, L: 1, E: 1 }
/** A small, fixed wobble per tile so they look laid by hand. */
const TILTS = [-3, 1.5, -1, 2, -2, 1, -1.5, 2.5, -1]
const TILES = Array.from('SCHMUBBLE', (letter, i) => ({
  id: `${i}-${letter}`,
  letter,
  score: SCORES[letter],
  tilt: TILTS[i],
}))

/** The wordmark: the name spelled out in letter tiles. */
export function Logo({ className }: { className?: string }) {
  return (
    <span
      className={cn('inline-flex items-center gap-[0.06em] text-[24px] sm:text-[26px]', className)}
      role="img"
      aria-label="schmubble"
    >
      {TILES.map(({ id, letter, score, tilt }) => (
        <Tile key={id} letter={letter} score={score} style={{ transform: `rotate(${tilt}deg)` }} />
      ))}
    </span>
  )
}
