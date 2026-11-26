import type { TFunction } from 'i18next'

import { DEFAULT_SKIN } from './urls'

/** Readable name of a skin or avatar file, e.g. green-leoprint -> Green leoprint. */
export function itemLabel(name: string): string {
  const words = name.replace(/[-_]+/g, ' ')
  return words.charAt(0).toUpperCase() + words.slice(1)
}

/** Readable name of a skin, "Classic" for the default one. */
export function skinLabel(name: string, t: TFunction): string {
  if (name === DEFAULT_SKIN) return t('profile.skinDefault')
  return itemLabel(name)
}
