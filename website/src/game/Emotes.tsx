import { SmilePlus } from 'lucide-react'
import { DropdownMenu } from 'radix-ui'
import { type ReactNode, useEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { ApiError } from '@/api/client'
import { useSendEmote } from '@/api/hooks'
import type { Emote, Game } from '@/api/types'
import { IconButton } from '@/components/ui'
import { errorMessage } from '@/i18n'
import { cn } from '@/lib/cn'
import { emoteDuration, emotes } from '@/lib/emotes'
import { playerName } from '@/lib/games'

import type { ShownEmotes } from './useEmotes'
import { vibrate } from './useMoveBuilder'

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
            'pointer-events-none absolute inset-0 flex animate-emote items-center justify-center rounded-full bg-surface leading-none shadow-md ring-1 ring-line motion-reduce:animate-none',
            size === 'sm' ? 'text-lg' : 'text-2xl',
          )}
        >
          {emote.emoji}
        </span>
      )}
    </div>
  )
}

/**
 * The emotes of the other players, big over the top of the board so nobody
 * misses them while looking at their tiles. The own emote only shows on the
 * avatar. Taps go through to the board.
 */
export function EmoteBurst({
  game,
  emotes: shown,
}: {
  game: Pick<Game, 'players' | 'myPlayerId'>
  emotes: ShownEmotes
}) {
  const { t } = useTranslation()
  return (
    <div
      role="status"
      className="pointer-events-none absolute inset-x-0 top-4 z-20 flex justify-center gap-4 px-4 sm:top-8"
    >
      {game.players.map((p) => {
        const emote = shown[p.id]
        if (!emote || p.id === game.myPlayerId) return null
        return <BigEmote key={emote.id} emoji={emote.emoji} name={playerName(p, t)} />
      })}
    </div>
  )
}

function BigEmote({ emoji, name }: { emoji: string; name: string }) {
  useEffect(() => vibrate([60, 60, 60]), [])
  return (
    <div className="flex min-w-0 animate-emote-burst flex-col items-center motion-reduce:animate-none">
      <span className="flex size-24 items-center justify-center rounded-full bg-surface text-6xl leading-none shadow-overlay ring-4 ring-primary sm:size-28 sm:text-7xl">
        {emoji}
      </span>
      <span className="-mt-3 max-w-40 truncate rounded-full bg-primary px-3 py-1 text-sm font-semibold text-on-primary shadow-md">
        {name}
      </span>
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
