import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'

import type { LevelRanking, Medal } from '@/api/types'
import { UserAvatar } from '@/components/Avatar'
import { MedalBadge } from '@/components/Medal'
import { Spinner } from '@/components/ui'
import { cn } from '@/lib/cn'

/** A row of a ranking: levels have medals, daily challenges do not. */
type RankingRow = Omit<LevelRanking, 'medal'> & { medal?: Medal }

/**
 * Best scores of the player and their friends in a level or a daily
 * challenge. With limit set,
 * only the top rows are shown, plus the player's own row if it is further
 * down.
 */
export function FriendsRanking({
  ranking,
  limit,
  emptyText,
}: {
  ranking: RankingRow[] | undefined
  /** Shown instead of the default text when no friend played. */
  emptyText?: string
  limit?: number
}) {
  const { t } = useTranslation()
  if (!ranking) return <Spinner className="mx-auto my-4" />

  const friendsPlayed = ranking.some((r) => !r.me)
  let rows = ranking
  if (limit !== undefined && ranking.length > limit) {
    rows = ranking.slice(0, limit)
    const me = ranking.find((r) => r.me)
    if (me && !rows.includes(me)) rows = [...rows.slice(0, limit - 1), me]
  }

  return (
    <div>
      {rows.length > 0 && (
        <ol className="flex flex-col gap-1">
          {rows.map((r) => (
            <li
              key={r.user.id}
              className={cn(
                'flex items-center gap-3 rounded-md px-2 py-1.5',
                r.me && 'bg-primary-soft text-on-primary-soft',
              )}
            >
              <span className="w-6 shrink-0 text-right font-semibold text-fg-muted tabular">
                {r.rank}.
              </span>
              <UserAvatar user={r.user} size="sm" />
              <Link
                to={`/u/${r.user.username}`}
                className="min-w-0 flex-1 truncate text-left font-medium hover:underline"
              >
                {r.me ? t('levels.you') : r.user.displayName}
              </Link>
              {r.medal && <MedalBadge medal={r.medal} className="size-4" />}
              <span className="w-16 shrink-0 text-right tabular">
                {t('game.points', { count: r.score })}
              </span>
            </li>
          ))}
        </ol>
      )}
      {!friendsPlayed && (
        <p className="mt-2 text-center text-sm text-fg-muted">
          {emptyText ?? t('levels.friendsEmpty')}{' '}
          <Link to="/friends" className="font-medium text-primary-ink hover:underline">
            {t('levels.findFriends')}
          </Link>
        </p>
      )}
    </div>
  )
}
