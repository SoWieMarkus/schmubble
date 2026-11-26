import { Check, Lock } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { toast } from 'sonner'

import { useCurrentUser, useProgress, useSelectSkin, useUpdateProfile } from '@/api/hooks'
import type { UnlockItem } from '@/api/types'
import { ResponsiveDialog } from '@/components/Dialog'
import { XPAmount, XPBar } from '@/components/LevelBadge'
import { MedalBadge } from '@/components/Medal'
import { TileBack } from '@/components/Tile'
import { Badge, Button, Card, EmptyState, FullPageSpinner, PageTitle } from '@/components/ui'
import { errorMessage } from '@/i18n'
import { cn } from '@/lib/cn'
import { medals } from '@/lib/medals'
import { levelShare } from '@/lib/progress'
import { itemLabel } from '@/lib/skins'
import { avatarUrl } from '@/lib/urls'

/** XP a medal is worth in total, as paid out by the server (pkg/level). */
const medalXP = { bronze: 20, silver: 40, gold: 60, champion: 100 } as const

/** XP of a completed game, as paid out by the server (pkg/progress). */
const gameXP = [
  { key: 'finish', xp: 10 },
  { key: 'winEasy', xp: 20 },
  { key: 'winMedium', xp: 40 },
  { key: 'winHuman', xp: 60 },
  { key: 'winHard', xp: 80 },
  { key: 'bingo', xp: 10 },
] as const

function Preview({ item, size }: { item: UnlockItem; size: 'sm' | 'lg' }) {
  if (item.kind === 'skin') {
    return <TileBack skin={item.name} className={size === 'lg' ? 'text-[88px]' : 'text-[44px]'} />
  }
  return (
    <img
      src={avatarUrl(item.name)}
      alt=""
      className={cn(
        'rounded-full bg-surface-2 object-cover',
        size === 'lg' ? 'size-24' : 'size-11',
      )}
      loading="lazy"
    />
  )
}

function ItemButton({
  item,
  inUse,
  onOpen,
}: {
  item: UnlockItem
  inUse: boolean
  onOpen: () => void
}) {
  const { t } = useTranslation()
  const label = itemLabel(item.name)
  return (
    <button
      type="button"
      onClick={onOpen}
      aria-label={
        item.unlocked ? label : `${label} (${t('progress.unlocksAt', { level: item.level })})`
      }
      title={label}
      className={cn(
        'relative flex size-16 cursor-pointer items-center justify-center rounded-lg border bg-surface transition hover:border-line-strong',
        inUse ? 'border-primary-ink' : 'border-line',
        !item.unlocked && 'opacity-60 grayscale hover:opacity-90',
      )}
    >
      <Preview item={item} size="sm" />
      {!item.unlocked && (
        <Lock className="absolute inset-0 m-auto size-4 text-white drop-shadow" aria-hidden />
      )}
    </button>
  )
}

function ItemDialog({
  item,
  inUse,
  level,
  onClose,
}: {
  item: UnlockItem | null
  inUse: boolean
  level: number
  onClose: () => void
}) {
  const { t } = useTranslation()
  const me = useCurrentUser()
  const selectSkin = useSelectSkin()
  const updateProfile = useUpdateProfile()

  if (!item) return null
  const label = itemLabel(item.name)

  const use = () => {
    const done = {
      onSuccess: () => {
        toast.success(t('progress.nowInUse', { name: label }))
        onClose()
      },
      onError: (err: Error) => toast.error(errorMessage(err)),
    }
    if (item.kind === 'skin') selectSkin.mutate(item.name, done)
    else
      updateProfile.mutate(
        { displayName: me.displayName, avatar: item.name, locale: me.locale },
        done,
      )
  }

  return (
    <ResponsiveDialog
      open
      onOpenChange={(open) => !open && onClose()}
      title={label}
      description={item.kind === 'skin' ? t('progress.skinHint') : t('progress.avatarHint')}
      footer={
        item.unlocked ? (
          <Button
            className="w-full"
            disabled={inUse}
            loading={selectSkin.isPending || updateProfile.isPending}
            onClick={use}
          >
            {inUse ? t('progress.inUse') : t('progress.use')}
          </Button>
        ) : (
          <Button className="w-full" variant="secondary" onClick={onClose}>
            {t('progress.levelsToGo', { count: item.level - level })}
          </Button>
        )
      }
    >
      <div className="flex flex-col items-center gap-3 py-2">
        <Preview item={item} size="lg" />
        {item.unlocked ? (
          <Badge tone="primary">
            <Check className="mr-1 size-3.5" />
            {t('progress.unlocked')}
          </Badge>
        ) : (
          <Badge>
            <Lock className="mr-1 size-3.5" />
            {t('progress.unlocksAt', { level: item.level })}
          </Badge>
        )}
      </div>
    </ResponsiveDialog>
  )
}

