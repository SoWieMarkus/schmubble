import { Tile } from '@/components/Tile'

import { RACK_TILE } from './Rack'
import type { DragState } from './useTileDrag'

/** The tile under the finger or pointer while it is dragged. */
export function DragGhost({ drag }: { drag: DragState | null }) {
  if (!drag) return null
  return (
    <div
      className="pointer-events-none fixed z-50 -translate-x-1/2 -translate-y-1/2 drop-shadow-xl"
      style={{
        left: drag.x,
        top: drag.y,
        fontSize: drag.touch ? `calc(${RACK_TILE} * 1.25)` : RACK_TILE,
      }}
    >
      <Tile
        letter={drag.tile.isJoker ? '' : drag.tile.letter}
        score={drag.tile.score}
        isJoker={drag.tile.isJoker}
        className="scale-105 -rotate-3"
      />
    </div>
  )
}
