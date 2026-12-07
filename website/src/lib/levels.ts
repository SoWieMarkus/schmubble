import { useCallback, useState } from 'react'

import { useMe } from '@/api/hooks'
import { type LevelSort, levelSorts } from '@/lib/medals'

function stored(key: string): string | null {
  try {
    return localStorage.getItem(key)
  } catch {
    return null
  }
}

/**
 * A language picked from tabs: the last one picked (kept under [key]), else
 * [prefer], else the UI language of the account, else the first one
 * available.
 */
export function useStoredLanguage(
  key: string,
  available: string[],
  prefer?: string,
): [string, (code: string) => void] {
  const me = useMe()
  const [remembered] = useState<string | null>(() => stored(key))
  const [clicked, setClicked] = useState<string | null>(null)
  const choose = useCallback(
    (code: string) => {
      setClicked(code)
      try {
        localStorage.setItem(key, code)
      } catch {
        // Not remembered, fine for this visit.
      }
    },
    [key],
  )
  const candidates = [clicked, remembered, prefer, me.data?.locale, available[0]]
  const language = candidates.find((c): c is string => !!c && available.includes(c)) ?? ''
  return [language, choose]
}

/** The language whose levels are shown, see useStoredLanguage. */
export function useLevelLanguage(available: string[]): [string, (code: string) => void] {
  return useStoredLanguage('levels:language', available)
}

/** The order of the level list, remembered in this browser. */
export function useLevelSort(): [LevelSort, (sort: LevelSort) => void] {
  const key = 'levels:sort'
  const [sort, setSort] = useState<LevelSort>(() => {
    const value = stored(key)
    return levelSorts.find((s) => s === value) ?? 'number'
  })
  const choose = useCallback((next: LevelSort) => {
    setSort(next)
    try {
      localStorage.setItem(key, next)
    } catch {
      // Not remembered, fine for this visit.
    }
  }, [])
  return [sort, choose]
}
