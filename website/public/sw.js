// The service worker only shows notifications, see internal/push. It does not
// cache anything: the website itself always comes from the server.

self.addEventListener('install', () => self.skipWaiting())
self.addEventListener('activate', (event) => event.waitUntil(self.clients.claim()))

self.addEventListener('push', (event) => {
  const message = event.data?.json()
  if (!message?.title) return
  event.waitUntil(
    self.registration.showNotification(message.title, {
      body: message.body,
      tag: message.tag,
      // The next turn of a game makes itself heard although it replaces the last.
      renotify: Boolean(message.tag),
      icon: '/icon-192.png',
      badge: '/badge.png',
      data: { path: message.path },
    }),
  )
})

self.addEventListener('notificationclick', (event) => {
  event.notification.close()
  event.waitUntil(open(event.notification.data?.path ?? '/'))
})

/** Shows the page in an open tab, or in a new one. */
async function open(path) {
  const tabs = await self.clients.matchAll({ type: 'window' })
  const tab = tabs.find((t) => t.visibilityState === 'visible') ?? tabs[0]
  if (!tab) return self.clients.openWindow(path)
  await tab.focus()
  // The router of the website opens it, see lib/push.ts.
  tab.postMessage({ type: 'open', path })
}
