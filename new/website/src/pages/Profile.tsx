import { Pencil } from 'lucide-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useParams } from 'react-router'

import { ApiError } from '@/api/client'
import { useProfile } from '@/api/hooks'
import { UserAvatar } from '@/components/Avatar'
import { RelationAction } from '@/components/RelationAction'
import { TileWord } from '@/components/Tile'
import { EmptyState, FullPageSpinner } from '@/components/ui'
import { errorMessage } from '@/i18n'
import { longDate } from '@/lib/format'

function Stat({ label, value, sub }: { label: string; value: ReactNode; sub?: ReactNode }) {
  return (
    <div className="rounded-lg border border-line bg-surface p-4">
      <div className="text-sm text-fg-muted">{label}</div>
      <div className="mt-1 font-serif text-3xl font-semibold tabular">{value}</div>
      {sub && <div className="mt-2">{sub}</div>}
    </div>
  )
}

export default function Profile() {
  const { t } = useTranslation()
  const { username = '' } = useParams()
  const profile = useProfile(username)

  if (profile.isPending) return <FullPageSpinner />
  if (profile.isError) {
    const notFound = profile.error instanceof ApiError && profile.error.status === 404
    return (
      <EmptyState title={notFound ? t('errors.user_not_found') : errorMessage(profile.error)} />
    )
  }

  const p = profile.data
  const s = p.stats
  return (
    <>
      <div className="mb-8 flex flex-col items-center gap-4 text-center sm:flex-row sm:text-left">
        <UserAvatar user={p} size="lg" className="size-24" />
        <div className="flex-1">
          <h1 className="font-serif text-3xl font-semibold tracking-tight">{p.displayName}</h1>
          <p className="text-fg-muted">@{p.username}</p>
          <p className="mt-1 text-sm text-fg-subtle">
            {t('profile.member', { date: longDate(p.createdAt) })}
          </p>
        </div>
        {p.relation === 'self' ? (
          <Link
            to="/settings"
            className="inline-flex h-9 items-center gap-2 rounded-md border border-line bg-surface px-3 text-sm font-medium hover:bg-surface-2"
          >
            <Pencil className="size-4" />
            {t('profile.edit')}
          </Link>
        ) : (
          <div className="flex flex-col items-center gap-2 sm:items-end">
            {p.relation === 'incoming' && (
              <span className="text-sm text-fg-muted">{t('profile.relation.incoming')}</span>
            )}
            <RelationAction user={p} relation={p.relation} />
          </div>
        )}
      </div>

      <div className="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <Stat label={t('profile.stats.finished')} value={s.gamesFinished} />
        <Stat
          label={t('profile.stats.won')}
          value={s.gamesWon}
          sub={
            s.gamesFinished > 0 && (
              <span className="text-sm text-fg-subtle tabular">
                {Math.round((s.gamesWon / s.gamesFinished) * 100)} %
              </span>
            )
          }
        />
        <Stat label={t('profile.stats.bestGame')} value={s.bestGameScore} />
        <Stat
          label={t('profile.stats.bestMove')}
          value={s.bestMoveScore}
          sub={
            s.bestMoveWord ? (
              <TileWord word={s.bestMoveWord} className="flex-wrap text-[22px]" />
            ) : (
              <span className="text-sm text-fg-subtle">{t('profile.noBestMove')}</span>
            )
          }
        />
      </div>
    </>
  )
}
