import { useCallback, useState } from 'react'

import { useMe } from '@/api/hooks'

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
