import { SmilePlus } from 'lucide-react'
import { DropdownMenu } from 'radix-ui'
import { type ReactNode, useEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { ApiError } from '@/api/client'
import { useSendEmote } from '@/api/hooks'
import type { Emote } from '@/api/types'
import { IconButton } from '@/components/ui'
import { errorMessage } from '@/i18n'
import { cn } from '@/lib/cn'
import { emoteDuration, emotes } from '@/lib/emotes'

import type { ShownEmotes } from './useEmotes'

/** An avatar with the bubble of the player's current emote over it. */
export function WithEmote({
  emote,
  size = 'md',
  children,
}: {
  emote?: ShownEmotes[number]
  size?: 'sm' | 'md'
  children: ReactNode
}) {
  return (
    <div className="relative shrink-0">
      {children}
      {emote && (
        <span
          key={emote.id}
          role="img"
          aria-label={emote.emoji}
          className={cn(
            'pointer-events-none absolute inset-0 flex animate-emote items-center justify-center rounded-full bg-surface leading-none shadow-md ring-1 ring-line',
            size === 'sm' ? 'text-lg' : 'text-2xl',
          )}
        >
          {emote.emoji}
        </span>
      )}
    </div>
  )
}

/** Opens the emote grid and sends the chosen one to the other players. */
export function EmoteButton({
  gameId,
  onSent,
  className,
}: {
  gameId: number
  /** Called right away with the chosen emote, to show it on the own avatar. */
  onSent: (emote: Emote) => void
  className?: string
}) {
  const { t } = useTranslation()
  const send = useSendEmote(gameId)
  const [resting, setResting] = useState(false)
  const rest = useRef<ReturnType<typeof setTimeout>>(undefined)
  useEffect(() => () => clearTimeout(rest.current), [])

  const pick = (emote: Emote) => {
    onSent(emote)
    setResting(true)
    clearTimeout(rest.current)
    rest.current = setTimeout(() => setResting(false), emoteDuration)
    send.mutate(emote, {
      onError: (err) => {
        // Too fast only happens when clocks drift apart, the bubble showed anyway.
        if (err instanceof ApiError && err.status === 429) return
        toast.error(errorMessage(err))
      },
    })
  }

  return (
    <DropdownMenu.Root>
      <DropdownMenu.Trigger asChild>
        <IconButton label={t('game.emotes.send')} disabled={resting} className={className}>
          <SmilePlus className="size-5" />
        </IconButton>
      </DropdownMenu.Trigger>
      <DropdownMenu.Portal>
        <DropdownMenu.Content
          align="end"
          sideOffset={6}
          className="z-50 grid grid-cols-3 gap-1 rounded-lg border border-line bg-surface p-1.5 shadow-overlay"
        >
          {emotes.map((e) => (
            <DropdownMenu.Item
              key={e.key}
              aria-label={t(`game.emotes.names.${e.key}`)}
              onSelect={() => pick(e.key)}
              className="flex size-12 cursor-pointer items-center justify-center rounded-md text-2xl outline-none select-none data-highlighted:bg-surface-2"
            >
              {e.emoji}
            </DropdownMenu.Item>
          ))}
        </DropdownMenu.Content>
      </DropdownMenu.Portal>
    </DropdownMenu.Root>
  )
}
