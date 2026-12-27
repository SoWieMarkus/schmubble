import { ArrowLeft, Check, ChevronLeft, ChevronRight, List as ListIcon } from 'lucide-react'
import { type ReactNode, useEffect, useMemo, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, Navigate, useParams } from 'react-router'

import { useGame, useMoveAnalyses, useMoves } from '@/api/hooks'
import type { BoardTile, Game, Move, MoveAnalysis } from '@/api/types'
import { ResponsiveDialog } from '@/components/Dialog'
import { PlayerAvatar } from '@/components/GameCard'
import { Tile } from '@/components/Tile'
import { EmptyState, FullPageSpinner, IconButton, SectionTitle, Segmented } from '@/components/ui'
import { Board } from '@/game/Board'
import { boardSize, parseLayout } from '@/game/geometry'
import { useGameGestureGuards } from '@/game/gestureGuards'
import { MoveRating } from '@/game/MoveRating'
import { RACK_TILE } from '@/game/Rack'
import { usePanZoom } from '@/game/usePanZoom'
import { errorMessage } from '@/i18n'
import { type PlayerSummary, summarize, tilesBefore } from '@/lib/analysis'
import { cn } from '@/lib/cn'
import { describeMove, playerName } from '@/lib/games'
import { useMediaQuery } from '@/lib/hooks'

const noop = () => undefined
const noBind = () => ({})

type Shown = 'played' | 'best'

/** How close every player came to the best moves. */
function Summary({
  game,
  rows,
  done,
  total,
  onMove,
}: {
  game: Game
  rows: PlayerSummary[]
  /** Moves that are analyzed, of total. The numbers only show once all are. */
  done: number
  total: number
  onMove: (turn: number) => void
}) {
  const { t } = useTranslation()
  if (done < total)
    return (
      <p className="py-2 text-sm text-fg-muted" aria-live="polite">
        {t('analysis.progress', { count: done, total })}
      </p>
    )
  return (
    <ul className="flex flex-col gap-3 py-2">
      {rows.map((s) => {
        const p = game.players.find((x) => x.id === s.playerId)
        const missed = s.missed
        return (
          <li key={s.playerId} className="flex items-center gap-3">
            {p && <PlayerAvatar player={p} language={game.language} size="sm" />}
            <div className="min-w-0 flex-1">
              <div className="truncate text-sm font-medium">{p ? playerName(p, t) : '?'}</div>
              <div className="text-xs text-fg-muted">
                {t('analysis.points', { played: s.played, possible: s.possible })}
              </div>
              {missed && (
                <button
                  type="button"
                  onClick={() => onMove(missed.turn)}
                  className="cursor-pointer text-left text-xs text-primary-ink hover:underline"
                >
                  {t('analysis.missed', { points: missed.points, number: missed.turn + 1 })}
                </button>
              )}
            </div>
            {s.percent !== null && (
              <span className="font-display text-xl font-semibold tabular">{s.percent} %</span>
            )}
          </li>
        )
      })}
    </ul>
  )
}

/** Every move in the order played, with the points it left. */
function MoveList({
  game,
  moves,
  current,
  analysis,
  onMove,
}: {
  game: Game
  moves: Move[]
  current: number
  analysis: (turn: number) => MoveAnalysis | undefined
  onMove: (turn: number) => void
}) {
  const { t } = useTranslation()
  return (
    <ol className="flex flex-col">
      {moves.map((m) => {
        const p = game.players.find((x) => x.id === m.playerId)
        const a = analysis(m.turnNumber)
        const left = a ? (a.best?.score ?? 0) - m.score : null
        return (
          <li key={m.turnNumber}>
            <button
              type="button"
              aria-current={m.turnNumber === current || undefined}
              onClick={() => onMove(m.turnNumber)}
              className={cn(
                'flex w-full cursor-pointer items-center gap-2.5 rounded-md px-2 py-2 text-left hover:bg-surface-2',
                m.turnNumber === current && 'bg-primary-soft/60',
              )}
            >
              <span className="w-5 shrink-0 text-right text-xs text-fg-subtle tabular">
                {m.turnNumber + 1}
              </span>
              {p && <PlayerAvatar player={p} language={game.language} size="xs" />}
              <span className="min-w-0 flex-1 truncate text-sm">{describeMove(m, t)}</span>
              {m.type === 'place' && (
                <span className="text-sm font-semibold tabular">+{m.score}</span>
              )}
              <span className="flex w-9 shrink-0 justify-end text-xs text-fg-muted tabular">
                {left !== null &&
                  (left > 0 ? (
                    `−${left}`
                  ) : (
                    <Check className="size-4 text-primary-ink" aria-label={t('game.bestMove')} />
                  ))}
              </span>
            </button>
          </li>
        )
      })}
    </ol>
  )
}

