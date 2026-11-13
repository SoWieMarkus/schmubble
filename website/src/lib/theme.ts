export type Theme = 'system' | 'light' | 'dark'

const key = 'theme'

export function getTheme(): Theme {
  try {
    const t = localStorage.getItem(key)
    if (t === 'light' || t === 'dark') return t
  } catch {
    // Storage blocked: follow the system.
  }
  return 'system'
}

/** Applies a theme and remembers it on this device. */
export function setTheme(theme: Theme) {
  try {
    if (theme === 'system') localStorage.removeItem(key)
    else localStorage.setItem(key, theme)
  } catch {
    // Applied for this visit only.
  }
  if (theme === 'system') delete document.documentElement.dataset.theme
  else document.documentElement.dataset.theme = theme
}
