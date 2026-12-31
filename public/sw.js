const cacheName = 'tealisle-offline-v3'
const offline = '/pwa/offline.html'
const icon = '/pwa/icon-192.png'
const forumPath = /^\/(?:$|download$|(?:u|t|announcements|compose|settings|messages)(?:\/|$))/

self.addEventListener('install', (event) => {
  event.waitUntil(
    caches
      .open(cacheName)
      .then((cache) =>
        cache.addAll([offline, icon].map((url) => new Request(url, { cache: 'reload' })))
      )
      .then(() => self.skipWaiting())
  )
})

self.addEventListener('activate', (event) => {
  event.waitUntil(
    caches.keys().then((keys) => {
      const stale = keys.filter((key) => key.startsWith('tealisle-offline-') && key !== cacheName)
      return Promise.all([self.clients.claim(), ...stale.map((key) => caches.delete(key))])
    })
  )
})

// 只缓存离线页和图标。正文、消息和账号信息均由服务端实时返回。
self.addEventListener('fetch', (event) => {
  const { request } = event
  const url = new URL(request.url)
  if (request.method !== 'GET' || url.origin !== location.origin) return
  if (url.pathname === icon) {
    event.respondWith(caches.match(request, { cacheName }).then((hit) => hit || fetch(request)))
  } else if (request.mode === 'navigate' && forumPath.test(url.pathname)) {
    event.respondWith(fetch(request).catch(() => caches.match(offline, { cacheName })))
  }
})

self.addEventListener('push', (event) => {
  const { title, body, tag, path } = event.data.json()
  event.waitUntil(self.registration.showNotification(title, { body, tag, icon, data: path }))
})

self.addEventListener('notificationclick', (event) => {
  event.notification.close()
  const url = new URL(event.notification.data, self.location.origin)
  if (url.origin !== self.location.origin || !/^\/(messages|t)\//.test(url.pathname)) return
  event.waitUntil(
    (async () => {
      const pages = await self.clients.matchAll({ type: 'window' })
      const page = pages.find((client) => forumPath.test(new URL(client.url).pathname))
      if (!page) return self.clients.openWindow(url.href)
      page.postMessage({ type: 'bbs.open', path: url.pathname + url.search + url.hash })
      if (!page.focused) await page.focus()
    })()
  )
})