/** A finished game move by move: what was played and what was possible. */
function Analysis({ game, moves }: { game: Game; moves: Move[] }) {
  const { t } = useTranslation()
  const desktop = useMediaQuery('(min-width: 1024px)')
  const [index, setIndex] = useState(0)
  const [shown, setShown] = useState<Shown>('played')
  const [listOpen, setListOpen] = useState(false)

  const move = moves[index]
  const turn = move?.turnNumber ?? 0
  const turns = useMemo(() => moves.filter((m) => m.analyzable).map((m) => m.turnNumber), [moves])
  const results = useMoveAnalyses(game.id, turns, turn)
  const analysis = (n: number) => results.get(n)?.data
  const result = results.get(turn)
  const best = result?.data?.best
  const rack = result?.data?.rack

  // A swap or a pass has nothing to lay out, so the best move shows instead.
  const placed = move?.type === 'place'
  const showBest = best !== undefined && (shown === 'best' || !placed)

  const layout = useMemo(
    () => parseLayout(game.board.layout, game.board.width, game.board.height),
    [game.board.layout, game.board.width, game.board.height],
  )
  const before = useMemo(() => tilesBefore(moves, turn), [moves, turn])
  const laid: BoardTile[] = (showBest ? best.placements : move?.placements) ?? []
  const container = useRef<HTMLDivElement | null>(null)
  const size = boardSize(layout)
  const pz = usePanZoom(container, { width: size.width, height: size.height, onTap: noop })
  const { showAll } = pz

  const goTo = (n: number) => {
    const i = moves.findIndex((m) => m.turnNumber === n)
    if (i < 0) return
    setIndex(i)
    setShown('played')
    setListOpen(false)
    // The move may lie outside of the visible part of the board.
    showAll()
  }
  const step = (by: number) => {
    const next = moves[index + by]
    if (next) goTo(next.turnNumber)
  }

  const stepRef = useRef(step)
  useEffect(() => {
    stepRef.current = step
  })
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.altKey || e.ctrlKey || e.metaKey || e.shiftKey) return
      if (e.key === 'ArrowLeft') stepRef.current(-1)
      else if (e.key === 'ArrowRight') stepRef.current(1)
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [])

  if (!move) return <EmptyState title={t('game.noMoves')} />

  const player = game.players.find((p) => p.id === move.playerId)
  const settled = turns.filter((n) => !results.get(n)?.isPending).length

  let status: ReactNode = null
  if (move.type === 'forfeit') status = null
  else if (!move.analyzable) status = t('analysis.notRecorded')
  else if (result?.isError) status = errorMessage(result.error)
  else if (!result?.data) status = t('analysis.loading')
  else if (!best) status = t('analysis.noWord')
  else if (showBest)
    status = t('analysis.bestWord', {
      words: best.words.map((w) => w.word).join(', '),
      count: best.score,
    })

  const details = (
    <>
      <SectionTitle>{t('analysis.summary')}</SectionTitle>
      <Summary
        game={game}
        rows={summarize(moves, analysis)}
        done={settled}
        total={turns.length}
        onMove={goTo}
      />
      <p className="pb-4 text-xs text-fg-subtle">{t('analysis.hint')}</p>
      <SectionTitle count={moves.length}>{t('game.history')}</SectionTitle>
      <MoveList game={game} moves={moves} current={turn} analysis={analysis} onMove={goTo} />
    </>
  )

  return (
    <div className="flex min-h-0 flex-1">
      <div className="flex min-w-0 flex-1 flex-col">
        <div className="relative min-h-0 flex-1 p-2 sm:p-4">
          <Board
            container={container}
            layout={layout}
            view={pz.view}
            animating={pz.animating}
            handlers={pz.handlers}
            tiles={[...before, ...laid]}
            lastTurn={turn}
            flip={null}
            draft={[]}
            drag={null}
            bind={noBind}
            badge={null}
            badgeAt={null}
            placing={false}
          />
        </div>

        <div className="border-t border-line bg-surface pt-3 safe-bottom">
          <div className="mx-auto flex max-w-xl items-center gap-2 px-2">
            <IconButton
              label={t('analysis.previous')}
              disabled={index === 0}
              onClick={() => step(-1)}
            >
              <ChevronLeft className="size-5" />
            </IconButton>
            <div
              className="flex min-w-0 flex-1 items-center justify-center gap-2.5"
              aria-live="polite"
            >
              {player && <PlayerAvatar player={player} language={game.language} size="sm" />}
              <div className="min-w-0">
                <div className="truncate text-sm">
                  <span className="font-medium">{player ? playerName(player, t) : '?'}</span>{' '}
                  {describeMove(move, t)}
                </div>
                <div className="text-xs text-fg-subtle">
                  {t('analysis.position', { number: index + 1, total: moves.length })}
                </div>
              </div>
            </div>
            <IconButton
              label={t('analysis.next')}
              disabled={index === moves.length - 1}
              onClick={() => step(1)}
            >
              <ChevronRight className="size-5" />
            </IconButton>
          </div>

          {/* Fixed heights, so the board keeps its size from move to move. */}
          <div className="h-7">
            {best && (
              <MoveRating
                score={move.score}
                best={best.score}
                label={t('analysis.score', { score: move.score, best: best.score })}
              />
            )}
          </div>
          <div className="mx-auto flex h-13 max-w-xl items-center gap-3 px-4">
            {placed && best && (
              <Segmented<Shown>
                label={t('analysis.show')}
                value={shown}
                onChange={setShown}
                options={[
                  { value: 'played', label: t('analysis.played') },
                  { value: 'best', label: t('analysis.best') },
                ]}
              />
            )}
            <div className="min-w-0 flex-1 truncate text-sm text-fg-muted">{status}</div>
            {!desktop && (
              <IconButton label={t('game.history')} onClick={() => setListOpen(true)}>
                <ListIcon className="size-5" />
              </IconButton>
            )}
          </div>
          <div
            className="flex min-h-[calc(min(54px,(100vw-68px)/7)+20px)] items-center justify-center gap-1.5 px-4 py-2.5"
            style={{ fontSize: RACK_TILE }}
          >
            {/* A rack may hold the same tile twice, only the position tells them apart. */}
            {rack?.map((x, i) => (
              <Tile
                // oxlint-disable-next-line react/no-array-index-key
                key={`${turn}-${i}`}
                letter={x.isJoker ? '' : x.letter}
                score={x.score}
                isJoker={x.isJoker}
              />
            ))}
          </div>
        </div>
      </div>

      {desktop ? (
        <aside className="flex w-[340px] shrink-0 flex-col overflow-y-auto border-l border-line bg-surface p-4">
          {details}
        </aside>
      ) : (
        <ResponsiveDialog open={listOpen} onOpenChange={setListOpen} title={t('analysis.title')}>
          {details}
        </ResponsiveDialog>
      )}
    </div>
  )
}

