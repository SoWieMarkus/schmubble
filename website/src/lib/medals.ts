import type { Medal } from '@/api/types'

/** Medals that can be earned in a level, lowest first. */
export const medals = ['bronze', 'silver', 'gold', 'champion'] as const
export type EarnedMedal = (typeof medals)[number]

export const medalText: Record<EarnedMedal, string> = {
  bronze: 'text-medal-bronze',
  silver: 'text-medal-silver',
  gold: 'text-medal-gold',
  champion: 'text-medal-champion',
}

export const medalBg: Record<EarnedMedal, string> = {
  bronze: 'bg-medal-bronze',
  silver: 'bg-medal-silver',
  gold: 'bg-medal-gold',
  champion: 'bg-medal-champion',
}

/** 0 for no medal, 4 for champion. */
export function rank(medal: Medal): number {
  return medal === 'none' ? 0 : medals.indexOf(medal) + 1
}

/** Orders of the level list, like LevelSort in the shared Kotlin code. */
export const levelSorts = ['number', 'best', 'worst'] as const
export type LevelSort = (typeof levelSorts)[number]

type Sortable = { number: number; medal: Medal; best?: unknown }

const byNumber = (a: Sortable, b: Sortable) => a.number - b.number
const unplayed = (l: Sortable) => (l.best === undefined ? 1 : 0)

const levelOrders: Record<LevelSort, (a: Sortable, b: Sortable) => number> = {
  number: byNumber,
  best: (a, b) => rank(b.medal) - rank(a.medal) || byNumber(a, b),
  worst: (a, b) => unplayed(a) - unplayed(b) || rank(a.medal) - rank(b.medal) || byNumber(a, b),
}

/**
 * The levels in the order of [sort], as a new array. Best: highest medal
 * first. Worst: played levels with the lowest medal first, levels not played
 * yet at the end. Levels with the same medal keep their number order.
 */
export function sortLevels<T extends Sortable>(levels: readonly T[], sort: LevelSort): T[] {
  return levels.toSorted(levelOrders[sort])
}

/**
 * Share of all medal points earned over the levels, 0 to 1. The best medal of
 * a level counts 1 (bronze) to 4 (champion) points, no medal 0.
 */
export function medalProgress(levels: readonly { medal: Medal }[]): number {
  if (levels.length === 0) return 0
  const points = levels.reduce((sum, l) => sum + rank(l.medal), 0)
  return points / (medals.length * levels.length)
}
