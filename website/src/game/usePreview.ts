import { keepPreviousData, useQuery } from '@tanstack/react-query'

import { previewMove } from '@/api/hooks'
import type { Placement } from '@/api/types'
import { useDebounced } from '@/lib/hooks'

/**
 * Asks the server whether the draft is a legal move and what it scores.
 * Requests wait until the draft stopped changing for a moment and are cached
 * per game version, so moving a tile back and forth costs nothing.
 */
export function usePreview(
  gameId: number,
  version: number,
  placements: Placement[],
  enabled: boolean,
) {
  const key = JSON.stringify(placements)
  const settled = useDebounced(key, 150) === key
  const active = enabled && placements.length > 0
  const query = useQuery({
    queryKey: ['preview', gameId, version, key],
    queryFn: ({ signal }) => previewMove(gameId, placements, signal),
    enabled: active && settled,
    staleTime: Infinity,
    gcTime: 60_000,
    placeholderData: keepPreviousData,
  })
  // A result for an older draft is not shown as the answer for this one.
  const current = query.isPlaceholderData ? undefined : query.data
  return { preview: active ? current : undefined, loading: active && !current }
}
