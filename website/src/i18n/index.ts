import i18n from 'i18next'
import { initReactI18next } from 'react-i18next'

import { ApiError } from '@/api/client'
import type { Locale } from '@/api/types'

import de from './de'
import en from './en'

export const locales: Locale[] = ['de', 'en']
const storageKey = 'locale'

/** Saved choice, then the browser language, then English. */
function initialLocale(): Locale {
  try {
    const saved = localStorage.getItem(storageKey)
    if (saved === 'de' || saved === 'en') return saved
  } catch {
    // Storage blocked: fall through to the browser language.
  }
  return navigator.language.toLowerCase().startsWith('de') ? 'de' : 'en'
}

void i18n.use(initReactI18next).init({
  resources: { en: { translation: en }, de: { translation: de } },
  lng: initialLocale(),
  fallbackLng: 'en',
  interpolation: { escapeValue: false },
})

document.documentElement.lang = i18n.language

/** Switches the UI language and remembers it on this device. */
export function setLocale(locale: Locale) {
  try {
    localStorage.setItem(storageKey, locale)
  } catch {
    // Not remembered, still switched for this visit.
  }
  document.documentElement.lang = locale
  if (i18n.language !== locale) void i18n.changeLanguage(locale)
}

export function currentLocale(): Locale {
  return i18n.language === 'de' ? 'de' : 'en'
}

type ErrorCode = keyof typeof en.errors

function isErrorCode(code: string | undefined): code is ErrorCode {
  return code !== undefined && Object.hasOwn(en.errors, code)
}

/** Translates a stable error code of the API. */
export function errorCodeMessage(code: string | undefined): string {
  return i18n.t(isErrorCode(code) ? `errors.${code}` : 'errors.generic')
}

/** Translates an API error by its stable code. */
export function errorMessage(err: unknown): string {
  if (err instanceof ApiError) return errorCodeMessage(err.code)
  if (err instanceof TypeError) return i18n.t('errors.network')
  return i18n.t('errors.generic')
}

export default i18n
