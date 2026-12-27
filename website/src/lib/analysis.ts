import type { BoardTile, Move, MoveAnalysis } from '@/api/types'

/** The tiles on the board before the move at [turn]. */
export function tilesBefore(moves: Move[], turn: number): BoardTile[] {
  return moves.filter((m) => m.turnNumber < turn).flatMap((m) => m.placements)
}

export interface PlayerSummary {
  playerId: number
  /** Points of the analyzed moves. */
  played: number
  /** Points the best moves would have scored. */
  possible: number
  /** played of possible, 0 to 100 also when a word has left the dictionary since; null when no word was ever possible. */
  percent: number | null
  /** The move that left the most points, null when every move was the best one. */
  missed: { turn: number; points: number } | null
}

/**
 * How close every player came to the best moves, in the order they moved
 * first. A swap or a pass counts as a move without points. Moves without an
 * analysis are left out.
 */
export function summarize(
  moves: Move[],
  analysis: (turn: number) => MoveAnalysis | undefined,
): PlayerSummary[] {
  const players = new Map<number, PlayerSummary>()
  for (const m of moves) {
    const a = m.analyzable ? analysis(m.turnNumber) : undefined
    if (!a) continue
    let s = players.get(m.playerId)
    if (!s) {
      s = { playerId: m.playerId, played: 0, possible: 0, percent: null, missed: null }
      players.set(m.playerId, s)
    }
    const best = a.best?.score ?? 0
    s.played += m.score
    s.possible += best
    s.percent = s.possible > 0 ? Math.min(100, Math.round((s.played / s.possible) * 100)) : null
    const points = best - m.score
    if (points > (s.missed?.points ?? 0)) s.missed = { turn: m.turnNumber, points }
  }
  return [...players.values()]
}