export default function ProgressPage() {
  const { t } = useTranslation()
  const me = useCurrentUser()
  const progress = useProgress()
  const [open, setOpen] = useState<{ kind: UnlockItem['kind']; name: string } | null>(null)

  if (progress.isPending) return <FullPageSpinner />
  if (progress.isError) return <EmptyState title={errorMessage(progress.error)} />

  const p = progress.data
  const inUse = (item: UnlockItem) =>
    item.kind === 'skin' ? me.skin === item.name : me.avatar === item.name
  const openItem = open ? p.items.find((i) => i.kind === open.kind && i.name === open.name) : null

  // The levels that unlock something, in order.
  const byLevel = new Map<number, UnlockItem[]>()
  for (const item of p.items) byLevel.set(item.level, [...(byLevel.get(item.level) ?? []), item])
  const levels = [...byLevel.keys()].toSorted((a, b) => a - b)

  return (
    <>
      <PageTitle action={<XPAmount amount={p.xp} plus={false} className="text-xl" />}>
        {t('progress.levelOf', { level: p.level })}
      </PageTitle>

      <Card className="mb-6">
        <XPBar share={levelShare(p)} className="h-3" />
        <p className="mt-2 text-sm text-fg-muted tabular">
          {p.nextLevelXp === 0
            ? t('progress.maxReached')
            : t('progress.toNext', { count: p.nextLevelXp - p.xp, level: p.level + 1 })}
        </p>
      </Card>

      <Card className="mb-8">
        <h2 className="font-medium">{t('progress.howTitle')}</h2>
        <p className="mt-1 text-sm text-fg-muted">{t('progress.howLevels')}</p>
        <ul className="mt-2 flex flex-wrap gap-x-5 gap-y-2">
          {medals.map((m) => (
            <li key={m} className="inline-flex items-center gap-1.5 text-sm">
              <MedalBadge medal={m} label={false} />
              {t(`levels.medals.${m}`)}
              <XPAmount amount={medalXP[m]} plus={false} className="text-fg-muted" />
            </li>
          ))}
        </ul>
        <p className="mt-4 text-sm text-fg-muted">{t('progress.howGames')}</p>
        <ul className="mt-2 flex flex-wrap gap-x-5 gap-y-2">
          {gameXP.map((g) => (
            <li key={g.key} className="inline-flex items-center gap-1.5 text-sm">
              {t(`progress.games.${g.key}`)}
              <XPAmount amount={g.xp} className="text-fg-muted" />
            </li>
          ))}
        </ul>
        <p className="mt-3 text-sm text-fg-muted">
          {t('progress.howAssists')}{' '}
          <Link
            to="/levels"
            className="font-medium text-primary-ink underline-offset-2 hover:underline"
          >
            {t('progress.toLevels')}
          </Link>
        </p>
      </Card>

      <ol className="flex flex-col gap-3">
        {levels.map((level) => (
          <li key={level} className="flex items-center gap-4">
            <span
              className={cn(
                'flex size-10 shrink-0 items-center justify-center rounded-full font-display text-lg font-semibold tabular',
                level <= p.level ? 'bg-medal-gold/20 text-fg' : 'bg-surface-2 text-fg-muted',
              )}
              aria-label={t('progress.levelOf', { level })}
            >
              {level}
            </span>
            <div className="flex flex-wrap gap-2">
              {(byLevel.get(level) ?? []).map((item) => (
                <ItemButton
                  key={`${item.kind}-${item.name}`}
                  item={item}
                  inUse={inUse(item)}
                  onOpen={() => setOpen({ kind: item.kind, name: item.name })}
                />
              ))}
            </div>
          </li>
        ))}
      </ol>

      <ItemDialog
        item={openItem ?? null}
        inUse={openItem ? inUse(openItem) : false}
        level={p.level}
        onClose={() => setOpen(null)}
      />
    </>
  )
}
