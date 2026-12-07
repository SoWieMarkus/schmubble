import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import type { Game, Move } from '@/api/types'
import { SIX_SEVEN, isSixSeven, playerName } from '@/lib/games'

import { Timer } from './Timer'

/** Matches the 3.8s of animate-bingo-out and animate-bingo-backdrop. */
const DURATION = 3800

/**
 * The "six seven" meme: when the move that just came in scored 67 or brought
 * its player to 67 in total, two palms weigh "6" against "7". Every player
 * watching the game sees it; moves already on the board when the page opened
 * stay quiet.
 */
export function SixSevenBurst({ game }: { game: Game }) {
  const { t } = useTranslation()
  const last = game.lastMove
  const [seen, setSeen] = useState(last?.turnNumber ?? -1)
  const [show, setShow] = useState<Move | null>(null)

  // A new move arrived: adjust the state during render, React re-renders at once.
  if (last && last.turnNumber > seen) {
    setSeen(last.turnNumber)
    if (isSixSeven(game)) setShow(last)
  }

  if (!show) return null

  const mine = show.playerId === game.myPlayerId
  const player = game.players.find((p) => p.id === show.playerId)
  const name = player ? playerName(player, t) : '?'
  const inOneMove = show.score === SIX_SEVEN
  const detail = inOneMove
    ? mine
      ? t('game.sixSevenMoveYou')
      : t('game.sixSevenMove', { name })
    : mine
      ? t('game.sixSevenTotalYou')
      : t('game.sixSevenTotal', { name })

  return (
    <div role="status" aria-live="polite">
      <Timer key={show.turnNumber} ms={DURATION} onDone={() => setShow(null)} />
      {/* Blurs and dims the board so the meme stands out. */}
      <div
        className="pointer-events-none fixed inset-0 z-40 animate-bingo-backdrop bg-bg/45 backdrop-blur-[6px] motion-reduce:animate-none"
        aria-hidden
      />
      <div className="pointer-events-none fixed inset-0 z-40 flex items-center justify-center px-4">
        <div className="flex animate-bingo-out flex-col items-center gap-3 motion-reduce:animate-none">
          <div className="flex gap-[0.6em] text-[clamp(56px,18vw,112px)] leading-none" aria-hidden>
            <Palm digit="6" delay="0s" />
            <Palm digit="7" delay="-0.32s" mirrored />
          </div>
          <div className="animate-bingo-title rounded-full bg-primary px-5 py-1.5 text-center text-on-primary shadow-overlay [animation-delay:0.35s]">
            <span className="font-display text-3xl font-bold tracking-tight">
              {t('game.sixSeven')}
            </span>
          </div>
          <div className="animate-bingo-title rounded-md bg-surface/90 px-3 py-1 text-sm font-medium text-fg-muted shadow-overlay [animation-delay:0.45s]">
            {detail}
          </div>
        </div>
      </div>
    </div>
  )
}

/** One open palm weighing a digit, bobbing up and down. */
function Palm({ digit, delay, mirrored }: { digit: string; delay: string; mirrored?: boolean }) {
  return (
    <span className="animate-bingo-tile" style={{ animationDelay: mirrored ? '0.08s' : '0s' }}>
      <span
        className="flex animate-six-seven-bob flex-col items-center"
        style={{ animationDelay: delay }}
      >
        <span className="font-display text-[0.7em] font-bold text-primary-ink tabular">
          {digit}
        </span>
        <span className={mirrored ? 'inline-block -scale-x-100' : 'inline-block'}>🫴</span>
      </span>
    </span>
  )
}
