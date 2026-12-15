import type { Emote } from '@/api/types'

/** The emotes of POST /games/{id}/emote in picker order, keys as the API knows them. */
export const emotes: readonly { key: Emote; emoji: string }[] = [
  { key: 'clown', emoji: '🤡' },
  { key: 'skull', emoji: '💀' },
  { key: 'party', emoji: '🎉' },
  { key: 'smirk', emoji: '😏' },
  { key: 'fire', emoji: '🔥' },
  { key: 'hourglass', emoji: '⏳' },
  { key: 'mindblown', emoji: '🤯' },
  { key: 'muscle', emoji: '💪' },
  { key: 'hearteyes', emoji: '😍' },
]

/** The emoji of an emote key, undefined for keys this version does not know. */
export function emojiOf(key: string): string | undefined {
  return emotes.find((e) => e.key === key)?.emoji
}

/** How long a bubble stays and how long the picker rests after sending, as on the server. */
export const emoteDuration = 3000
