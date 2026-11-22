import { Crown, Medal as MedalIcon } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import type { Medal } from '@/api/types'
import { cn } from '@/lib/cn'
import { medalText } from '@/lib/medals'

/** The icon of a medal. "none" draws a faint outline as a placeholder. */
export function MedalBadge({
  medal,
  className,
  label = true,
}: {
  medal: Medal
  className?: string
  /** Give the icon an accessible name. Off when text next to it says it. */
  label?: boolean
}) {
  const { t } = useTranslation()
  const Icon = medal === 'champion' ? Crown : MedalIcon
  return (
    <Icon
      className={cn(
        'size-5 shrink-0',
        medal === 'none' ? 'text-fg-subtle/40' : medalText[medal],
        className,
      )}
      strokeWidth={medal === 'none' ? 1.5 : 2.25}
      role={label ? 'img' : undefined}
      aria-label={label ? t(`levels.medals.${medal}`) : undefined}
      aria-hidden={label ? undefined : true}
    />
  )
}
