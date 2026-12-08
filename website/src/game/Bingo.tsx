import { type CSSProperties, Suspense, lazy, useState } from 'react'
import { useTranslation } from 'react-i18next'

import type { Game } from '@/api/types'
import { Tile } from '@/components/Tile'
import { BINGO_BONUS, isBingo, isSixSeven, playerName } from '@/lib/games'
import { canAnimate3D } from '@/lib/webgl'

import { Timer } from './Timer'

const BingoBurst3D = lazy(() => import('@/three/BingoBurst'))

/** How long each variant stays. 3D matches BINGO_3D_SECONDS in three/BingoBurst. */
const DURATION_3D = 4600
const DURATION_CSS = 3800
const SPARKS = 14

/** One bingo to celebrate: its tiles, the skin of their backs and who played it. */
export interface BingoShow {
  /** Changes for every new bingo, restarts the animation. */
  id: number | string
  tiles: { row: number; column: number; letter: string; score: number; isJoker: boolean }[]
  skin?: string
  /** "Bingo by …" for someone else's move, null for my own. */
  by: string | null
}

/**
 * Celebrates a bingo of the move that just came in. Moves that were already
 * on the board when the page opened stay quiet.
 */
export function BingoBurst({ game }: { game: Game }) {
  const { t } = useTranslation()
  const last = game.lastMove
  const [seen, setSeen] = useState(last?.turnNumber ?? -1)
  const [show, setShow] = useState<BingoShow | null>(null)

  // A new move arrived: adjust the state during render, React re-renders at once.
  if (last && last.turnNumber > seen) {
    setSeen(last.turnNumber)
    // A 67 gets its own overlay (SixSeven.tsx) instead.
    if (isBingo(last) && !isSixSeven(game)) {
      const player = game.players.find((p) => p.id === last.playerId)
      setShow({
        id: last.turnNumber,
        tiles: last.placements,
        skin: player?.skin,
        by:
          last.playerId === game.myPlayerId
            ? null
            : t('game.bingoBy', { name: player ? playerName(player, t) : '?' }),
      })
    }
  }

  return show && <BingoOverlay key={show.id} show={show} onDone={() => setShow(null)} />
}

/**
 * The bingo overlay. With WebGL the tiles tumble in 3D, otherwise (or with
 * reduced motion) a lighter CSS version plays.
 */
export function BingoOverlay({ show, onDone }: { show: BingoShow; onDone: () => void }) {
  const { t } = useTranslation()
  const [in3D] = useState(canAnimate3D)
  const { by, skin } = show
  const tiles = show.tiles.toSorted((a, b) => a.row - b.row || a.column - b.column)

  const badge = (
    <>
      <div className="animate-bingo-title rounded-full bg-primary px-5 py-1.5 text-center text-on-primary shadow-overlay">
        <span className="font-display text-3xl font-bold tracking-tight">{t('game.bingo')}</span>
        <span className="ml-2 font-semibold tabular">+{BINGO_BONUS}</span>
      </div>
      {by && (
        <div className="animate-bingo-title rounded-md bg-surface/90 px-3 py-1 text-sm font-medium text-fg-muted shadow-overlay">
          {by}
        </div>
      )}
    </>
  )

  return (
    <div role="status" aria-live="polite">
      <Timer key={show.id} ms={in3D ? DURATION_3D : DURATION_CSS} onDone={onDone} />
      {/* Blurs and dims the board so the bingo stands out. */}
      <div
        className="pointer-events-none fixed inset-0 z-40 animate-bingo-backdrop bg-bg/45 backdrop-blur-[6px]"
        style={{ animationDuration: `${in3D ? DURATION_3D : DURATION_CSS}ms` }}
        aria-hidden
      />
      {in3D ? (
        <Suspense fallback={null}>
          <BingoBurst3D
            skin={skin}
            tiles={tiles.map((x) => ({
              id: `${x.row}-${x.column}`,
              letter: x.letter,
              score: x.isJoker ? undefined : x.score,
            }))}
          >
            {/* The 3D row sits just above the middle, the badge just below. */}
            <div
              className="pointer-events-none fixed inset-x-0 top-[calc(50%+1rem)] z-40 flex animate-bingo-out flex-col items-center gap-2 px-4 *:[animation-delay:0.75s]"
              style={{ animationDuration: `${DURATION_3D}ms` }}
            >
              {badge}
            </div>
          </BingoBurst3D>
        </Suspense>
      ) : (
        <div className="pointer-events-none fixed inset-0 z-40 flex items-center justify-center px-4">
          <div className="flex animate-bingo-out flex-col items-center gap-3">
            <div className="relative">
              {Array.from({ length: SPARKS }, (_, i) => (
                <span
                  // oxlint-disable-next-line no-array-index-key -- fixed decoration
                  key={i}
                  className="absolute top-1/2 left-1/2 size-2.5 animate-bingo-spark rounded-full"
                  style={
                    {
                      '--angle': `${(360 / SPARKS) * i}deg`,
                      '--distance': `${120 + (i % 3) * 40}px`,
                      background: i % 2 ? 'var(--cell-tw)' : 'var(--primary-ink)',
                      animationDelay: `${0.45 + (i % 4) * 0.04}s`,
                    } as CSSProperties
                  }
                />
              ))}
              <div className="flex gap-[0.08em] text-[clamp(36px,11vw,64px)]">
                {tiles.map((tile, i) => (
                  <Tile
                    key={`${tile.row}-${tile.column}`}
                    letter={tile.letter}
                    score={tile.isJoker ? undefined : tile.score}
                    isJoker={tile.isJoker}
                    className="animate-bingo-tile"
                    style={{ animationDelay: `${i * 0.06}s` }}
                  />
                ))}
              </div>
            </div>
            {badge}
          </div>
        </div>
      )}
    </div>
  )
}
