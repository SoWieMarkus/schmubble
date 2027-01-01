const systems: [RegExp, string][] = [
  [/iphone/i, 'iPhone'],
  [/ipad/i, 'iPad'],
  [/android/i, 'Android'],
  [/macintosh|mac os/i, 'Mac'],
  [/windows/i, 'Windows'],
  [/linux/i, 'Linux'],
]

const browsers: [RegExp, string][] = [
  [/edg\//i, 'Edge'],
  [/firefox/i, 'Firefox'],
  [/chrome|crios/i, 'Chrome'],
  [/safari/i, 'Safari'],
  [/okhttp|ktor/i, 'Schmubble'],
]

/** A device as people call it, like in the app: "Firefox, Mac". An unknown user agent stays as it is. */
export function deviceName(userAgent: string | undefined): string {
  if (!userAgent) return ''
  const find = (names: [RegExp, string][]) =>
    names.find(([pattern]) => pattern.test(userAgent))?.[1]
  return [find(browsers), find(systems)].filter(Boolean).join(', ') || userAgent
}
