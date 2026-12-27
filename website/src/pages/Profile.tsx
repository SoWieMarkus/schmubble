import { Flame, Lock, Pencil } from 'lucide-react'
import { type ReactNode, Suspense, lazy, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useParams } from 'react-router'
import { toast } from 'sonner'

import { ApiError } from '@/api/client'
import {
  useAvatars,
  useCurrentUser,
  useProfile,
  useProgress,
  useSelectSkin,
  useSkins,
  useUpdateProfile,
} from '@/api/hooks'
import type { UnlockItem } from '@/api/types'
import { UserAvatar } from '@/components/Avatar'
import { XPAmount, XPBar } from '@/components/LevelBadge'
import { RelationAction } from '@/components/RelationAction'
import { TileBack, TileWord } from '@/components/Tile'
import { EmptyState, FullPageSpinner } from '@/components/ui'
import { errorMessage } from '@/i18n'
import { cn } from '@/lib/cn'
import { longDate } from '@/lib/format'
import { levelShare } from '@/lib/progress'
import { skinLabel } from '@/lib/skins'
import { DEFAULT_AVATAR, avatarUrl } from '@/lib/urls'
import { canAnimate3D } from '@/lib/webgl'

const TileShowcase = lazy(() => import('@/three/TileShowcase'))

/** The level at which the logged in user unlocks an item, from the progress. */
function useUnlockLevel() {
  const progress = useProgress()
  return (kind: UnlockItem['kind'], name: string) =>
    progress.data?.items.find((i) => i.kind === kind && i.name === name)?.level
}

/** Lock with the unlock level over a locked skin or avatar. */
function LockedMark({ level }: { level?: number }) {
  return (
    <span className="absolute inset-0 m-auto flex items-center justify-center gap-0.5 text-[11px] font-semibold text-white tabular drop-shadow">
      <Lock className="size-3.5" aria-hidden />
      {level}
    </span>
  )
}

/** Avatars of the logged in user; clicking an unlocked one selects it right away. */
function AvatarPicker() {
  const { t } = useTranslation()
  const me = useCurrentUser()
  const avatars = useAvatars()
  const progress = useProgress()
  const update = useUpdateProfile()
  const unlockLevel = useUnlockLevel()
  const [selected, setSelected] = useState(me.avatar)

  // The default and the current avatar can always be picked, others unlock
  // with levels. Until the progress loaded nothing is shown as locked.
  const owned = (name: string) =>
    name === DEFAULT_AVATAR ||
    name === me.avatar ||
    !progress.data ||
    progress.data.items.some((i) => i.kind === 'avatar' && i.name === name && i.unlocked)

  const pick = (name: string) => {
    if (name === selected) return
    const previous = selected
    setSelected(name)
    update.mutate(
      { displayName: me.displayName, avatar: name, locale: me.locale },
      {
        onError: (err) => {
          setSelected(previous)
          toast.error(errorMessage(err))
        },
      },
    )
  }

  if ((avatars.data ?? []).length < 2) return null
  return (
    <div>
      <h3 className="mb-2 text-sm font-medium">{t('profile.avatar')}</h3>
      <ul className="flex flex-wrap gap-2">
        {(avatars.data ?? []).map((name) => {
          if (!owned(name)) {
            const level = unlockLevel('avatar', name)
            return (
              <li
                key={name}
                title={t('progress.unlocksAt', { level })}
                aria-label={`${name} (${t('progress.unlocksAt', { level })})`}
                className="relative size-12 overflow-hidden rounded-full opacity-50 grayscale"
              >
                <img src={avatarUrl(name)} alt="" className="size-full object-cover" />
                <LockedMark level={level} />
              </li>
            )
          }
          return (
            <li key={name}>
              <button
                type="button"
                onClick={() => pick(name)}
                aria-pressed={selected === name}
                aria-label={name}
                title={name}
                className={cn(
                  'size-12 cursor-pointer overflow-hidden rounded-full ring-2 ring-offset-2 ring-offset-surface transition',
                  selected === name
                    ? 'ring-primary-ink'
                    : 'ring-transparent hover:ring-line-strong',
                )}
              >
                <img src={avatarUrl(name)} alt="" className="size-full object-cover" />
              </button>
            </li>
          )
        })}
      </ul>
    </div>
  )
}

/** Level and XP bar of the logged in user. */
function LevelCard() {
  const { t } = useTranslation()
  const progress = useProgress()
  if (!progress.data) return null
  const p = progress.data
  return (
    <div className="mb-6">
      <div className="mb-2 flex items-baseline justify-between gap-3">
        <span className="font-display text-xl font-semibold">
          {t('progress.levelOf', { level: p.level })}
        </span>
        <XPAmount amount={p.xp} plus={false} />
      </div>
      <XPBar share={levelShare(p)} className="h-3" />
      <p className="mt-2 text-sm text-fg-muted tabular">
        {p.nextLevelXp === 0
          ? t('progress.maxReached')
          : t('progress.toNext', {
              count: p.nextLevelXp - p.xp,
              level: p.level + 1,
            })}
      </p>
    </div>
  )
}

/** Grid of all skins; clicking an unlocked one selects it right away. */
function SkinPicker({ value, onChange }: { value: string; onChange: (skin: string) => void }) {
  const { t } = useTranslation()
  const skins = useSkins()
  const select = useSelectSkin()
  const unlockLevel = useUnlockLevel()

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
            const level = unlockLevel('skin', s.name)
            const locked = level ? t('progress.unlocksAt', { level }) : label
            return (
              <li
                key={s.name}
                aria-label={`${label} (${locked})`}
                title={`${label} · ${locked}`}
                className="relative flex rounded-md p-0.5 opacity-50 grayscale"
              >
                <TileBack skin={s.name} className="text-[40px]" />
                <LockedMark level={level} />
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

/**
 * A number of the stats. On phones a centered card like the centered header
 * above it, from sm on plain and left aligned.
 */
function Stat({
  label,
  value,
  sub,
  className,
}: {
  label: string
  value: ReactNode
  sub?: ReactNode
  className?: string
}) {
  return (
    <div
      className={cn(
        'flex flex-col items-center rounded-lg border border-line bg-surface px-3 py-3 text-center',
        'sm:items-start sm:border-0 sm:bg-transparent sm:px-0 sm:py-2 sm:text-left',
        className,
      )}
    >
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
          {/* The own level has its card with the XP bar below. */}
          {p.relation !== 'self' && p.level > 0 && (
            <p className="mt-1 text-sm font-semibold text-primary-ink">
              {t('progress.levelOf', { level: p.level })}
            </p>
          )}
          <p className="mt-1 text-sm text-fg-subtle">
            {t('profile.member', { date: longDate(p.createdAt) })}
          </p>
          {p.relation === 'self' && (
            <div className="mt-4 flex justify-center sm:justify-start">
              <AvatarPicker />
            </div>
          )}
        </div>
        {p.relation === 'self' ? (
          <Link
            to="/settings/account"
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

      {p.relation === 'self' && <LevelCard />}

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
        {/* The fifth stat would stand alone in two columns, so it takes the whole row. */}
        <Stat
          className="col-span-2 lg:col-span-1"
          label={t('profile.stats.bestMove')}
          value={s.bestMoveScore}
          sub={
            s.bestMoveWord ? (
              <TileWord
                word={s.bestMoveWord}
                className="flex-wrap justify-center text-[22px] sm:justify-start"
              />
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
