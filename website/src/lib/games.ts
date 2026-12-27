import type { TFunction } from 'i18next'

import type { Game, GameSummary, Move, Player } from '@/api/types'

/** Name of a player as shown in lists: display name, bot name or "?". */
export function playerName(p: Player, t: TFunction): string {
  if (p.botName) return p.botName
  if (p.bot) return t(`bots.${p.bot}`)
  return p.user?.displayName ?? '?'
}

/** What a player did, like "legte HAUS". */
export function describeMove(m: Move, t: TFunction): string {
  switch (m.type) {
    case 'place':
      return t('game.moves.place', { words: m.words.map((w) => w.word).join(', ') })
    case 'exchange':
      return t('game.moves.exchange', { count: m.exchangedCount })
    case 'pass':
      return t('game.moves.pass')
    case 'forfeit':
      return t('game.moves.forfeit')
  }
  return ''
}

/** Whether the game page marks a player as online, offline or bot: every
 * other player still in a running or waiting game. */
export function showsPresence(g: Pick<Game, 'state' | 'myPlayerId'>, p: Player): boolean {
  if (p.id === g.myPlayerId || !p.active || p.inviteStatus === 'declined') return false
  return g.state === 'in_progress' || g.state === 'waiting_for_players'
}

/** The game with the online flag of userId's player set, or the same game
 * when the user does not play in it. */
export function withPresence<T extends Pick<Game, 'players'>>(
  g: T,
  userId: number,
  online: boolean,
): T {
  if (!g.players.some((p) => p.user?.id === userId && p.online !== online)) return g
  return {
    ...g,
    players: g.players.map((p) => (p.user?.id === userId ? { ...p, online } : p)),
  }
}

/** How long before the server gives up a game for the player on turn its warning shows. */
const FORFEIT_WARNING = 24 * 3600_000

/** Milliseconds until the game is given up for the player on turn, null while that is far away. */
export function forfeitWarning(
  g: Pick<Game, 'state' | 'forfeitAt'>,
  now = Date.now(),
): number | null {
  if (g.state !== 'in_progress' || !g.forfeitAt) return null
  const left = Math.max(0, new Date(g.forfeitAt).getTime() - now)
  return left <= FORFEIT_WARNING ? left : null
}

/** "5 h" or, below an hour, "12 min". */
export function timeLeft(ms: number, t: TFunction): string {
  const hours = Math.floor(ms / 3600_000)
  if (hours > 0) return t('game.timeLeft.hours', { hours })
  return t('game.timeLeft.minutes', { minutes: Math.max(1, Math.floor(ms / 60_000)) })
}

export type GameGroup = 'invitation' | 'yourTurn' | 'theirTurn' | 'waiting' | 'finished'

/** Sorts a game into the section of the dashboard it belongs to. */
export function groupOf(g: GameSummary): GameGroup {
  const me = g.players.find((p) => p.id === g.myPlayerId)
  if (g.state === 'waiting_for_players') {
    return me?.inviteStatus === 'pending' ? 'invitation' : 'waiting'
  }
  if (g.state === 'in_progress') {
    return g.currentPlayerId === g.myPlayerId ? 'yourTurn' : 'theirTurn'
  }
  return 'finished'
}

/** Outcome of a finished game for the viewer. */
export function outcomeOf(g: GameSummary): 'won' | 'lost' | 'draw' | 'abandoned' | null {
  if (g.state === 'abandoned') return 'abandoned'
  if (g.state !== 'completed') return null
  const winners = g.players.filter((p) => p.won)
  const me = winners.find((p) => p.id === g.myPlayerId)
  if (!me) return 'lost'
  return winners.length > 1 ? 'draw' : 'won'
}

/** Players that take part, without those who declined. */
export function seatedPlayers(g: GameSummary): Player[] {
  return g.players.filter((p) => p.inviteStatus !== 'declined')
}

/** Placing every tile of a full rack earns the bingo bonus (pkg/board/word.go). */
export const BINGO_TILES = 7
export const BINGO_BONUS = 50

export function isBingo(move: Move | undefined): move is Move {
  return move?.type === 'place' && move.placements.length === BINGO_TILES
}

/** The "six seven" meme number. */
export const SIX_SEVEN = 67

/** The last move scored exactly 67, or brought its player's total to exactly 67. */
export function isSixSeven(game: Pick<Game, 'lastMove' | 'players'>): boolean {
  const move = game.lastMove
  if (move?.type !== 'place') return false
  if (move.score === SIX_SEVEN) return true
  return game.players.find((p) => p.id === move.playerId)?.score === SIX_SEVEN
}
