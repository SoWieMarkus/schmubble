export function avatarUrl(name: string): string {
  return `/api/v1/avatars/${encodeURIComponent(name)}`
}

export function botAvatarUrl(id: string): string {
  return `/api/v1/bots/${encodeURIComponent(id)}/avatar`
}

export function flagUrl(language: string): string {
  return `/api/v1/languages/${encodeURIComponent(language)}/flag`
}
