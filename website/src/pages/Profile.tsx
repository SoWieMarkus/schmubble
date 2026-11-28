import { Flame, Lock, Pencil } from 'lucide-react'
import { type ReactNode, Suspense, lazy, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useParams } from 'react-router'
import { toast } from 'sonner'

import { ApiError } from '@/api/client'
import { useProfile, useSelectSkin, useSkins } from '@/api/hooks'
import { UserAvatar } from '@/components/Avatar'
import { RelationAction } from '@/components/RelationAction'
import { TileBack, TileWord } from '@/components/Tile'
import { EmptyState, FullPageSpinner } from '@/components/ui'
import { errorMessage } from '@/i18n'
import { cn } from '@/lib/cn'
import { longDate } from '@/lib/format'
import { skinLabel } from '@/lib/skins'
import { canAnimate3D } from '@/lib/webgl'

const TileShowcase = lazy(() => import('@/three/TileShowcase'))

/** Grid of all skins; clicking an unlocked one selects it right away. */
function SkinPicker({ value, onChange }: { value: string; onChange: (skin: string) => void }) {
  const { t } = useTranslation()
  const skins = useSkins()
  const select = useSelectSkin()

  const pick = (name: string) => {
    if (name === value) return
    const previous = value
    onChange(name)
    select.mutate(name, {
      onError: (err) => {
        onChange(previous)
        toast.error(errorMessage(err))
      },
    })
  }

  return (
    <div>
      <h3 className="mb-2 text-sm font-medium">{t('profile.skins')}</h3>
      <ul className="flex flex-wrap gap-2">
        {(skins.data ?? []).map((s) => {
          const label = skinLabel(s.name, t)
          if (!s.unlocked) {
            return (
              <li key={s.name}>
                <Link
                  to="/progress"
                  aria-label={`${label} (${t('profile.skinLocked')})`}
                  title={`${label} · ${t('profile.skinLocked')}`}
                  className="relative flex rounded-md p-0.5 opacity-50 ring-2 ring-transparent ring-offset-2 ring-offset-surface grayscale transition hover:opacity-80 hover:grayscale-0"
                >
                  <TileBack skin={s.name} className="text-[40px]" />
                  <Lock className="absolute inset-0 m-auto size-4 text-white drop-shadow" />
                </Link>
              </li>
            )
          }
          return (
            <li key={s.name}>
              <button
                type="button"
                onClick={() => pick(s.name)}
                aria-pressed={value === s.name}
                aria-label={label}
                title={label}
                className={cn(
                  'relative flex cursor-pointer rounded-md p-0.5 ring-2 ring-offset-2 ring-offset-surface transition',
                  value === s.name ? 'ring-primary-ink' : 'ring-transparent hover:ring-line-strong',
                )}
              >
                <TileBack skin={s.name} className="text-[40px]" />
              </button>
            </li>
          )
        })}
      </ul>
    </div>
  )
}

/** A player's tile in 3D with its skin; on the own profile the skin picker. */
function TileCard({
  letter,
  skin,
  self,
  name,
}: {
  letter: string
  skin: string
  self: boolean
  name: string
}) {
  const { t } = useTranslation()
  const [three] = useState(canAnimate3D)
  const [selected, setSelected] = useState(skin)
  const shown = self ? selected : skin
  if (!three && !self) return null
  return (
    <div className="mt-6 flex flex-col items-center gap-4 py-2 sm:flex-row sm:items-start">
      {three && (
        <div className="size-40 shrink-0">
          <Suspense fallback={null}>
            <TileShowcase letter={letter} score={1} skin={shown} />
          </Suspense>
        </div>
      )}
      <div className="flex min-w-0 flex-col gap-4 text-center sm:text-left">
        <div>
          <h2 className="font-display text-xl font-semibold">
            {self ? t('profile.tile') : t('profile.tileOf', { name })}
          </h2>
          {self && <p className="mt-1 text-sm text-fg-muted">{t('profile.tileHint')}</p>}
        </div>
        {self && <SkinPicker value={selected} onChange={setSelected} />}
      </div>
    </div>
  )
}

function Stat({ label, value, sub }: { label: string; value: ReactNode; sub?: ReactNode }) {
  return (
    <div className="py-2">
      <div className="text-sm text-fg-muted">{label}</div>
      <div className="mt-1 font-display text-3xl font-semibold tabular">{value}</div>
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
          <h1 className="font-display text-3xl font-semibold tracking-tight">{p.displayName}</h1>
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

      <div className="grid grid-cols-2 gap-3 lg:grid-cols-5">
        <Stat
          label={t('profile.stats.streak')}
          value={
            <span className="inline-flex items-center gap-1.5">
              <Flame
                className={cn(
                  'size-7',
                  s.streak.current > 0 ? 'fill-medal-gold/30 text-medal-gold' : 'text-fg-subtle',
                )}
                aria-hidden
              />
              {s.streak.current}
            </span>
          }
          sub={
            <span className="text-sm text-fg-subtle tabular">
              {t('daily.streak.longest', { count: s.streak.longest })}
            </span>
          }
        />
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
      <TileCard
        key={p.username}
        letter={(p.displayName[0] ?? 'S').toUpperCase()}
        skin={p.skin}
        self={p.relation === 'self'}
        name={p.displayName}
      />
    </>
  )
}
