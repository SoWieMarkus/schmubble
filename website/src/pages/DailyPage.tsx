import { ArrowLeft, Sparkles } from 'lucide-react'
import { type ReactNode, useCallback, useMemo, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useParams } from 'react-router'
import { toast } from 'sonner'

import { previewDailyMove, useDailyAttempt, useDailyChallenge, useDailyFriends } from '@/api/hooks'
import type { BoardTile, DailyAttempt, DailyChallenge, Placement } from '@/api/types'
import { EmptyState, FullPageSpinner } from '@/components/ui'
import { BestMoveButton } from '@/game/BestMove'
import { Board } from '@/game/Board'
import { FriendsRanking } from '@/game/FriendsRanking'
import { boardSize, parseLayout } from '@/game/geometry'
import { useGameGestureGuards } from '@/game/gestureGuards'
import { moveError } from '@/game/moveErrors'
import { PuzzlePlay } from '@/game/PuzzlePlay'
import { usePanZoom } from '@/game/usePanZoom'
import { vibrate } from '@/game/useMoveBuilder'
import { errorMessage } from '@/i18n'
import { cn } from '@/lib/cn'
import { challengeTitle } from '@/lib/daily'
import { useMediaQuery } from '@/lib/hooks'

const noop = () => undefined
const noBind = () => ({})

/**
 * The short toast after a move that did not beat the best, like after a level:
 * only the score, never how good it is. A new best shows in the header instead.
 */
function DailyToast({ attempt }: { attempt: DailyAttempt }) {
  const { t } = useTranslation()
  return (
    <div className="flex items-center gap-2.5 rounded-lg border border-line bg-surface px-3.5 py-2.5 font-sans text-sm font-medium text-fg shadow-overlay">
      <span className="animate-medal-in">
        <Sparkles className="size-5 text-fg-muted" strokeWidth={2.25} aria-hidden />
      </span>
      <span>
        {t('game.points', { count: attempt.score })} ·{' '}
        {t('daily.keptBest', { count: attempt.best.score })}
      </span>
    </div>
  )
}

function Play({
  challenge,
  show,
  onNewBest,
}: {
  challenge: DailyChallenge
  show: { placements: Placement[]; at: number } | null
  /** A move beat the best before it, [from]; the header celebrates it. */
  onNewBest: (from: number) => void
}) {
  const { t } = useTranslation()
  const attempt = useDailyAttempt(challenge.language, challenge.date)
  const [result, setResult] = useState<DailyAttempt | null>(null)
  const dropResult = useCallback(() => setResult(null), [])

  return (
    <PuzzlePlay
      position={challenge}
      draftKey={`daily:${challenge.language}:${challenge.date}`}
      previewKey={['daily', challenge.language, challenge.date]}
      previewMove={(p, signal) => previewDailyMove(challenge.language, challenge.date, p, signal)}
      hint={t('daily.hint')}
      result={
        result ? (
          <div className="min-h-6 truncate px-4 pt-2 text-center text-sm text-fg-muted">
            {t('daily.tomorrow')}
          </div>
        ) : null
      }
      onDraftStart={dropResult}
      show={show}
      submitting={attempt.isPending}
      onSubmit={(placements, played) => {
        const before = challenge.best?.score ?? 0
        attempt.mutate(placements, {
          onSuccess: (a) => {
            vibrate()
            setResult(a)
            // A new best celebrates in the header; else a short toast.
            if (a.newBest) onNewBest(before)
            else
              toast.custom(() => <DailyToast attempt={a} />, {
                id: 'daily-result',
                duration: 3500,
                // Down by the rack, out of the way of the header.
                position: 'bottom-center',
              })
            played(a.score)
            if (a.awarded.length > 0) toast.success(t('daily.event.completed'))
          },
          onError: (err) => toast.error(moveError(err, t)),
        })
      }}
    />
  )
}

