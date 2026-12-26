import { api } from '@/api/client'
import type { PushSubscriptionBody } from '@/api/types'

// Notifications while the website is closed. The service worker (public/sw.js)
// shows them, the server sends them, see internal/push.

/** Remembers that notifications are wanted in this browser, also for the next login. */
const wantedKey = 'push'

export type PushSupport = 'yes' | 'no' | 'install'

/** Whether this browser can show notifications. iPhones only do it for installed websites. */
export function pushSupport(): PushSupport {
  if ('serviceWorker' in navigator && 'PushManager' in window && 'Notification' in window) {
    return 'yes'
  }
  return /iPhone|iPad/.test(navigator.userAgent) ? 'install' : 'no'
}

/** Whether notifications are wanted here and the browser allows them. */
export function pushEnabled(): boolean {
  return (
    pushSupport() === 'yes' &&
    localStorage.getItem(wantedKey) !== null &&
    Notification.permission === 'granted'
  )
}

export const timeZone = () => Intl.DateTimeFormat().resolvedOptions().timeZone

async function browserSubscription(publicKey: string): Promise<PushSubscription> {
  await navigator.serviceWorker.register('/sw.js')
  const { pushManager } = await navigator.serviceWorker.ready
  const options = { userVisibleOnly: true, applicationServerKey: publicKey }
  try {
    return await pushManager.subscribe(options)
  } catch (err) {
    // The server got new keys: the old subscription has to go first.
    const old = await pushManager.getSubscription()
    if (!old) throw err
    await old.unsubscribe()
    return pushManager.subscribe(options)
  }
}

/** Sends the notifications of the logged in user to this browser. */
async function announce(publicKey: string) {
  const { endpoint, keys } = (await browserSubscription(publicKey)).toJSON()
  const body: PushSubscriptionBody = {
    kind: 'web',
    endpoint: endpoint ?? '',
    p256dh: keys?.p256dh,
    auth: keys?.auth,
    timeZone: timeZone(),
  }
  await api<void>('/push/subscription', { method: 'PUT', body })
}

/** Turns notifications on, false when the user does not allow them. Needs a click. */
export async function enablePush(publicKey: string): Promise<boolean> {
  if ((await Notification.requestPermission()) !== 'granted') return false
  await announce(publicKey)
  localStorage.setItem(wantedKey, '1')
  return true
}

export async function disablePush() {
  await api<void>('/push/subscription', { method: 'DELETE' })
  localStorage.removeItem(wantedKey)
  const registration = await navigator.serviceWorker.getRegistration()
  const subscription = await registration?.pushManager.getSubscription()
  await subscription?.unsubscribe()
}

/**
 * Announces this browser again after every start and login: the server forgets
 * it with the session, and its address may have changed.
 */
export async function renewPush() {
  if (!pushEnabled()) return
  const { webPublicKey } = await api<{ webPublicKey: string }>('/push')
  await announce(webPublicKey)
}

/** The notification about a page, see Tag in internal/push. */
function tagOf(path: string): string | null {
  const game = /^\/games\/(\d+)/.exec(path)
  if (game) return `game-${game[1]}`
  return path.startsWith('/daily') ? 'daily' : null
}

/** Closes the notification about a page once the user looks at it. */
export async function closeNotifications(path: string) {
  const tag = tagOf(path)
  if (!tag || !pushEnabled()) return
  const registration = await navigator.serviceWorker.getRegistration()
  for (const n of (await registration?.getNotifications({ tag })) ?? []) n.close()
}

/** Calls open with the page of a clicked notification. */
export function onNotificationClick(open: (path: string) => void): () => void {
  if (!('serviceWorker' in navigator)) return () => undefined
  const listener = (e: MessageEvent<unknown>) => {
    const { data } = e
    if (typeof data !== 'object' || data === null || Reflect.get(data, 'type') !== 'open') return
    const path: unknown = Reflect.get(data, 'path')
    if (typeof path === 'string' && path.startsWith('/')) open(path)
  }
  navigator.serviceWorker.addEventListener('message', listener)
  return () => navigator.serviceWorker.removeEventListener('message', listener)
}
