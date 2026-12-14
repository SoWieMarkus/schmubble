import { ArrowLeft, ChevronRight, Users } from 'lucide-react'
import { type ReactNode, Suspense, lazy, useCallback, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useNavigate, useParams } from 'react-router'
import { toast } from 'sonner'

import {
  previewLevelMove,
  useLevel,
  useLevelAttempt,
  useLevelFriends,
  useLevels,
} from '@/api/hooks'
import type { Level, LevelAttempt, LevelRanking, Placement } from '@/api/types'
import { XPAmount } from '@/components/LevelBadge'
import { ResponsiveDialog } from '@/components/Dialog'
import { MedalBadge } from '@/components/Medal'
import { Button, EmptyState, FullPageSpinner, IconButton } from '@/components/ui'
import { BestMoveButton } from '@/game/BestMove'
import { FriendsRanking } from '@/game/FriendsRanking'
import { useGameGestureGuards } from '@/game/gestureGuards'
import { MedalTrack } from '@/game/MedalTrack'
import { moveError } from '@/game/moveErrors'
import { PuzzlePlay } from '@/game/PuzzlePlay'
import { vibrate } from '@/game/useMoveBuilder'
import { errorMessage } from '@/i18n'
import { useMediaQuery } from '@/lib/hooks'
import { canAnimate3D } from '@/lib/webgl'

const TileRain = lazy(() => import('@/three/TileRain'))

/**
 * The short toast after a move that did not beat the best, like "Silver · 42 pts".
 * A new best shows in the header instead, with the XP it earned.
 */
function LevelToast({ attempt }: { attempt: LevelAttempt }) {
  const { t } = useTranslation()
  const text = [
    attempt.medal === 'none' ? null : t(`levels.medals.${attempt.medal}`),
    t('game.points', { count: attempt.score }),
    attempt.medal === 'none' ? t('levels.noMedal') : null,
  ]
    .filter(Boolean)
    .join(' · ')
  return (
    <div className="flex items-center gap-2.5 rounded-lg border border-line bg-surface px-3.5 py-2.5 font-sans text-sm font-medium text-fg shadow-overlay">
      {/* The medal springs in a moment after the toast, the XP after it. */}
      <span className="animate-medal-in">
        <MedalBadge medal={attempt.medal} label={false} />
      </span>
      <span>{text}</span>
      {attempt.xpEarned > 0 && (
        <span className="animate-pop rounded-full bg-medal-gold/15 px-2 py-0.5 text-xs [animation-delay:450ms]">
          <XPAmount amount={attempt.xpEarned} />
        </span>
      )}
    </div>
  )
}

/** After a move the panel keeps the medal track with the new best and asks for more. */
function ResultPanel({ level, attempt }: { level: Level; attempt: LevelAttempt }) {
  const { t } = useTranslation()
  return (
    <>
      <div className="mx-auto max-w-xl">
        <MedalTrack thresholds={level.thresholds} score={null} best={attempt.best.score} />
      </div>
      <div className="min-h-6 truncate px-4 text-center text-sm text-fg-muted">
        {attempt.best.medal === 'champion' ? '' : t('levels.keepSearching')}
      </div>
    </>
  )
}

function Play({
  level,
  hasNext,
  ranking,
  show,
  onNewBest,
}: {
  level: Level
  hasNext: boolean
  ranking: LevelRanking[] | undefined
  show: { placements: Placement[]; at: number } | null
  /** A move beat the best before it, [from]; the header celebrates it. */
  onNewBest: (from: number, attempt: LevelAttempt) => void
}) {
  const { t } = useTranslation()
  const desktop = useMediaQuery('(min-width: 1024px)')
  const navigate = useNavigate()
  const attempt = useLevelAttempt(level.language, level.number)
  const [result, setResult] = useState<LevelAttempt | null>(null)
  const [raining, setRaining] = useState(false)
  const dropResult = useCallback(() => setResult(null), [])

  return (
    <>
      <PuzzlePlay
        position={level}
        draftKey={`level:${level.language}:${level.number}`}
        previewKey={['level', level.language, level.number]}
        previewMove={(p, signal) => previewLevelMove(level.language, level.number, p, signal)}
        hint={t('levels.hint')}
        renderPanel={(score) => (
          <MedalTrack
            thresholds={level.thresholds}
            score={score}
            best={level.best?.score ?? null}
          />
        )}
        result={result ? <ResultPanel level={level} attempt={result} /> : null}
        onDraftStart={dropResult}
        submitting={attempt.isPending}
        onSubmit={(placements, played) => {
          const before = level.best?.score ?? 0
          attempt.mutate(placements, {
            onSuccess: (a) => {
              vibrate()
              setResult(a)
              // A new best celebrates in the header, with its medal and XP; else a short toast.
              if (a.newBest) onNewBest(before, a)
              else
                toast.custom(() => <LevelToast attempt={a} />, {
                  id: 'level-result',
                  duration: 3500,
                  // Down by the rack, out of the way of the header.
                  position: 'bottom-center',
                })
              played(a.score)
              if (a.newBest && a.medal === 'champion' && canAnimate3D()) setRaining(true)
            },
            onError: (err) => toast.error(moveError(err, t)),
          })
        }}
        resultAction={
          hasNext ? (
            <Button
              size="lg"
              className="mx-1 flex-1"
              onClick={() => void navigate(`/levels/${level.language}/${level.number + 1}`)}
            >
              {t('levels.next')}
              <ChevronRight className="size-5" />
            </Button>
          ) : undefined
        }
        show={show}
        aside={
          desktop ? (
            <>
              <h2 className="mb-2 text-sm font-semibold tracking-wide text-fg-muted uppercase">
                {t('levels.friends')}
              </h2>
              <FriendsRanking ranking={ranking} />
            </>
          ) : undefined
        }
      />
      {raining && (
        <Suspense fallback={null}>
          <TileRain
            letters={Array.from(result?.words.map((w) => w.word).join('') ?? 'SCHMUBBLE')}
            onDone={() => setRaining(false)}
          />
        </Suspense>
      )}
    </>
  )
}

