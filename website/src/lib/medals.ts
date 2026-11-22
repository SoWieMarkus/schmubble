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
