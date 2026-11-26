import { Check } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { toast } from 'sonner'

import { useCurrentUser, useSelectSkin, useShop, useUnlock, useUpdateProfile } from '@/api/hooks'
import type { ShopItem } from '@/api/types'
import { CoinAmount } from '@/components/Coins'
import { ResponsiveDialog } from '@/components/Dialog'
import { MedalBadge } from '@/components/Medal'
import { TileBack } from '@/components/Tile'
import {
  Badge,
  Button,
  Card,
  EmptyState,
  FullPageSpinner,
  PageTitle,
  SectionTitle,
} from '@/components/ui'
import { errorMessage } from '@/i18n'
import { cn } from '@/lib/cn'
import { medals } from '@/lib/medals'
import { itemLabel } from '@/lib/skins'
import { avatarUrl } from '@/lib/urls'

/** Coins a medal is worth in total, as paid out by the server. */
const medalCoins = { bronze: 1, silver: 2, gold: 3, champion: 5 } as const

function Preview({ item, size }: { item: ShopItem; size: 'sm' | 'lg' }) {
  if (item.kind === 'skin') {
    return <TileBack skin={item.name} className={size === 'lg' ? 'text-[88px]' : 'text-[56px]'} />
  }
  return (
    <img
      src={avatarUrl(item.name)}
      alt=""
      className={cn(
        'rounded-full bg-surface-2 object-cover',
        size === 'lg' ? 'size-24' : 'size-14',
      )}
      loading="lazy"
    />
  )
}

function ItemCard({ item, inUse, onOpen }: { item: ShopItem; inUse: boolean; onOpen: () => void }) {
  const { t } = useTranslation()
  return (
    <li>
      <button
        type="button"
        onClick={onOpen}
        className={cn(
          'flex w-full cursor-pointer flex-col items-center gap-2 rounded-lg border bg-surface p-3 transition-colors hover:border-line-strong',
          inUse ? 'border-primary-ink' : 'border-line',
        )}
      >
        <span className="flex h-16 items-center">
          <Preview item={item} size="sm" />
        </span>
        <span className="w-full truncate text-sm font-medium">{itemLabel(item.name)}</span>
        {item.owned ? (
          <Badge tone={inUse ? 'primary' : 'neutral'}>
            {inUse ? t('shop.inUse') : t('shop.owned')}
          </Badge>
        ) : (
          <CoinAmount amount={item.price} className="h-6 text-sm" />
        )}
      </button>
    </li>
  )
}

function ItemDialog({
  item,
  coins,
  inUse,
  onClose,
}: {
  item: ShopItem | null
  coins: number
  inUse: boolean
  onClose: () => void
}) {
  const { t } = useTranslation()
  const me = useCurrentUser()
  const unlock = useUnlock()
  const selectSkin = useSelectSkin()
  const updateProfile = useUpdateProfile()

  if (!item) return null
  const missing = item.price - coins
  const label = itemLabel(item.name)

  const buy = () =>
    unlock.mutate(
      { kind: item.kind, name: item.name },
      {
        onSuccess: () => toast.success(t('shop.unlocked', { name: label })),
        onError: (err) => toast.error(errorMessage(err)),
      },
    )

  const use = () => {
    const done = {
      onSuccess: () => {
        toast.success(t('shop.nowInUse', { name: label }))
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

  let footer
  if (item.owned) {
    footer = (
      <Button
        className="w-full"
        disabled={inUse}
        loading={selectSkin.isPending || updateProfile.isPending}
        onClick={use}
      >
        {inUse ? t('shop.inUse') : t('shop.use')}
      </Button>
    )
  } else {
    footer = (
      <Button className="w-full" disabled={missing > 0} loading={unlock.isPending} onClick={buy}>
        {missing > 0 ? t('shop.missing', { count: missing }) : t('shop.buy', { price: item.price })}
      </Button>
    )
  }

  return (
    <ResponsiveDialog
      open
      onOpenChange={(open) => !open && onClose()}
      title={label}
      description={item.kind === 'skin' ? t('shop.skinHint') : t('shop.avatarHint')}
      footer={footer}
    >
      <div className="flex flex-col items-center gap-3 py-2">
        <Preview item={item} size="lg" />
        {item.owned ? (
          <Badge tone="primary">
            <Check className="mr-1 size-3.5" />
            {t('shop.owned')}
          </Badge>
        ) : (
          <CoinAmount amount={item.price} className="text-lg" />
        )}
      </div>
    </ResponsiveDialog>
  )
}

export default function Shop() {
  const { t } = useTranslation()
  const me = useCurrentUser()
  const shop = useShop()
  const [open, setOpen] = useState<{ kind: ShopItem['kind']; name: string } | null>(null)

  if (shop.isPending) return <FullPageSpinner />
  if (shop.isError) return <EmptyState title={errorMessage(shop.error)} />

  const { coins, items } = shop.data
  const inUse = (item: ShopItem) =>
    item.kind === 'skin' ? me.skin === item.name : me.avatar === item.name
  const openItem = open ? items.find((i) => i.kind === open.kind && i.name === open.name) : null
  const sections = [
    { kind: 'skin' as const, title: t('shop.skins') },
    { kind: 'avatar' as const, title: t('shop.avatars') },
  ]

  return (
    <>
      <PageTitle action={<CoinAmount amount={coins} className="text-xl" />}>
        {t('shop.title')}
      </PageTitle>

      <Card className="mb-6">
        <p className="text-fg-muted">{t('shop.intro')}</p>
        <ul className="mt-3 flex flex-wrap gap-x-5 gap-y-2">
          {medals.map((m) => (
            <li key={m} className="inline-flex items-center gap-1.5 text-sm">
              <MedalBadge medal={m} label={false} />
              {t(`levels.medals.${m}`)}
              <CoinAmount amount={medalCoins[m]} className="text-fg-muted" />
            </li>
          ))}
        </ul>
        <p className="mt-3 text-sm text-fg-muted">
          {t('shop.improve')}{' '}
          <Link
            to="/levels"
            className="font-medium text-primary-ink underline-offset-2 hover:underline"
          >
            {t('shop.toLevels')}
          </Link>
        </p>
      </Card>

      {sections.map((section) => {
        const list = items.filter((i) => i.kind === section.kind)
        if (list.length === 0) return null
        return (
          <section key={section.kind} className="mb-8">
            <SectionTitle count={list.filter((i) => i.owned).length}>{section.title}</SectionTitle>
            <ul className="grid grid-cols-2 gap-3 sm:grid-cols-4 lg:grid-cols-5">
              {list.map((item) => (
                <ItemCard
                  key={item.name}
                  item={item}
                  inUse={inUse(item)}
                  onOpen={() => setOpen({ kind: item.kind, name: item.name })}
                />
              ))}
            </ul>
          </section>
        )
      })}

      <ItemDialog
        item={openItem ?? null}
        coins={coins}
        inUse={openItem ? inUse(openItem) : false}
        onClose={() => setOpen(null)}
      />
    </>
  )
}
