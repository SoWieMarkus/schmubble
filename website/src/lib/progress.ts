import type { Progress } from '@/api/types'

/** Share of the current level done, 0 to 1. 1 at the highest level. */
export function levelShare(p: Pick<Progress, 'xp' | 'levelStartXp' | 'nextLevelXp'>): number {
  if (p.nextLevelXp <= p.levelStartXp) return 1
  return Math.min(1, Math.max(0, (p.xp - p.levelStartXp) / (p.nextLevelXp - p.levelStartXp)))
}
