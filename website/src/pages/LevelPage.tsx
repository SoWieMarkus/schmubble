import { ArrowLeft, ChevronRight, Users, X } from 'lucide-react'
import { type ReactNode, Suspense, lazy, useCallback, useEffect, useState } from 'react'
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
import type { Level, LevelAttempt, LevelRanking, Medal } from '@/api/types'
import { XPAmount } from '@/components/LevelBadge'
import { ResponsiveDialog } from '@/components/Dialog'
import { MedalBadge } from '@/components/Medal'
import { Button, EmptyState, FullPageSpinner, IconButton } from '@/components/ui'
import { FriendsRanking } from '@/game/FriendsRanking'
import { MedalTrack } from '@/game/MedalTrack'
import { moveError } from '@/game/moveErrors'
import { PuzzlePlay } from '@/game/PuzzlePlay'
import { vibrate } from '@/game/useMoveBuilder'
import { errorMessage } from '@/i18n'
import { cn } from '@/lib/cn'
import { useMediaQuery } from '@/lib/hooks'
import { medals, rank } from '@/lib/medals'
import { canAnimate3D } from '@/lib/webgl'

const TileRain = lazy(() => import('@/three/TileRain'))

/** Points the best move still misses for the next medal, null at champion. */
function nextGoal(
  thresholds: Level['thresholds'],
  best: { medal: Medal; score: number },
): { medal: Medal; missing: number } | null {
  const next = medals[rank(best.medal)]
  if (!next) return null
  return { medal: next, missing: thresholds[next] - best.score }
}

/** The outcome of the last move, in the panel: the board stays free for the next try. */
function ResultCard({
  level,
  attempt,
  onClose,
}: {
  level: Level
  attempt: LevelAttempt
  onClose: () => void
}) {
  const { t } = useTranslation()
  const goal = nextGoal(level.thresholds, attempt.best)
  return (
    <div className="mx-auto max-w-xl px-3 pt-2" aria-live="polite">
      <div className="relative flex animate-pop items-center gap-3 rounded-lg border border-line bg-surface-2 py-2.5 pr-10 pl-3">
        <MedalBadge medal={attempt.medal} className="size-11 shrink-0" />
        <div className="min-w-0 flex-1 text-left">
          <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
            <span className="font-display text-xl font-semibold tabular">
              {t('game.points', { count: attempt.score })}
            </span>
            <span
              className={cn(
                'rounded-full px-2 py-0.5 text-xs font-medium',
                attempt.newBest
                  ? 'bg-primary-soft text-on-primary-soft'
                  : 'bg-surface-3 text-fg-muted',
              )}
            >
              {attempt.newBest
                ? t('levels.newBest')
                : t('levels.yourBest', { count: attempt.best.score })}
            </span>
            {attempt.xpEarned > 0 && (
              <Link
                to="/progress"
                className="inline-flex items-center gap-1 rounded-full bg-medal-gold/15 px-2 py-0.5 text-xs font-medium text-fg"
              >
                <XPAmount amount={attempt.xpEarned} />
              </Link>
            )}
          </div>
          {/* The medal shows what was earned; the text points at the next one. */}
          <div className="truncate text-sm text-fg-muted">
            {goal
              ? t('levels.nextGoal', {
                  count: goal.missing,
                  medal: t(`levels.medals.${goal.medal}`),
                })
              : t('levels.earned', { medal: t(`levels.medals.${attempt.medal}`) })}
          </div>
          {goal && (
            <div className="truncate text-xs text-fg-subtle">{t('levels.keepSearching')}</div>
          )}
        </div>
        <IconButton
          label={t('levels.close')}
          onClick={onClose}
          className="absolute top-1 right-1 size-8 text-fg-muted"
        >
          <X className="size-4" />
        </IconButton>
      </div>
    </div>
  )
}

function Play({
  level,
  hasNext,
  ranking,
}: {
  level: Level
  hasNext: boolean
  ranking: LevelRanking[] | undefined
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
        result={result ? <ResultCard level={level} attempt={result} onClose={dropResult} /> : null}
        onDraftStart={dropResult}
        submitting={attempt.isPending}
        onSubmit={(placements, played) =>
          attempt.mutate(placements, {
            onSuccess: (a) => {
              vibrate()
              setResult(a)
              played()
              if (a.newBest && a.medal === 'champion' && canAnimate3D()) setRaining(true)
            },
            onError: (err) => toast.error(moveError(err, t)),
          })
        }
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
  const friendCount = friends.data?.filter((r) => !r.me).length ?? 0

  // The board takes every touch, the page itself must not bounce or reload.
  useEffect(() => {
    const prev = document.body.style.overscrollBehavior
    document.body.style.overscrollBehavior = 'none'
    return () => {
      document.body.style.overscrollBehavior = prev
    }
  }, [])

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
          {l && (
            <>
              <MedalBadge medal={l.medal} className="shrink-0" />
              <span className="truncate">
                {l.best ? t('levels.yourBest', { count: l.best.score }) : t('levels.notPlayed')}
              </span>
            </>
          )}
        </div>
        {hasNext && (
          <Link
            to={`/levels/${language}/${number + 1}`}
            aria-label={t('levels.next')}
            title={t('levels.next')}
            className="inline-flex size-10 shrink-0 items-center justify-center rounded-md text-fg-muted hover:bg-surface-2 hover:text-fg"
          >
            <ChevronRight className="size-5" />
          </Link>
        )}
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
