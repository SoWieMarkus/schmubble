import type { TFunction } from 'i18next'

import type { GameSummary, Move, Player } from '@/api/types'

/** Name of a player as shown in lists: display name, bot name or "?". */
export function playerName(p: Player, t: TFunction): string {
  if (p.botName) return p.botName
  if (p.bot) return t(`bots.${p.bot}`)
  return p.user?.displayName ?? '?'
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
