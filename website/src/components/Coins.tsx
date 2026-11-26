import { Coins as CoinsIcon } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'

import { cn } from '@/lib/cn'

/** A coin amount with the coin icon, e.g. for prices. */
export function CoinAmount({ amount, className }: { amount: number; className?: string }) {
  const { t } = useTranslation()
  return (
    <span
      className={cn('inline-flex items-center gap-1 font-semibold tabular', className)}
      aria-label={t('shop.coins', { count: amount })}
    >
      <CoinsIcon className="size-4 text-medal-gold" strokeWidth={2.25} aria-hidden />
      {amount}
    </span>
  )
}

/** The balance of the logged in user in the header, links to the shop. */
export function CoinBadge({ coins }: { coins: number }) {
  const { t } = useTranslation()
  return (
    <Link
      to="/shop"
      title={t('shop.title')}
      className="inline-flex h-8 items-center rounded-full bg-surface-2 px-3 text-sm text-fg transition-colors hover:bg-surface-3"
    >
      <CoinAmount amount={coins} />
    </Link>
  )
}
