import { Bot } from 'lucide-react'

import type { BotLevel, UserSummary } from '@/api/types'
import { cn } from '@/lib/cn'
import { avatarUrl, botAvatarUrl } from '@/lib/urls'

const sizes = {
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
          className={cn(
            'absolute right-0 bottom-0 size-[28%] min-h-2.5 min-w-2.5 rounded-full ring-2 ring-surface',
            online ? 'bg-online' : 'bg-line-strong',
          )}
        />
      )}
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
  size = 'md',
  className,
}: {
  level: BotLevel
  botId?: string
  size?: keyof typeof sizes
  className?: string
}) {
  if (botId) {
    return (
      <span className={cn('relative inline-flex shrink-0', sizes[size], className)}>
        <img
          src={botAvatarUrl(botId)}
          alt=""
          className="size-full rounded-full bg-surface-2 object-cover ring-2 ring-surface"
          loading="lazy"
        />
      </span>
    )
  }
  return (
    <span
      className={cn(
        'inline-flex shrink-0 items-center justify-center rounded-full ring-2 ring-surface',
        botTones[level],
        sizes[size],
        className,
      )}
    >
      <Bot className="size-1/2" aria-hidden />
    </span>
  )
}
