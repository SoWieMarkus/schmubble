export function avatarUrl(name: string): string {
  return `/api/v1/avatars/${encodeURIComponent(name)}`
}

/** The image of a tile skin. The default skin has none, it is drawn in CSS. */
export function skinUrl(name: string): string {
  return `/api/v1/skins/${encodeURIComponent(name)}`
}

export const DEFAULT_SKIN = 'default'
export const DEFAULT_AVATAR = 'default'

/** The avatar of a bot; with a game language, that of its persona for it. */
export function botAvatarUrl(id: string, language?: string): string {
  const query = language ? `?language=${encodeURIComponent(language)}` : ''
  return `/api/v1/bots/${encodeURIComponent(id)}/avatar${query}`
}

export function flagUrl(language: string): string {
  return `/api/v1/languages/${encodeURIComponent(language)}/flag`
}
