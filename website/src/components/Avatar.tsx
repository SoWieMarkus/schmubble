import { Bot } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import type { BotLevel, UserSummary } from '@/api/types'
import { cn } from '@/lib/cn'
import { avatarUrl, botAvatarUrl } from '@/lib/urls'

const sizes = {
  xs: 'size-7',
  sm: 'size-8',
  md: 'size-10',
  lg: 'size-20',
}

/** Round avatar of a user, with an optional online dot. */
export function UserAvatar({
  user,
  size = 'md',
  online,
  className,
}: {
  user: Pick<UserSummary, 'avatar' | 'displayName'> | undefined
  size?: keyof typeof sizes
  online?: boolean
  className?: string
}) {
  const { t } = useTranslation()
  return (
    <span className={cn('relative inline-flex shrink-0', sizes[size], className)}>
      {user ? (
        <img
          src={avatarUrl(user.avatar)}
          alt=""
          className="size-full rounded-full bg-surface-2 object-cover ring-2 ring-surface"
          loading="lazy"
        />
      ) : (
        <span className="size-full rounded-full bg-surface-3" />
      )}
      {online !== undefined && (
        <span
          role="img"
          aria-label={online ? t('common.online') : t('common.offline')}
          title={online ? t('common.online') : t('common.offline')}
          className={cn(dot, online ? 'bg-online' : 'bg-line-strong')}
        />
      )}
    </span>
  )
}

/** Corner spot shared by the online dot and the bot badge. */
const dot =
  'absolute right-0 bottom-0 size-[28%] min-h-2.5 min-w-2.5 rounded-full ring-2 ring-surface'

/** Marks a bot where humans show their online dot: it is always there. */
function BotBadge() {
  const { t } = useTranslation()
  return (
    <span
      role="img"
      aria-label={t('bots.badge')}
      title={t('bots.badge')}
      className={cn(
        dot,
        'inline-flex min-h-3.5 min-w-3.5 items-center justify-center bg-surface-3 text-fg',
      )}
    >
      <Bot className="size-[75%]" aria-hidden />
    </span>
  )
}

const botTones: Record<BotLevel, string> = {
  easy: 'bg-primary-soft text-on-primary-soft',
  medium: 'bg-surface-3 text-fg',
  hard: 'bg-fg-muted text-bg',
  expert: 'bg-fg text-bg',
}

/** Avatar of a bot: its persona image, or a robot tinted by level for bots
 * of older games without a persona. */
export function BotAvatar({
  level,
  botId,
  language,
  size = 'md',
  badge = false,
  className,
}: {
  level: BotLevel
  botId?: string
  /** Language of the game: the bot may have a persona for it. */
  language?: string
  size?: keyof typeof sizes
  /** Show the bot badge in the corner, next to online dots of humans. */
  badge?: boolean
  className?: string
}) {
  if (botId) {
    return (
      <span className={cn('relative inline-flex shrink-0', sizes[size], className)}>
        <img
          src={botAvatarUrl(botId, language)}
          alt=""
          className="size-full rounded-full bg-surface-2 object-cover ring-2 ring-surface"
          loading="lazy"
        />
        {badge && <BotBadge />}
      </span>
    )
  }
  return (
    <span
      className={cn(
        'relative inline-flex shrink-0 items-center justify-center rounded-full ring-2 ring-surface',
        botTones[level],
        sizes[size],
        className,
      )}
    >
      <Bot className="size-1/2" aria-hidden />
      {badge && <BotBadge />}
    </span>
  )
}
