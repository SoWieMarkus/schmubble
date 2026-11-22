import { keepPreviousData, useQuery } from '@tanstack/react-query'

import type { Placement, Preview } from '@/api/types'
import { useDebounced } from '@/lib/hooks'

export type PreviewFn = (placements: Placement[], signal?: AbortSignal) => Promise<Preview>

/**
 * Asks the server whether the draft is a legal move and what it scores.
 * Requests wait until the draft stopped changing for a moment and are cached
 * per scope (a game version, a level), so moving a tile back and forth costs
 * nothing.
 */
export function usePreview(
  scope: readonly unknown[],
  fetchPreview: PreviewFn,
  placements: Placement[],
  enabled: boolean,
) {
  const key = JSON.stringify(placements)
  const settled = useDebounced(key, 150) === key
  const active = enabled && placements.length > 0
  const query = useQuery({
    queryKey: ['preview', ...scope, key],
    queryFn: ({ signal }) => fetchPreview(placements, signal),
    enabled: active && settled,
    staleTime: Infinity,
    gcTime: 60_000,
    placeholderData: keepPreviousData,
  })
  // A result for an older draft is not shown as the answer for this one.
  const current = query.isPlaceholderData ? undefined : query.data
  return { preview: active ? current : undefined, loading: active && !current }
}
