import { Check, Star } from 'lucide-react'
import { type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'

import type { DailyChallenge, DailyRanking, UserSummary } from '@/api/types'
import { UserAvatar } from '@/components/Avatar'
import { Spinner } from '@/components/ui'
import { cn } from '@/lib/cn'

/** Whose move the board shows: the best possible one or that of a user. */
export type ShownMove = 'best' | number

function Row({
  rank,
  avatar,
  name,
  word,
  score,
  found,
  selected,
  onSelect,
}: {
  rank?: number
  avatar: ReactNode
  name: string
  /** The main word, missing when it is not known. */
  word?: string
  /** Missing when the player did not play. */
  score?: number
  /** The player found the best possible move. */
  found?: boolean
  selected: boolean
  /** Missing when there is no move to show. */
  onSelect?: () => void
}) {
  const { t } = useTranslation()
  return (
    <li>
      <button
        type="button"
        onClick={onSelect}
        disabled={!onSelect}
        aria-pressed={selected}
        className={cn(
          'flex w-full items-center gap-3 rounded-md px-2 py-1.5 text-left transition-colors',
          onSelect && 'cursor-pointer',
          selected ? 'bg-primary-soft text-on-primary-soft' : onSelect && 'hover:bg-surface-2',
        )}
      >
        <span
          className={cn(
            'w-6 shrink-0 text-right text-sm font-semibold tabular',
            !selected && 'text-fg-muted',
          )}
        >
          {rank !== undefined && `${rank}.`}
        </span>
        {avatar}
        <span className="min-w-0 flex-1">
          <span className={cn('block truncate text-sm', !selected && 'text-fg-muted')}>{name}</span>
          {score === undefined ? (
            <span className="block truncate text-fg-subtle">{t('daily.notPlayed')}</span>
          ) : (
            <span className="block truncate font-semibold">{word?.toUpperCase() ?? '–'}</span>
          )}
        </span>
        {found && (
          <Check
            className="size-4 shrink-0 text-primary-ink"
            aria-label={t('daily.result.solution')}
          />
        )}
        {score !== undefined && (
          <span className="shrink-0 text-right font-medium tabular">
            {t('game.points', { count: score })}
          </span>
        )}
      </button>
    </li>
  )
}

/**
 * The result of a daily challenge that is over, in one list: the best
 * possible move, mine and those of my friends, best first. A tap on a row
 * shows its move on the board.
 */
export function DailyResults({
  challenge,
  ranking,
  error,
  me,
  selected,
  onSelect,
}: {
  challenge: DailyChallenge
  /** Me and my friends, undefined while loading. */
  ranking: DailyRanking[] | undefined
  /** Why the ranking could not be loaded. */
  error?: string
  me: Pick<UserSummary, 'id' | 'avatar' | 'displayName'>
  selected: ShownMove
  onSelect: (move: ShownMove) => void
}) {
  const { t } = useTranslation()
  const { solution, best, result, players } = challenge
  const mine = ranking?.find((r) => r.me)
  const friends = ranking?.filter((r) => !r.me)
  const found = (score: number) => solution !== undefined && score >= solution.score

  const foundBest = best !== undefined && found(best.score)
  let standing: string
  if (foundBest) {
    // How rare that was says more than a rank shared with everyone who found it.
    standing = t('daily.result.found')
    if (result?.foundBest !== undefined)
      standing += ` ${t('daily.result.foundBy', { percent: result.foundBest })}`
  } else if (result) {
    standing = t('daily.result.rank', { rank: result.rank, players })
    // "Better than 0 %" helps nobody.
    if (result.betterThan > 0)
      standing += ` · ${t('daily.result.betterThan', { percent: result.betterThan })}`
  } else standing = t('daily.result.players', { count: players })

  return (
    <div>
      <p
        className={cn(
          'px-2 pb-2 text-sm tabular',
          foundBest ? 'font-medium text-primary-ink' : 'text-fg-muted',
        )}
      >
        {standing}
      </p>
      <ul className="flex flex-col gap-0.5">
        {solution && (
          <Row
            avatar={
              <span className="inline-flex size-8 shrink-0 items-center justify-center rounded-full bg-medal-gold/15 text-medal-gold">
                <Star className="size-4" strokeWidth={2.25} aria-hidden />
              </span>
            }
            name={t('daily.result.solution')}
            word={solution.words[0]}
            score={solution.score}
            selected={selected === 'best'}
            onSelect={() => onSelect('best')}
          />
        )}
        <Row
          rank={mine?.rank}
          avatar={<UserAvatar user={me} size="sm" />}
          name={t('levels.you')}
          word={mine?.words[0]}
          score={best?.score}
          found={foundBest}
          selected={selected === me.id}
          onSelect={best && (() => onSelect(me.id))}
        />
        {friends?.map((r) => (
          <Row
            key={r.user.id}
            rank={r.rank}
            avatar={<UserAvatar user={r.user} size="sm" />}
            name={r.user.displayName}
            word={r.words[0]}
            score={r.score}
            found={found(r.score)}
            selected={selected === r.user.id}
            onSelect={r.placements.length > 0 ? () => onSelect(r.user.id) : undefined}
          />
        ))}
      </ul>
      {!friends &&
        (error ? (
          <p className="my-4 text-center text-sm text-danger">{error}</p>
        ) : (
          <Spinner className="mx-auto my-4" />
        ))}
      {friends?.length === 0 && (
        <p className="mt-2 px-2 text-center text-sm text-fg-muted">
          {t('daily.result.friendsEmpty')}{' '}
          <Link to="/friends" className="font-medium text-primary-ink hover:underline">
            {t('levels.findFriends')}
          </Link>
        </p>
      )}
    </div>
  )
}
