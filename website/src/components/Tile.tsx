import type { CSSProperties } from 'react'

import { cn } from '@/lib/cn'
import { DEFAULT_SKIN, skinUrl } from '@/lib/urls'

/**
 * A wooden letter tile. Sizes are driven by the font size of the parent
 * (1em = tile edge) so the same tile works on the rack, the board and in
 * decorations.
 */
export function Tile({
  letter,
  score,
  isJoker = false,
  className,
  style,
}: {
  letter: string
  score?: number
  isJoker?: boolean
  className?: string
  style?: CSSProperties
}) {
  return (
    <span
      className={cn(
        'relative inline-flex size-[1em] shrink-0 items-center justify-center rounded-[0.14em] select-none',
        'bg-linear-to-b from-tile-top to-tile text-tile-ink',
        'shadow-[0_0.06em_0_var(--tile-edge),0_0.1em_0.18em_rgb(40_25_10/0.25)]',
        className,
      )}
      style={style}
    >
      <span
        className={cn(
          'font-tile leading-none font-semibold',
          isJoker ? 'text-[0.52em] opacity-70 italic' : 'text-[0.58em]',
        )}
      >
        {letter}
      </span>
      {score !== undefined && score > 0 && (
        <span className="absolute right-[0.09em] bottom-[0.05em] font-sans text-[0.22em] leading-none font-semibold tabular">
          {score}
        </span>
      )}
    </span>
  )
}

/**
 * The back of a tile, how other players' racks are shown. skin selects the
 * design: the default draws the theme colour, every other skin an image.
 */
export function TileBack({
  skin = DEFAULT_SKIN,
  className,
}: {
  skin?: string
  className?: string
}) {
  const image = skin !== DEFAULT_SKIN
  return (
    <span
      data-skin={skin}
      className={cn(
        'relative inline-flex size-[1em] shrink-0 overflow-hidden rounded-[0.14em]',
        'bg-tile-back bg-cover bg-center shadow-[0_0.06em_0_var(--tile-back-edge)]',
        className,
      )}
      style={image ? { backgroundImage: `url(${skinUrl(skin)})` } : undefined}
      aria-hidden
    >
      {!image && (
        <span className="absolute inset-[0.14em] rounded-[0.08em] border border-white/20" />
      )}
    </span>
  )
}

/**
 * A tile that lands on the board with its back, the player's skin, up and
 * then flips over to show the letter. delay staggers the tiles of one move.
 */
export function FlipTile({
  skin,
  delay = 0,
  className,
  ...front
}: {
  letter: string
  score?: number
  isJoker?: boolean
  skin?: string
  /** Seconds before this tile starts. */
  delay?: number
  /** Classes of the letter side, e.g. the glow of the last move. */
  className?: string
}) {
  return (
    <span
      className="relative inline-flex size-[1em] shrink-0 animate-place-drop perspective-[3em]"
      style={{ animationDelay: `${delay}s` }}
    >
      <span
        className="relative inline-flex size-full animate-place-flip transform-3d"
        style={{ animationDelay: `${delay}s` }}
      >
        {/* The faces sit in their own absolute boxes: Tile and TileBack are
            relative themselves, and cn does not merge positions. */}
        <span className="absolute inset-0 flex backface-hidden">
          <TileBack skin={skin} />
        </span>
        <span className="absolute inset-0 flex rotate-y-180 backface-hidden">
          <Tile
            {...front}
            className={className}
            style={{ animationDelay: `${delay + PLACE_FLIP_SECONDS}s` }}
          />
        </span>
      </span>
    </span>
  )
}

/** Length of animate-place-flip in index.css. */
export const PLACE_FLIP_SECONDS = 1.1

/** Splits a word into letters with stable keys. */
function letters(word: string): { letter: string; id: string }[] {
  return Array.from(word).map((letter, position) => ({ letter, id: `${position}-${letter}` }))
}

/** A word laid out in tiles, used for logos and decorations. */
export function TileWord({
  word,
  scores,
  className,
  float = false,
}: {
  word: string
  scores?: Record<string, number>
  className?: string
  float?: boolean
}) {
  return (
    <span className={cn('inline-flex gap-[0.08em]', className)} aria-label={word} role="img">
      {letters(word).map(({ letter: l, id }, i) => (
        <Tile
          key={id}
          letter={l.toUpperCase()}
          score={scores?.[l.toUpperCase()]}
          className={float ? 'animate-float' : undefined}
          style={
            float
              ? ({
                  animationDelay: `${i * 0.18}s`,
                  '--tilt': `${((i * 37) % 7) - 3}deg`,
                } as CSSProperties)
              : undefined
          }
        />
      ))}
    </span>
  )
}