export default function AnalysisPage() {
  const { t } = useTranslation()
  const { id } = useParams()
  const gameId = Number(id)
  const back = `/games/${id}`
  const game = useGame(gameId)
  const moves = useMoves(gameId)

  // The board takes every touch, the page must not bounce, reload or go back.
  useGameGestureGuards()

  const error = game.error ?? moves.error
  let content: ReactNode
  if (error) content = <EmptyState title={errorMessage(error)} />
  else if (!game.data || !moves.data) content = <FullPageSpinner />
  else if (game.data.state !== 'completed' && game.data.state !== 'abandoned')
    return <Navigate to={back} replace />
  else content = <Analysis key={gameId} game={game.data} moves={moves.data} />

  return (
    <div className="flex h-dvh flex-col overflow-hidden">
      <header className="flex shrink-0 items-center gap-2 border-b border-line bg-bg/90 px-2 py-1.5 safe-top backdrop-blur lg:px-4">
        <Link
          to={back}
          aria-label={t('analysis.back')}
          className="inline-flex size-10 shrink-0 items-center justify-center rounded-md text-fg-muted hover:bg-surface-2 hover:text-fg"
        >
          <ArrowLeft className="size-5" />
        </Link>
        <h1 className="font-display text-lg font-semibold">{t('analysis.title')}</h1>
      </header>
      {content}
    </div>
  )
}
