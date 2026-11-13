import { type CSSProperties, Suspense, lazy, useEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'

import type { Game, Move } from '@/api/types'
import { Tile } from '@/components/Tile'
import { playerName } from '@/lib/games'
import { canAnimate3D } from '@/lib/webgl'

const BingoBurst3D = lazy(() => import('@/three/BingoBurst'))

/** Placing every tile of a full rack earns the bingo bonus (pkg/board/word.go). */
const BINGO_TILES = 7
const BINGO_BONUS = 50
/** How long each variant stays. 3D matches BINGO_3D_SECONDS in three/BingoBurst. */
const DURATION_3D = 4600
const DURATION_CSS = 3800
const SPARKS = 14

function isBingo(move: Move | undefined): move is Move {
  return move?.type === 'place' && move.placements.length === BINGO_TILES
}

interface Show {
  move: Move
  in3D: boolean
}

/**
 * Celebrates a bingo of the move that just came in. Moves that were already
 * on the board when the page opened stay quiet. With WebGL the tiles tumble
 * in 3D, otherwise (or with reduced motion) a lighter CSS version plays.
 */
export function BingoBurst({ game }: { game: Game }) {
  const { t } = useTranslation()
  const last = game.lastMove
  const [seen, setSeen] = useState(last?.turnNumber ?? -1)
  const [show, setShow] = useState<Show | null>(null)

  // A new move arrived: adjust the state during render, React re-renders at once.
  if (last && last.turnNumber > seen) {
    setSeen(last.turnNumber)
    if (isBingo(last)) setShow({ move: last, in3D: canAnimate3D() })
  }

  if (!show) return null
  const { move, in3D } = show

  const tiles = move.placements.toSorted((a, b) => a.row - b.row || a.column - b.column)
  const player = game.players.find((p) => p.id === move.playerId)
  const by =
    move.playerId === game.myPlayerId
      ? null
      : t('game.bingoBy', { name: player ? playerName(player, t) : '?' })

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
      <Timer
        key={move.turnNumber}
        ms={in3D ? DURATION_3D : DURATION_CSS}
        onDone={() => setShow(null)}
      />
      {/* Blurs and dims the board so the bingo stands out. */}
      <div
        className="pointer-events-none fixed inset-0 z-40 animate-bingo-backdrop bg-bg/45 backdrop-blur-[6px]"
        style={{ animationDuration: `${in3D ? DURATION_3D : DURATION_CSS}ms` }}
        aria-hidden
      />
      {in3D ? (
        <Suspense fallback={null}>
          <BingoBurst3D
            skin={player?.skin}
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

/** Calls onDone once after ms. */
function Timer({ ms, onDone }: { ms: number; onDone: () => void }) {
  const done = useRef(onDone)
  useEffect(() => {
    done.current = onDone
  }, [onDone])
  useEffect(() => {
    const id = setTimeout(() => done.current(), ms)
    return () => clearTimeout(id)
  }, [ms])
  return null
}
