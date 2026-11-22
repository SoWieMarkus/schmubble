import { useCallback, useState } from 'react'

import { useMe } from '@/api/hooks'

const STORAGE_KEY = 'levels:language'

function stored(): string | null {
  try {
    return localStorage.getItem(STORAGE_KEY)
  } catch {
    return null
  }
}

/**
 * The language whose levels are shown: the last one picked, else the UI
 * language of the account, else the first one available.
 */
export function useLevelLanguage(available: string[]): [string, (code: string) => void] {
  const me = useMe()
  const [picked, setPicked] = useState<string | null>(stored)
  const choose = useCallback((code: string) => {
    setPicked(code)
    try {
      localStorage.setItem(STORAGE_KEY, code)
    } catch {
      // Not remembered, fine for this visit.
    }
  }, [])
  const candidates = [picked, me.data?.locale, available[0]]
  const language = candidates.find((c): c is string => !!c && available.includes(c)) ?? ''
  return [language, choose]
}