/** A day that is over: the board with the best move or mine, and how I did. */
function Reveal({ challenge }: { challenge: DailyChallenge }) {
  const { t } = useTranslation()
  const desktop = useMediaQuery('(min-width: 1024px)')
  const friends = useDailyFriends(challenge.language, challenge.date, true)
  const [mine, setMine] = useState(false)
  const { board } = challenge
  const layout = useMemo(
    () => parseLayout(board.layout, board.width, board.height),
    [board.layout, board.width, board.height],
  )
  const shownMove = mine ? challenge.best?.placements : challenge.solution?.placements
  const tiles: BoardTile[] = useMemo(() => {
    const all: BoardTile[] = []
    for (const x of board.tiles) all.push(Object.assign({}, x, { turnNumber: 0 }))
    for (const x of shownMove ?? []) all.push(Object.assign({}, x, { turnNumber: 1 }))
    return all
  }, [board.tiles, shownMove])
  const container = useRef<HTMLDivElement | null>(null)
  const size = boardSize(layout)
  const pz = usePanZoom(container, { width: size.width, height: size.height, onTap: noop })

  const solution = challenge.solution
  const best = challenge.best
  const found = best && solution && best.score >= solution.score

  let standing: ReactNode
  if (!best) standing = t('daily.result.missed')
  else if (challenge.result)
    standing = (
      <>
        <div>
          {t('daily.result.rank', { rank: challenge.result.rank, players: challenge.players })}
        </div>
        {challenge.players > 1 && (
          <div>{t('daily.result.betterThan', { percent: challenge.result.betterThan })}</div>
        )}
      </>
    )

  const ranking = (
    <>
      <h2 className="mb-2 text-sm font-semibold tracking-wide text-fg-muted uppercase">
        {t('daily.result.friends')}
      </h2>
      <FriendsRanking ranking={friends.data} emptyText={t('daily.result.friendsEmpty')} />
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
            tiles={tiles}
            lastTurn={1}
            flip={null}
            draft={[]}
            drag={null}
            bind={noBind}
            badge={null}
            badgeAt={null}
            placing={false}
          />
        </div>
        <div className="border-t border-line bg-surface px-4 py-3 safe-bottom">
          <div className="mx-auto flex max-w-xl flex-col gap-3">
            <div className="flex flex-wrap items-end justify-between gap-3">
              <div>
                <div className="text-sm text-fg-muted">{t('daily.result.solution')}</div>
                <div className="font-display text-2xl font-semibold tabular">
                  {t('game.points', { count: solution?.score ?? 0 })}
                </div>
                {solution && (
                  <div className="text-sm text-fg-muted">{solution.words.join(', ')}</div>
                )}
              </div>
              <div className="text-right text-sm text-fg-muted tabular">
                {best && (
                  <div className="font-medium text-fg">
                    {t('daily.yourScore', { count: best.score })}
                  </div>
                )}
                {found && <div className="text-primary-ink">{t('daily.result.found')}</div>}
                {standing}
                <div className="text-fg-subtle">
                  {t('daily.result.players', { count: challenge.players })}
                </div>
              </div>
            </div>
            {best && (
              <div className="inline-flex self-start rounded-md border border-line bg-surface p-0.5">
                {[false, true].map((m) => (
                  <button
                    key={String(m)}
                    type="button"
                    onClick={() => setMine(m)}
                    aria-pressed={mine === m}
                    className={cn(
                      'h-8 cursor-pointer rounded px-3 text-sm font-medium transition-colors',
                      mine === m ? 'bg-surface-2 text-fg' : 'text-fg-subtle hover:text-fg',
                    )}
                  >
                    {m ? t('daily.result.showMine') : t('daily.result.showSolution')}
                  </button>
                ))}
              </div>
            )}
            {!desktop && <div className="pt-2">{ranking}</div>}
          </div>
        </div>
      </div>
      {desktop && (
        <aside className="flex w-[340px] shrink-0 flex-col overflow-y-auto border-l border-line bg-surface p-4">
          {ranking}
        </aside>
      )}
    </div>
  )
}

export default function DailyPage() {
  const { t } = useTranslation()
  const params = useParams()
  const language = params.language ?? ''
  const date = params.date ?? ''
  const challenge = useDailyChallenge(language, date)
  const [show, setShow] = useState<{ placements: Placement[]; at: number } | null>(null)
  const [newBest, setNewBest] = useState<{ day: string; at: number; from: number } | null>(null)
  const id = `${language}:${date}`
  // Only the challenge it was played in celebrates.
  const celebrate = newBest?.day === id ? newBest : null
  const onNewBest = useCallback(
    (from: number) => setNewBest({ day: id, at: Date.now(), from }),
    [id],
  )

  // The board takes every touch, the page must not bounce, reload or go back.
  useGameGestureGuards()

  let content: ReactNode
  if (challenge.isPending) content = <FullPageSpinner />
  else if (challenge.isError)
    content = (
      <EmptyState
        title={errorMessage(challenge.error)}
        action={
          <Link to="/daily" className="font-medium text-primary-ink hover:underline">
            {t('daily.back')}
          </Link>
        }
      />
    )
  else if (challenge.data.revealed) content = <Reveal challenge={challenge.data} />
  else
    content = (
      <Play
        key={`${language}:${date}`}
        challenge={challenge.data}
        show={show}
        onNewBest={onNewBest}
      />
    )

  const c = challenge.data
  return (
    <div className="flex h-dvh flex-col overflow-hidden">
      <header className="flex shrink-0 items-center gap-2 border-b border-line bg-bg/90 px-2 py-1.5 safe-top backdrop-blur lg:px-4">
        <Link
          to="/daily"
          aria-label={t('daily.back')}
          className="inline-flex size-10 shrink-0 items-center justify-center rounded-md text-fg-muted hover:bg-surface-2 hover:text-fg"
        >
          <ArrowLeft className="size-5" />
        </Link>
        <h1 className="min-w-0 truncate font-display text-lg font-semibold">
          {challengeTitle(t, date, c?.event)}
        </h1>
        <div className="ml-auto flex min-w-0 items-center justify-end gap-1">
          <span className="shrink-0 text-sm text-fg-muted">
            {t(`common.languages.${language}`, { defaultValue: language })}
          </span>
          {c?.best && !c.revealed && (
            // Like in the levels: a tap lays the best move out on the board again.
            <BestMoveButton
              score={c.best.score}
              placements={c.best.placements}
              queryKey={['daily', language, date]}
              preview={(p) => previewDailyMove(language, date, p)}
              onShow={() => c.best && setShow({ placements: c.best.placements, at: Date.now() })}
              celebrate={celebrate?.at}
              from={celebrate?.from}
              announce={`${t('game.points', { count: c.best.score })} · ${t('daily.newBest')}`}
            />
          )}
        </div>
      </header>
      {content}
    </div>
  )
}
