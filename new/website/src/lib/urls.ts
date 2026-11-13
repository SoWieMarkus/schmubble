export function avatarUrl(name: string): string {
  return `/api/v1/avatars/${encodeURIComponent(name)}`
}

export function flagUrl(language: string): string {
  return `/api/v1/languages/${encodeURIComponent(language)}/flag`
}
