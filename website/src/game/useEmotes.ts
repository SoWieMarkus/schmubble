import { useCallback, useEffect, useRef, useState } from 'react'

import { onRealtimeEvent } from '@/api/realtime'
import { emojiOf, emoteDuration } from '@/lib/emotes'

/** Emotes shown right now, by player id. id changes with every emote so the bubble pops again. */
export type ShownEmotes = Partial<Record<number, { emoji: string; id: number }>>

/** No emotes, a stable default for components. */
export const noEmotes: ShownEmotes = {}

/**
 * The emotes of the players of a game, live from the websocket. Each one
 * shows for a few seconds. show adds one directly, for the player's own.
 */
export function useEmotes(gameId: number) {
  const [shown, setShown] = useState<ShownEmotes>(noEmotes)
  const timers = useRef(new Map<number, ReturnType<typeof setTimeout>>())
  const counter = useRef(0)

  const show = useCallback((playerId: number, emote: string) => {
    const emoji = emojiOf(emote)
    if (!emoji) return
    counter.current += 1
    const id = counter.current
    setShown((s) => ({ ...s, [playerId]: { emoji, id } }))
    clearTimeout(timers.current.get(playerId))
    timers.current.set(
      playerId,
      setTimeout(() => {
        timers.current.delete(playerId)
        setShown((s) => {
          const next = { ...s }
          delete next[playerId]
          return next
        })
      }, emoteDuration),
    )
  }, [])

  useEffect(() => {
    const stop = onRealtimeEvent((e) => {
      if (e.type === 'emote' && e.data.gameId === gameId) show(e.data.playerId, e.data.emote)
    })
    return () => {
      stop()
    }
  }, [gameId, show])

  useEffect(() => {
    const pending = timers.current
    return () => {
      for (const timer of pending.values()) clearTimeout(timer)
    }
  }, [])

  return { shown, show }
}