export default function LevelPage() {
  const { t } = useTranslation()
  const params = useParams()
  const language = params.language ?? ''
  const number = Number(params.number)
  const level = useLevel(language, number)
  const list = useLevels(language)
  const hasNext = (list.data?.length ?? 0) > number
  const friends = useLevelFriends(language, number)
  const desktop = useMediaQuery('(min-width: 1024px)')
  const [rankingOpen, setRankingOpen] = useState(false)
  const [show, setShow] = useState<{ placements: Placement[]; at: number } | null>(null)
  const [newBest, setNewBest] = useState<{
    level: string
    at: number
    from: number
    attempt: LevelAttempt
  } | null>(null)
  const id = `${language}:${number}`
  // Only the level it was played in celebrates, not the next one.
  const celebrate = newBest?.level === id ? newBest : null
  const onNewBest = useCallback(
    (from: number, attempt: LevelAttempt) =>
      setNewBest({ level: id, at: Date.now(), from, attempt }),
    [id],
  )
  // What the toast said before, for screen readers: "Silver · 42 pts · New best".
  const won = celebrate?.attempt
  const announce = won
    ? [
        won.medal === 'none' ? null : t(`levels.medals.${won.medal}`),
        t('game.points', { count: won.score }),
        t('levels.newBest'),
        won.xpEarned > 0 ? `+${won.xpEarned} XP` : null,
      ]
        .filter(Boolean)
        .join(' · ')
    : undefined
  const friendCount = friends.data?.filter((r) => !r.me).length ?? 0

  // The board takes every touch, the page must not bounce, reload or go back.
  useGameGestureGuards()

  let content: ReactNode
  if (level.isPending) content = <FullPageSpinner />
  else if (level.isError) content = <EmptyState title={errorMessage(level.error)} />
  else
    content = (
      <Play
        key={`${language}:${number}`}
        level={level.data}
        hasNext={hasNext}
        ranking={friends.data}
        show={show}
        onNewBest={onNewBest}
      />
    )

  const l = level.data
  return (
    <div className="flex h-dvh flex-col overflow-hidden">
      <header className="flex shrink-0 items-center gap-2 border-b border-line bg-bg/90 px-2 py-1.5 safe-top backdrop-blur lg:px-4">
        <Link
          to="/levels"
          aria-label={t('levels.back')}
          className="inline-flex size-10 shrink-0 items-center justify-center rounded-md text-fg-muted hover:bg-surface-2 hover:text-fg"
        >
          <ArrowLeft className="size-5" />
        </Link>
        <h1 className="shrink-0 font-display text-lg font-semibold">
          {t('levels.levelTitle', { number })}
        </h1>
        <div className="flex min-w-0 flex-1 items-center justify-end gap-1.5 pr-1 text-sm text-fg-muted tabular">
          {l?.best ? (
            <BestMoveButton
              score={l.best.score}
              placements={l.best.placements}
              queryKey={['level', language, number]}
              preview={(p) => previewLevelMove(language, number, p)}
              icon={<MedalBadge medal={l.medal} label={false} />}
              onShow={() => l.best && setShow({ placements: l.best.placements, at: Date.now() })}
              celebrate={celebrate?.at}
              from={celebrate?.from}
              extra={won && won.xpEarned > 0 ? <XPAmount amount={won.xpEarned} /> : undefined}
              announce={announce}
            />
          ) : (
            l && (
              <>
                <MedalBadge medal={l.medal} className="shrink-0" />
                <span className="truncate">{t('levels.notPlayed')}</span>
              </>
            )
          )}
        </div>
        {l && !desktop && (
          <IconButton
            label={t('levels.friends')}
            onClick={() => setRankingOpen(true)}
            className="relative"
          >
            <Users className="size-5" />
            {friendCount > 0 && (
              <span className="absolute top-0.5 right-0.5 inline-flex h-4 min-w-4 items-center justify-center rounded-full bg-primary px-1 text-[10px] font-semibold text-on-primary tabular">
                {friendCount}
              </span>
            )}
          </IconButton>
        )}
      </header>
      {content}
      <ResponsiveDialog
        open={rankingOpen}
        onOpenChange={setRankingOpen}
        title={t('levels.friendsTitle', { number })}
      >
        <FriendsRanking ranking={friends.data} />
      </ResponsiveDialog>
    </div>
  )
}
